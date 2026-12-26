//go:build windows

package nettools

import (
	"context"
	"net"
	"testing"
)

func TestDHCPSocketRejectsOccupiedPort(t *testing.T) {
	ctx := context.Background()
	occupied, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	address := occupied.LocalAddr().String()
	if duplicate, err := discoverDHCPSocket(ctx, address, 0); err == nil {
		duplicate.Close()
		t.Fatal("DHCP socket acquired an already occupied address")
	}
	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}
	socket, err := discoverDHCPSocket(ctx, address, 0)
	if err != nil {
		t.Fatalf("could not acquire the now available address: %v", err)
	}
	defer socket.Close()
	if duplicate, err := net.ListenPacket("udp4", address); err == nil {
		duplicate.Close()
		t.Fatal("another socket acquired the address held by the DHCP probe")
	}
}
