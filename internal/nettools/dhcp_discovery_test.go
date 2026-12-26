package nettools

import (
	"net"
	"net/netip"
	"testing"
)

func TestParseDHCPOffer(t *testing.T) {
	discover, err := newDHCPDiscover(net.HardwareAddr{0, 1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	reply := append([]byte{}, discover[:240]...)
	reply[0] = 2
	copy(reply[16:20], []byte{192, 0, 2, 10})
	reply = append(reply, 53, 1, 2, 54, 4, 192, 0, 2, 1, 6, 4, 192, 0, 2, 53, 255)
	from := netip.MustParseAddrPort("192.0.2.2:67")
	got, ok := parseDHCPOffer(reply, discover, from)
	if !ok || got.Server != "192.0.2.1" || got.Source != "192.0.2.2" || got.Address != "192.0.2.10" ||
		len(got.DNS) != 1 || got.DNS[0] != "192.0.2.53" {
		t.Fatalf("unexpected offer: %+v, accepted=%t", got, ok)
	}
	for _, index := range []int{0, 4, 28, 236, 242, 250} {
		malformed := append([]byte{}, reply...)
		malformed[index] ^= 0xff
		if _, ok := parseDHCPOffer(malformed, discover, from); ok {
			t.Errorf("accepted corrupted response (offset %d)", index)
		}
	}
	if _, ok := parseDHCPOffer(reply, discover, netip.AddrPortFrom(from.Addr(), 69)); ok {
		t.Error("accepted a response from the wrong UDP port")
	}
	if _, ok := parseDHCPOffer(reply[:len(reply)-1], discover, from); ok {
		t.Error("accepted response without an end marker")
	}
}
