//go:build !unix

package mdns

import (
	"context"
	"net"
)

func ListenShared(addr string) (net.PacketConn, error) {
	return (&net.ListenConfig{}).ListenPacket(context.Background(), "udp4", addr)
}
