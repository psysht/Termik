//go:build windows

package nettools

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"net"
	"net/netip"
	"os"
	"sync"
	"syscall"
	"time"
)

var dhcpProbeMu sync.Mutex

func DHCPProbeAdapters() ([]DHCPProbeAdapter, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	result := []DHCPProbeAdapter{}
	for _, adapter := range interfaces {
		if adapter.Flags&net.FlagUp == 0 || adapter.Flags&net.FlagLoopback != 0 || len(adapter.HardwareAddr) != 6 {
			continue
		}
		addresses, err := adapter.Addrs()
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать адреса адаптера %s: %w", adapter.Name, err)
		}
		for _, address := range addresses {
			prefix, err := netip.ParsePrefix(address.String())
			if err == nil && prefix.Addr().Is4() && prefix.Addr().IsGlobalUnicast() {
				result = append(result, DHCPProbeAdapter{Index: adapter.Index, Name: adapter.Name, IP: prefix.Addr().String()})
			}
		}
	}
	return result, nil
}

func discoverDHCPSocket(ctx context.Context, address string, index int) (*net.UDPConn, error) {
	const soExclusiveAddrUse = -5 // Winsock SO_EXCLUSIVEADDRUSE == ^SO_REUSEADDR.
	const ipUnicastIf = 31
	config := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
		var optErr error
		if err := raw.Control(func(fd uintptr) {
			socket := syscall.Handle(fd)
			optErr = syscall.SetsockoptInt(socket, syscall.SOL_SOCKET, soExclusiveAddrUse, 1)
			if optErr == nil {
				optErr = syscall.SetsockoptInt(socket, syscall.IPPROTO_IP, ipUnicastIf, int(bits.ReverseBytes32(uint32(index))))
			}
		}); err != nil {
			return err
		}
		return optErr
	}}
	socket, err := config.ListenPacket(ctx, "udp4", address)
	if err != nil {
		return nil, err
	}
	return socket.(*net.UDPConn), nil
}

func DiscoverDHCP(ctx context.Context, index int, ip string) ([]DHCPOffer, error) {
	if !dhcpProbeMu.TryLock() {
		return nil, errors.New("поиск DHCP уже выполняется")
	}
	defer dhcpProbeMu.Unlock()
	adapters, err := DHCPProbeAdapters()
	if err != nil {
		return nil, err
	}
	found := false
	for _, adapter := range adapters {
		if adapter.Index == index && adapter.IP == ip {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("адаптер или его IPv4-адрес изменился. Обновите список адаптеров")
	}
	adapter, err := net.InterfaceByIndex(index)
	if err != nil {
		return nil, err
	}
	packet, err := newDHCPDiscover(adapter.HardwareAddr)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	socket, err := discoverDHCPSocket(ctx, net.JoinHostPort(ip, "68"), index)
	if err != nil {
		return nil, fmt.Errorf("запрос не отправлен: не удалось эксклюзивно открыть UDP 68 на выбранном адаптере (порт занят или недоступен): %w", err)
	}
	defer socket.Close()
	stop := context.AfterFunc(ctx, func() { socket.Close() })
	defer stop()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	destination := netip.AddrPortFrom(netip.AddrFrom4([4]byte{255, 255, 255, 255}), 67)
	if _, err := socket.WriteToUDPAddrPort(packet, destination); err != nil {
		return nil, fmt.Errorf("не удалось отправить DHCPDISCOVER: %w", err)
	}
	results := []DHCPOffer{}
	seen := map[string]bool{}
	buffer := make([]byte, 65535)
	for {
		size, from, err := socket.ReadFromUDPAddrPort(buffer)
		if err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
				return results, nil
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("не удалось прочитать DHCP-ответ: %w", err)
		}
		if offer, ok := parseDHCPOffer(buffer[:size], packet, from); ok && !seen[offer.Server] {
			seen[offer.Server] = true
			results = append(results, offer)
		}
	}
}
