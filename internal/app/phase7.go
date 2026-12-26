package app

import (
	"context"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termik/internal/db"
	"termik/internal/nettools"
)

// CheckConnectionsAvailability checks TCP port reachability for all saved connections
// (or only connections inside folderID and its subfolders when folderID is non-empty).
func (a *App) CheckConnectionsAvailability(folderID string) ([]nettools.TCPCheckResult, error) {
	conns, err := a.store.ListConnections()
	if err != nil {
		return nil, err
	}

	var allowedFolders map[string]bool
	if folderID != "" {
		folders, _ := a.store.ListFolders()
		allowedFolders = collectFolderTree(folderID, folders)
	}

	targets := make([]nettools.TCPCheckTarget, 0, len(conns))
	for _, c := range conns {
		if c.Protocol == db.ProtocolSerial {
			continue
		}
		if allowedFolders != nil && !allowedFolders[c.FolderID] {
			continue
		}
		defPort := defaultPortForProtocol(c.Protocol)
		p := c.Port
		if p <= 0 {
			p = defPort
		}
		host, port := nettools.ExtractHostPort(c.Host, p)
		targets = append(targets, nettools.TCPCheckTarget{
			ID:      c.ID,
			Host:    host,
			Port:    port,
			ViaJump: c.JumpConnectionID != "",
		})
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return nettools.CheckTCPBatch(ctx, targets, 2*time.Second), nil
}

func collectFolderTree(rootID string, folders []db.Folder) map[string]bool {
	res := map[string]bool{rootID: true}
	changed := true
	for changed {
		changed = false
		for _, f := range folders {
			if res[f.ParentID] && !res[f.ID] {
				res[f.ID] = true
				changed = true
			}
		}
	}
	return res
}

func defaultPortForProtocol(p db.Protocol) int {
	switch p {
	case db.ProtocolSSH, db.ProtocolSFTP:
		return 22
	case db.ProtocolFTP:
		return 21
	case db.ProtocolVNC:
		return 5900
	case db.ProtocolRDP:
		return 3389
	case db.ProtocolWeb:
		return 443
	default:
		return 22
	}
}

// --- Multi-Ping ---

func (a *App) PingTargetsBatch(targets []nettools.PingTarget) []nettools.PingResult {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return nettools.PingBatch(ctx, targets)
}

// --- Subnet IP & Port Scanner ---

func (a *App) StartSubnetScan(spec string, ports []int) error {
	// Validate target spec synchronously so errors return immediately to UI
	if _, err := nettools.ExpandIPTargets(spec, 1024); err != nil {
		return err
	}

	a.CancelSubnetScan()

	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	scanCtx, cancel := context.WithCancel(baseCtx)

	a.scanMu.Lock()
	a.scanCancel = cancel
	a.scanMu.Unlock()

	go func() {
		defer cancel()
		_ = nettools.ScanSubnet(
			scanCtx,
			spec,
			ports,
			func(h nettools.ScanHost) {
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "netscan:host", h)
				}
			},
			func(p nettools.ScanProgress) {
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "netscan:progress", p)
				}
			},
		)
	}()
	return nil
}

func (a *App) CancelSubnetScan() {
	a.scanMu.Lock()
	cancel := a.scanCancel
	a.scanCancel = nil
	a.scanMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// --- Wake-on-LAN & DNS ---

func (a *App) SendWOL(macAddr, broadcastIP string, port int) error {
	return nettools.SendWOL(macAddr, broadcastIP, port)
}

func (a *App) LookupDNS(query string) (*nettools.DNSResult, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return nettools.LookupDNS(ctx, query)
}

func (a *App) LocalDHCPLeases() ([]nettools.DHCPLease, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return nettools.LocalDHCPLeases(ctx)
}

func (a *App) DHCPProbeAdapters() ([]nettools.DHCPProbeAdapter, error) {
	return nettools.DHCPProbeAdapters()
}

func (a *App) DiscoverDHCP(index int, ip string) ([]nettools.DHCPOffer, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return nettools.DiscoverDHCP(ctx, index, ip)
}
