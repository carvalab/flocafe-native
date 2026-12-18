// Command host runs the LAN prototype host.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"flocafe-nsgo/lan/host"
)

func main() {
	db := flag.String("db", "lan-host.db", "SQLite database path")
	addr := flag.String("addr", "0.0.0.0:0", "listen address")
	qrAddr := flag.String("qr-addr", "", "host:port to put in the QR string (default first LAN IP + port)")
	hostID := flag.String("host-id", "", "host id (default random)")
	noMDNS := flag.Bool("no-mdns", false, "do not advertise _flocafe._tcp")
	flag.Parse()

	h, err := host.New(host.Config{
		Addr: *addr, DBPath: *db, HostID: *hostID, QRAddr: *qrAddr,
		DisableMDNS: *noMDNS,
		Logger:      func(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...) },
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("HOST_ID=%s\n", h.HostID())
	fmt.Printf("FINGERPRINT=%s\n", h.Fingerprint())
	fmt.Printf("PIN=%s\n", h.PIN())
	fmt.Printf("ADDR=%s\n", h.Addr())
	fmt.Printf("QR=%s\n", h.QR())
	fmt.Printf("MDNS=%v\n", h.MDNSRunning())
	_ = os.Stdout.Sync()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	fmt.Fprintln(os.Stderr, "shutting down")
	_ = h.Close()
}
