//go:build windows

package rdp

import (
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestRDPTunnelForwardsToTarget(t *testing.T) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(signer)
	server, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	requested := make(chan string, 1)
	go func() {
		raw, err := server.Accept()
		if err != nil {
			return
		}
		conn, chans, reqs, err := ssh.NewServerConn(raw, config)
		if err != nil {
			_ = raw.Close()
			return
		}
		defer conn.Close()
		go ssh.DiscardRequests(reqs)
		for incoming := range chans {
			if incoming.ChannelType() != "direct-tcpip" {
				_ = incoming.Reject(ssh.UnknownChannelType, "unsupported")
				continue
			}
			var dest struct {
				Host       string
				Port       uint32
				Origin     string
				OriginPort uint32
			}
			if ssh.Unmarshal(incoming.ExtraData(), &dest) != nil {
				_ = incoming.Reject(ssh.Prohibited, "invalid")
				continue
			}
			requested <- net.JoinHostPort(dest.Host, strconv.Itoa(int(dest.Port)))
			ch, reqs, err := incoming.Accept()
			if err != nil {
				continue
			}
			go ssh.DiscardRequests(reqs)
			go func() { defer ch.Close(); _, _ = io.Copy(ch, ch) }()
		}
	}()
	client, err := ssh.Dial("tcp", server.Addr().String(), &ssh.ClientConfig{User: "test", HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	local, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	go serveRDPTunnel(local, client, "rdp.example.test:3389")
	conn, err := net.DialTimeout("tcp", local.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = conn.Write([]byte("rdp-test")); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len("rdp-test"))
	if _, err = io.ReadFull(conn, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != "rdp-test" {
		t.Fatalf("unexpected data %q", got)
	}
	select {
	case addr := <-requested:
		if addr != "rdp.example.test:3389" {
			t.Fatalf("unexpected target %q", addr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("target not received")
	}
}
