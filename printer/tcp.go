package printer

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// Values match FloCafe main/printers/thermal.ts.
const (
	networkChunkSize    = 4096
	networkChunkDelay   = 10 * time.Millisecond
	networkDrainTimeout = 600 * time.Millisecond
	networkCloseTimeout = 500 * time.Millisecond
)

// dleEOT is the ESC/POS real-time status query for each query number.
var dleEOT = map[int][]byte{
	1: {0x10, 0x04, 0x01}, // printer status
	2: {0x10, 0x04, 0x02}, // off-line cause
	3: {0x10, 0x04, 0x03}, // error cause
	4: {0x10, 0x04, 0x04}, // paper roll sensor
}

// Per-endpoint FIFO lock: one raw connection per host:port at a time.
// shortcut: lock entries stay in the map for the process lifetime; the number
// of configured printer endpoints is small.
var (
	portLocksMu sync.Mutex
	portLocks   = map[string]chan struct{}{}
)

func withPortLock(ctx context.Context, host, port string, fn func() error) error {
	key := strings.ToLower(host) + ":" + port
	portLocksMu.Lock()
	ch, ok := portLocks[key]
	if !ok {
		ch = make(chan struct{}, 1)
		portLocks[key] = ch
	}
	portLocksMu.Unlock()
	select {
	case ch <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-ch }()
	return fn()
}

func sendTCP(ctx context.Context, target string, data []byte) error {
	host, port, err := parseTCPTarget(target)
	if err != nil {
		return err
	}
	return withPortLock(ctx, host, port, func() error {
		return sendTCPLocked(ctx, host, port, data)
	})
}

func sendTCPLocked(ctx context.Context, host, port string, data []byte) error {
	conn, err := dialTCP(ctx, host, port, dialTimeout)
	if err != nil {
		return fmt.Errorf("printer: network error: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	writeChunk := func(b []byte) error {
		conn.SetWriteDeadline(time.Now().Add(idleTimeout))
		_, err := conn.Write(b)
		return err
	}

	if len(data) <= networkChunkSize {
		// Small receipts (typical text) go out in one write, like FloCafe.
		if err := writeChunk(data); err != nil {
			return fmt.Errorf("printer: network error: %w", err)
		}
	} else {
		// Large payloads (raster images) are chunked so budget thermal printer
		// receive buffers do not overflow.
		for off := 0; off < len(data); off += networkChunkSize {
			end := off + networkChunkSize
			if end > len(data) {
				end = len(data)
			}
			if err := writeChunk(data[off:end]); err != nil {
				return fmt.Errorf("printer: network error: %w", err)
			}
			if end < len(data) {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(networkChunkDelay):
				}
			}
		}
	}

	return drainAndClose(conn, ctx)
}

// drainAndClose sends a DLE EOT status inquiry so slow printer MCUs drain
// trailing commands before FIN, then half-closes. A silent printer proceeds
// after the drain timeout without failing.
func drainAndClose(conn net.Conn, ctx context.Context) error {
	conn.SetWriteDeadline(time.Now().Add(networkDrainTimeout))
	conn.Write(dleEOT[1])

	conn.SetReadDeadline(time.Now().Add(networkDrainTimeout))
	buf := make([]byte, 64)
	if _, err := conn.Read(buf); err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if tc, ok := conn.(*net.TCPConn); ok {
		conn.SetReadDeadline(time.Now().Add(networkCloseTimeout))
		tc.CloseWrite()
		io.Copy(io.Discard, io.LimitReader(conn, 1024))
	}
	return nil
}
