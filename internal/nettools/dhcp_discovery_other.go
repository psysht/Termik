//go:build !windows

package nettools

import (
	"context"
	"errors"
)

func DHCPProbeAdapters() ([]DHCPProbeAdapter, error) {
	return nil, errors.New("активный DHCP-поиск доступен только в Windows")
}

func DiscoverDHCP(context.Context, int, string) ([]DHCPOffer, error) {
	return nil, errors.New("активный DHCP-поиск доступен только в Windows")
}
