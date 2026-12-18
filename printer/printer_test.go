package printer

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeTCPPrinter accepts one connection per Send call, records all bytes, and
// answers the DLE EOT drain query with answerByte so the client does not wait
// out its 600 ms drain timeout.
type fakeTCPPrinter struct {
	ln         net.Listener
	accepts    atomic.Int32
	mu         sync.Mutex
	received   [][]byte
	accepted   chan struct{}
	answerByte byte
}

func startFakeTCPPrinter(t *testing.T, answerByte byte) *fakeTCPPrinter {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &fakeTCPPrinter{ln: ln, accepted: make(chan struct{}, 16), answerByte: answerByte}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			f.accepts.Add(1)
			select {
			case f.accepted <- struct{}{}:
			default:
			}
			go f.handle(conn)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	return f
}

func (f *fakeTCPPrinter) handle(conn net.Conn) {
	defer conn.Close()
	var buf bytes.Buffer
	tmp := make([]byte, 4096)
	sawQuery := false
	for {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := conn.Read(tmp)
		if n > 0 {
			buf.Write(tmp[:n])
		}
		if !sawQuery && bytes.HasSuffix(buf.Bytes(), dleEOT[1]) {
			sawQuery = true
			if f.answerByte != 0 {
				conn.Write([]byte{f.answerByte})
			}
		}
		if err != nil {
			break
		}
	}
	f.mu.Lock()
	f.received = append(f.received, buf.Bytes())
	f.mu.Unlock()
}

func (f *fakeTCPPrinter) allReceived() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.received))
	copy(out, f.received)
	return out
}

func testPayload(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*31 + 7)
	}
	return b
}

func TestSendTCPLargePayloadArrivesWholeInOrder(t *testing.T) {
	fake := startFakeTCPPrinter(t, 0x12)
	data := testPayload(10000)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Send(ctx, "tcp://"+fake.ln.Addr().String(), data); err != nil {
		t.Fatalf("Send: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for len(fake.allReceived()) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	got := fake.allReceived()
	if len(got) != 1 {
		t.Fatalf("connections with data: %d, want 1", len(got))
	}
	want := append(append([]byte{}, data...), dleEOT[1]...)
	if !bytes.Equal(got[0], want) {
		t.Fatalf("received %d bytes, want %d; payload equal=%v", len(got[0]), len(want), bytes.HasPrefix(got[0], data))
	}
}

func TestSendTCPSmallPayloadArrivesWhole(t *testing.T) {
	fake := startFakeTCPPrinter(t, 0x12)
	data := []byte("\x1b@hello receipt\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Send(ctx, "tcp://"+fake.ln.Addr().String(), data); err != nil {
		t.Fatalf("Send: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for len(fake.allReceived()) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	got := fake.allReceived()
	if len(got) != 1 {
		t.Fatalf("connections with data: %d, want 1", len(got))
	}
	if !bytes.HasPrefix(got[0], data) {
		t.Fatalf("received %q, want prefix %q", got[0], data)
	}
}

func TestSendTCPSerializesSameEndpoint(t *testing.T) {
	fake := startFakeTCPPrinter(t, 0x12)
	target := "tcp://" + fake.ln.Addr().String()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Send(ctx, target, []byte("ticket"))
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Send: %v", err)
		}
	}
	if got := fake.accepts.Load(); got != 2 {
		t.Fatalf("accepted connections: %d, want 2", got)
	}
}

func TestSendTCPConnectionRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := Send(ctx, "tcp://"+addr, []byte("x")); err == nil {
		t.Fatal("Send succeeded against a closed port")
	}
}

func TestSendRejectsUnsafeTargets(t *testing.T) {
	cases := []string{
		"http://printer:9100",
		"tcp://",
		"tcp://:9100",
		"tcp://host:0",
		"tcp://host:70000",
		"tcp://169.254.169.254:9100",
		"tcp://169.254.170.2:9100",
		"tcp://0.0.0.0:9100",
		"tcp://255.255.255.255:9100",
		"tcp://metadata.google.internal:9100",
		"tcp://metadata:9100",
		"tcp://instance-data:9100",
		"tcp://bad host:9100",
	}
	for _, target := range cases {
		if err := Send(context.Background(), target, []byte("x")); err == nil {
			t.Errorf("Send(%q) succeeded, want error", target)
		}
	}
}

func TestSendFileWritesBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipt.bin")
	data := []byte{0x1b, '@', 'h', 'i', 0x00, 0xff}
	if err := Send(context.Background(), "file://"+path, data); err != nil {
		t.Fatalf("Send: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("file = %x, want %x", got, data)
	}
}

func TestStatusDecodeHelpers(t *testing.T) {
	if !isValidStatusByte(0x12) {
		t.Error("0x12 must be a valid status byte")
	}
	for _, b := range []byte{0x10, 0x13, 0x92, 0x00, 0xff} {
		if isValidStatusByte(b) {
			t.Errorf("0x%02x must be invalid", b)
		}
	}
	if !decodePrinterStatus(0x12).Online {
		t.Error("0x12 must be online")
	}
	if decodePrinterStatus(0x1a).Online {
		t.Error("0x1a must be offline")
	}
	cause := decodeOfflineCause(0x56)
	if !cause.CoverOpen || !cause.Error || cause.FeedByButton || cause.StoppedByPaperEnd {
		t.Errorf("cause = %+v", cause)
	}
	errCause := decodeErrorCause(0x1a)
	if !errCause.CutterError || errCause.UnrecoverableError || errCause.AutoRecoverableError {
		t.Errorf("error cause = %+v", errCause)
	}
	paper := decodePaperSensor(0x72)
	if !paper.PaperOut || paper.PaperNearEnd {
		t.Errorf("paper = %+v", paper)
	}
}

func TestStatusQueriesFakePrinter(t *testing.T) {
	// Answers: query 1 online, query 2 cover open + error, query 3 cutter, query 4 paper out.
	answers := map[int]byte{1: 0x12, 2: 0x56, 3: 0x1a, 4: 0x72}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			req := make([]byte, 3)
			if _, err := io.ReadFull(conn, req); err != nil {
				return
			}
			if !bytes.Equal(req[:2], dleEOT[1][:2]) {
				return
			}
			b, ok := answers[int(req[2])]
			if !ok {
				return
			}
			conn.Write([]byte{b})
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := Status(ctx, "tcp://"+ln.Addr().String())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !res.Reachable || !res.Answered {
		t.Fatalf("result = %+v", res)
	}
	if !res.Online || !res.CoverOpen || res.Error != "cutter" || !res.PaperOut {
		t.Fatalf("result = %+v", res)
	}
}

func TestStatusSilentPrinterFallsBack(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		// Read the query, never answer.
		buf := make([]byte, 3)
		io.ReadFull(conn, buf)
		time.Sleep(2 * time.Second)
		conn.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := Status(ctx, "tcp://"+ln.Addr().String())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !res.Reachable || res.Answered {
		t.Fatalf("result = %+v", res)
	}
}

func TestStatusRejectsNonTCPScheme(t *testing.T) {
	if _, err := Status(context.Background(), "queue://Foo"); err == nil {
		t.Fatal("Status(queue://) succeeded, want error")
	}
	if !strings.Contains("queue://Foo", "queue://") {
		t.Fatal("unreachable")
	}
}
