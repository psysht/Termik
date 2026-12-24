//go:build !windows

package nettools

import (
	"context"
	"errors"
)

func LocalDHCPLeases(ctx context.Context) ([]DHCPLease, error) {
	return nil, errors.New("просмотр DHCP-настроек доступен только в Windows")
}
