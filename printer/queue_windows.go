//go:build windows

package printer

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"
)

// winspool.drv calls match FloCafe's C# helper (WINSPOOL_HELPER_SOURCE in
// main/printers/thermal.ts). Docs:
// https://learn.microsoft.com/en-us/windows/win32/printdocs/openprinter
// https://learn.microsoft.com/en-us/windows/win32/printdocs/startdocprinter
// https://learn.microsoft.com/en-us/windows/win32/printdocs/enddocprinter
// https://learn.microsoft.com/en-us/windows/win32/printdocs/enumprinters
var (
	winspoolDLL          = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinterW     = winspoolDLL.NewProc("OpenPrinterW")
	procClosePrinter     = winspoolDLL.NewProc("ClosePrinter")
	procGetPrinterW      = winspoolDLL.NewProc("GetPrinterW")
	procStartDocPrinterW = winspoolDLL.NewProc("StartDocPrinterW")
	procEndDocPrinter    = winspoolDLL.NewProc("EndDocPrinter")
	procStartPagePrinter = winspoolDLL.NewProc("StartPagePrinter")
	procEndPagePrinter   = winspoolDLL.NewProc("EndPagePrinter")
	procWritePrinter     = winspoolDLL.NewProc("WritePrinter")
	procEnumPrintersW    = winspoolDLL.NewProc("EnumPrintersW")
)

type docInfo struct {
	pDocName    *uint16
	pOutputFile *uint16
	pDataType   *uint16
}

type printerInfo2 struct {
	serverName         *uint16
	printerName        *uint16
	shareName          *uint16
	portName           *uint16
	driverName         *uint16
	comment            *uint16
	location           *uint16
	devMode            unsafe.Pointer
	sepFile            *uint16
	printProcessor     *uint16
	datatype           *uint16
	parameters         *uint16
	securityDescriptor *uint16
	attributes         uint32
	priority           uint32
	defaultPriority    uint32
	startTime          uint32
	untilTime          uint32
	status             uint32
	cJobs              uint32
	averagePPM         uint32
}

type printerInfo4 struct {
	printerName *uint16
	serverName  *uint16
	attributes  uint32
}

const printerAttributeWorkOffline = 0x00000400

// describeBlockingState mirrors the C# helper: physical faults first, then
// offline flags. The generic error flag (0x2) is not checked because Windows
// still prints with it set.
func describeBlockingState(status, attributes uint32) string {
	switch {
	case status&0x00000010 != 0:
		return "printer is out of paper"
	case status&0x00000008 != 0:
		return "printer has a paper jam"
	case status&0x00400000 != 0:
		return "printer cover is open"
	case attributes&printerAttributeWorkOffline != 0:
		return "printer is set to 'Use Printer Offline' in Windows"
	case status&0x00000080 != 0:
		return "printer is offline"
	case status&0x00001000 != 0:
		return "printer is not available"
	case status&0x00100000 != 0:
		return "printer needs attention"
	}
	return ""
}

func win32Error(what string, lastErr error) error {
	if errno, ok := lastErr.(syscall.Errno); ok && errno != 0 {
		return fmt.Errorf("printer: %s failed (Win32 error %d: %v)", what, errno, errno)
	}
	return fmt.Errorf("printer: %s failed", what)
}

// ensureReady refuses a queue that reports a blocking state. OpenPrinter
// succeeds on an unplugged queue, so without this the job would spool silently.
func ensureReady(h uintptr) error {
	var needed uint32
	procGetPrinterW.Call(h, 2, 0, 0, uintptr(unsafe.Pointer(&needed)))
	if needed == 0 {
		return nil
	}
	buf := make([]byte, needed)
	r1, _, _ := procGetPrinterW.Call(h, 2, uintptr(unsafe.Pointer(&buf[0])), uintptr(needed), uintptr(unsafe.Pointer(&needed)))
	if r1 == 0 {
		return nil
	}
	info := (*printerInfo2)(unsafe.Pointer(&buf[0]))
	if problem := describeBlockingState(info.status, info.attributes); problem != "" {
		return fmt.Errorf("printer: %s", problem)
	}
	return nil
}

// sendQueue writes RAW bytes to a Windows print queue through winspool.drv.
// The winspool calls are synchronous and cannot be cancelled by ctx.
func sendQueue(ctx context.Context, name string, data []byte) error {
	if name == "" {
		return fmt.Errorf("printer: no Windows printer configured; refusing to guess a target")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if stringsContainsControl(name) {
		return fmt.Errorf("printer: invalid printer name")
	}

	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return fmt.Errorf("printer: invalid printer name: %w", err)
	}
	var h uintptr
	r1, _, lastErr := procOpenPrinterW.Call(uintptr(unsafe.Pointer(namePtr)), uintptr(unsafe.Pointer(&h)), 0)
	if r1 == 0 {
		return win32Error(fmt.Sprintf("cannot open printer %q", name), lastErr)
	}
	defer procClosePrinter.Call(h)

	if err := ensureReady(h); err != nil {
		return err
	}

	docName, _ := syscall.UTF16PtrFromString("FloCafe Receipt")
	dataType, _ := syscall.UTF16PtrFromString("RAW")
	doc := docInfo{pDocName: docName, pDataType: dataType}
	jobID, _, lastErr := procStartDocPrinterW.Call(h, 1, uintptr(unsafe.Pointer(&doc)))
	if jobID == 0 {
		return win32Error("StartDocPrinter", lastErr)
	}

	var jobErr error
	if r1, _, lastErr := procStartPagePrinter.Call(h); r1 == 0 {
		jobErr = win32Error("StartPagePrinter", lastErr)
	} else {
		var written uint32
		var ptr uintptr
		if len(data) > 0 {
			ptr = uintptr(unsafe.Pointer(&data[0]))
		}
		r1, _, lastErr := procWritePrinter.Call(h, ptr, uintptr(len(data)), uintptr(unsafe.Pointer(&written)))
		if r1 == 0 {
			jobErr = win32Error("WritePrinter", lastErr)
		} else if int(written) != len(data) {
			jobErr = fmt.Errorf("printer: WritePrinter accepted %d of %d bytes", written, len(data))
		} else {
			procEndPagePrinter.Call(h)
		}
	}
	procEndDocPrinter.Call(h)
	return jobErr
}

func stringsContainsControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var buf []uint16
	for ptr := unsafe.Pointer(p); ; ptr = unsafe.Add(ptr, 2) {
		c := *(*uint16)(ptr)
		if c == 0 {
			break
		}
		buf = append(buf, c)
	}
	return syscall.UTF16ToString(buf)
}

func listQueues(ctx context.Context) ([]Printer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	const (
		printerEnumLocal       = 0x00000002
		printerEnumConnections = 0x00000004
		level4                 = 4
	)
	flags := uintptr(printerEnumLocal | printerEnumConnections)
	var needed, returned uint32
	r1, _, lastErr := procEnumPrintersW.Call(flags, 0, level4, 0, 0,
		uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if r1 == 0 && needed == 0 {
		return nil, win32Error("EnumPrinters", lastErr)
	}
	if needed == 0 {
		return nil, nil
	}
	buf := make([]byte, needed)
	r1, _, lastErr = procEnumPrintersW.Call(flags, 0, level4,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(needed),
		uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if r1 == 0 {
		return nil, win32Error("EnumPrinters", lastErr)
	}
	entrySize := unsafe.Sizeof(printerInfo4{})
	printers := make([]Printer, 0, returned)
	for i := uint32(0); i < returned; i++ {
		offset := uintptr(i) * entrySize
		if offset+entrySize > uintptr(len(buf)) {
			break
		}
		info := (*printerInfo4)(unsafe.Pointer(&buf[offset]))
		if name := utf16PtrToString(info.printerName); name != "" {
			printers = append(printers, Printer{Name: name})
		}
	}
	return printers, nil
}
