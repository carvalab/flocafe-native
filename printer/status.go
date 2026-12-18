package printer

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// StatusResult reports Epson ESC/POS real-time status (DLE EOT) for a tcp
// target. Network failures do not return an error; check Reachable/Answered.
type StatusResult struct {
	// TCP connect succeeded.
	Reachable bool
	// At least one valid status byte came back.
	Answered bool
	// Decoded from DLE EOT 1.
	Online bool
	// Decoded from DLE EOT 2.
	CoverOpen bool
	// From DLE EOT 4.
	PaperNearEnd bool
	PaperOut     bool
	// From DLE EOT 3: "recoverable", "unrecoverable", "cutter" or "".
	Error string
}

// Status probes a tcp printer with DLE EOT queries on one connection.
// Only tcp:// targets are supported.
func Status(ctx context.Context, target string) (*StatusResult, error) {
	if !strings.HasPrefix(target, "tcp://") {
		return nil, fmt.Errorf("printer: status is only supported for tcp targets")
	}
	host, port, err := parseTCPTarget(target)
	if err != nil {
		return nil, err
	}
	result := &StatusResult{}
	_ = withPortLock(ctx, host, port, func() error {
		conn, err := dialTCP(ctx, host, port, statusTimeout)
		if err != nil {
			return nil
		}
		defer conn.Close()
		result.Reachable = true
		stop := context.AfterFunc(ctx, func() { conn.Close() })
		defer stop()

		// One connection, up to four queries. Invalid bytes are dropped.
		ask := func(n int) (byte, bool) {
			conn.SetDeadline(time.Now().Add(statusTimeout))
			if _, err := conn.Write(dleEOT[n]); err != nil {
				return 0, false
			}
			buf := make([]byte, 1)
			for {
				if _, err := io.ReadFull(conn, buf); err != nil {
					return 0, false
				}
				if isValidStatusByte(buf[0]) {
					result.Answered = true
					return buf[0], true
				}
			}
		}

		printer, ok := ask(1)
		if !ok {
			// A clone that ignores DLE EOT stays silent; do not wait out the other queries.
			return nil
		}
		result.Online = decodePrinterStatus(printer).Online

		cause, ok := ask(2)
		errorFlag := false
		if ok {
			decoded := decodeOfflineCause(cause)
			result.CoverOpen = decoded.CoverOpen
			errorFlag = decoded.Error
		}
		if errorFlag {
			if reason, ok := ask(3); ok {
				decoded := decodeErrorCause(reason)
				switch {
				case decoded.UnrecoverableError:
					result.Error = "unrecoverable"
				case decoded.CutterError:
					result.Error = "cutter"
				case decoded.AutoRecoverableError:
					result.Error = "recoverable"
				}
			}
		}
		if paper, ok := ask(4); ok {
			decoded := decodePaperSensor(paper)
			result.PaperNearEnd = decoded.PaperNearEnd
			result.PaperOut = decoded.PaperOut
		}
		return nil
	})
	return result, nil
}

// A real status byte has bits 7 and 0 clear and bits 4 and 1 set.
// Mirrors escpos-status.ts / python-escpos.
func isValidStatusByte(b byte) bool {
	return b&0x81 == 0 && b&0x12 == 0x12
}

type onlineStatus struct {
	Online bool
}

// n = 1: bit 3 set means off-line.
func decodePrinterStatus(b byte) onlineStatus {
	return onlineStatus{Online: b&0x08 == 0}
}

type offlineCause struct {
	CoverOpen         bool
	FeedByButton      bool
	StoppedByPaperEnd bool
	Error             bool
}

// n = 2: bits 2 cover open, 3 fed by button, 5 stopped by paper end, 6 error.
func decodeOfflineCause(b byte) offlineCause {
	return offlineCause{
		CoverOpen:         b&0x04 != 0,
		FeedByButton:      b&0x08 != 0,
		StoppedByPaperEnd: b&0x20 != 0,
		Error:             b&0x40 != 0,
	}
}

type errorCause struct {
	CutterError          bool
	UnrecoverableError   bool
	AutoRecoverableError bool
}

// n = 3: bits 3 auto-cutter, 5 unrecoverable, 6 auto-recoverable error.
func decodeErrorCause(b byte) errorCause {
	return errorCause{
		CutterError:          b&0x08 != 0,
		UnrecoverableError:   b&0x20 != 0,
		AutoRecoverableError: b&0x40 != 0,
	}
}

type paperSensor struct {
	PaperNearEnd bool
	PaperOut     bool
}

// n = 4: bits 2-3 near end, bits 5-6 paper out.
func decodePaperSensor(b byte) paperSensor {
	return paperSensor{
		PaperNearEnd: b&0x0c == 0x0c,
		PaperOut:     b&0x60 == 0x60,
	}
}
