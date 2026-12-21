package nettools

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestExpandIPTargets(t *testing.T) {
	ips, err := ExpandIPTargets("192.168.10.0/30", 100)
	if err != nil {
		t.Fatalf("CIDR /30 failed: %v", err)
	}
	if len(ips) != 2 || ips[0] != "192.168.10.1" || ips[1] != "192.168.10.2" {
		t.Fatalf("unexpected /30 IPs: %v", ips)
	}

	rng, err := ExpandIPTargets("10.0.0.10-12", 100)
	if err != nil {
		t.Fatalf("short range failed: %v", err)
	}
	if len(rng) != 3 || rng[0] != "10.0.0.10" || rng[2] != "10.0.0.12" {
		t.Fatalf("unexpected short range: %v", rng)
	}

	if _, err := ExpandIPTargets("10.0.0.0/16", 1024); err == nil {
		t.Fatal("expected limit error on /16")
	}
}

func TestCheckTCPBatch(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	res := CheckTCPBatch(context.Background(), []TCPCheckTarget{
		{ID: "open", Host: "127.0.0.1", Port: port},
		{ID: "jump", Host: "10.0.0.1", Port: 22, ViaJump: true},
	}, time.Second)

	if len(res) != 2 || res[0].Status != "online" || res[1].Status != "jump" {
		t.Fatalf("unexpected TCP check results: %+v", res)
	}
}

func TestExtractHostPort(t *testing.T) {
	h, p := ExtractHostPort("https://admin.example.ru/panel", 80)
	if h != "admin.example.ru" || p != 443 {
		t.Fatalf("got %s:%d", h, p)
	}
	h2, p2 := ExtractHostPort("http://127.0.0.1:8080/login", 443)
	if h2 != "127.0.0.1" || p2 != 8080 {
		t.Fatalf("got %s:%d", h2, p2)
	}
}
