package nettools

import "encoding/json"

// DHCPLease describes a locally configured DHCP lease, not an active network scan.
type DHCPLease struct {
	Interface string   `json:"interface"`
	Server    string   `json:"server"`
	Addresses []string `json:"addresses"`
}

type dhcpAdapter struct {
	Description string   `json:"Description"`
	DHCPEnabled bool     `json:"DHCPEnabled"`
	DHCPServer  string   `json:"DHCPServer"`
	IPAddress   []string `json:"IPAddress"`
}

func parseDHCPAdapters(data []byte) ([]DHCPLease, error) {
	var adapters []dhcpAdapter
	if err := json.Unmarshal(data, &adapters); err != nil {
		return nil, err
	}
	leases := make([]DHCPLease, 0, len(adapters))
	for _, a := range adapters {
		if !a.DHCPEnabled || a.DHCPServer == "" {
			continue
		}
		addresses := a.IPAddress
		if addresses == nil {
			addresses = []string{}
		}
		leases = append(leases, DHCPLease{Interface: a.Description, Server: a.DHCPServer, Addresses: addresses})
	}
	return leases, nil
}
