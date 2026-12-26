package nettools

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"net"
	"net/netip"
)

type DHCPProbeAdapter struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	IP    string `json:"ip"`
}

type DHCPOffer struct {
	Server  string   `json:"server"`
	Source  string   `json:"source"`
	Address string   `json:"address"`
	Mask    string   `json:"mask"`
	Gateway string   `json:"gateway"`
	DNS     []string `json:"dns"`
}

func newDHCPDiscover(hardware net.HardwareAddr) ([]byte, error) {
	packet := make([]byte, 300)
	packet[0], packet[1], packet[2], packet[10] = 1, 1, 6, 0x80
	if _, err := rand.Read(packet[4:8]); err != nil {
		return nil, err
	}
	// Reuse the prototype identity so repeated probes need only one test identity per adapter.
	hash := sha256.Sum256(append([]byte("Termik DHCP UDP prototype"), hardware...))
	copy(packet[28:34], hash[:6])
	packet[28] = (packet[28] | 2) & 254
	copy(packet[236:], []byte{99, 130, 83, 99, 53, 1, 1, 55, 4, 1, 3, 6, 15, 255})
	return packet, nil
}

func parseDHCPOffer(packet, discover []byte, from netip.AddrPort) (DHCPOffer, bool) {
	if from.Port() != 67 || len(packet) < 244 || packet[0] != 2 || packet[1] != 1 || packet[2] != 6 ||
		!bytes.Equal(packet[4:8], discover[4:8]) || !bytes.Equal(packet[28:34], discover[28:34]) ||
		binary.BigEndian.Uint32(packet[236:240]) != 0x63825363 || binary.BigEndian.Uint32(packet[16:20]) == 0 {
		return DHCPOffer{}, false
	}
	result := DHCPOffer{Source: from.Addr().String(), Address: net.IP(packet[16:20]).String(), DNS: []string{}}
	seen := map[byte]bool{}
	for options := packet[240:]; len(options) > 0; {
		code := options[0]
		options = options[1:]
		if code == 255 {
			return result, seen[53] && result.Server != ""
		}
		if code == 0 {
			continue
		}
		if len(options) == 0 || int(options[0]) >= len(options) {
			return DHCPOffer{}, false
		}
		size := int(options[0])
		data := options[1 : size+1]
		options = options[size+1:]
		switch code {
		case 1, 3, 6, 53, 54:
			if seen[code] {
				return DHCPOffer{}, false
			}
			seen[code] = true
		}
		switch code {
		case 53:
			if size != 1 || data[0] != 2 {
				return DHCPOffer{}, false
			}
		case 54, 1:
			if size != 4 {
				return DHCPOffer{}, false
			}
			if code == 54 {
				if binary.BigEndian.Uint32(data) == 0 {
					return DHCPOffer{}, false
				}
				result.Server = net.IP(data).String()
			} else {
				result.Mask = net.IP(data).String()
			}
		case 3, 6:
			if size == 0 || size%4 != 0 {
				return DHCPOffer{}, false
			}
			if code == 3 {
				result.Gateway = net.IP(data[:4]).String()
			} else {
				for i := 0; i < size; i += 4 {
					result.DNS = append(result.DNS, net.IP(data[i:i+4]).String())
				}
			}
		}
	}
	return DHCPOffer{}, false
}
