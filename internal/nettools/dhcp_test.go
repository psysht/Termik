package nettools

import "testing"

func TestParseDHCPAdapters(t *testing.T) {
	data := []byte(`[
		{"Description":"Ethernet", "DHCPEnabled":true, "DHCPServer":"192.0.2.1", "IPAddress":["192.0.2.10", "fe80::1"]},
		{"Description":"Статический", "DHCPEnabled":false, "DHCPServer":"192.0.2.2", "IPAddress":["192.0.2.11"]},
		{"Description":"Нет аренды", "DHCPEnabled":true, "DHCPServer":null, "IPAddress":null}
	]`)
	got, err := parseDHCPAdapters(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Interface != "Ethernet" || got[0].Server != "192.0.2.1" || len(got[0].Addresses) != 2 {
		t.Fatalf("unexpected result: %+v", got)
	}
	if _, err := parseDHCPAdapters([]byte(`invalid`)); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
}
