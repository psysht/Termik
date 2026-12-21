package tunnel

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"termik/internal/db"
)

const tunnelKeepAliveInterval = 30 * time.Second

type RuntimeState struct {
	TunnelID    string `json:"tunnelId"`
	Status      string `json:"status"` // "stopped" | "connecting" | "active" | "error"
	Error       string `json:"error,omitempty"`
	ActiveConns int64  `json:"activeConns"`
	BytesIn     int64  `json:"bytesIn"`
	BytesOut    int64  `json:"bytesOut"`
}

type DialSSHFunc func(ctx context.Context, sshConnectionID string) (*gossh.Client, func(), error)

type runningTunnel struct {
	tunnel      db.Tunnel
	client      *gossh.Client
	cleanupSSH  func()
	listeners   []net.Listener
	cancel      context.CancelFunc
	closeOnce   sync.Once
	activeConns atomic.Int64
	bytesIn     atomic.Int64
	bytesOut    atomic.Int64

	stateMu sync.RWMutex
	status  string
	lastErr string
}

type Manager struct {
	dialSSH  DialSSHFunc
	onUpdate func(RuntimeState)

	mu      sync.Mutex
	running map[string]*runningTunnel
}

func NewManager(dialSSH DialSSHFunc, onUpdate func(RuntimeState)) *Manager {
	return &Manager{
		dialSSH:  dialSSH,
		onUpdate: onUpdate,
		running:  make(map[string]*runningTunnel),
	}
}

func (m *Manager) ListStates() []RuntimeState {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]RuntimeState, 0, len(m.running))
	for _, rt := range m.running {
		out = append(out, rt.snapshot())
	}
	return out
}

func (rt *runningTunnel) snapshot() RuntimeState {
	rt.stateMu.RLock()
	st := rt.status
	errMsg := rt.lastErr
	rt.stateMu.RUnlock()
	return RuntimeState{
		TunnelID:    rt.tunnel.ID,
		Status:      st,
		Error:       errMsg,
		ActiveConns: rt.activeConns.Load(),
		BytesIn:     rt.bytesIn.Load(),
		BytesOut:    rt.bytesOut.Load(),
	}
}

func (rt *runningTunnel) setStatus(status, errMsg string) {
	rt.stateMu.Lock()
	rt.status = status
	rt.lastErr = errMsg
	rt.stateMu.Unlock()
}

func (rt *runningTunnel) setLastError(errMsg string) bool {
	rt.stateMu.Lock()
	changed := rt.lastErr != errMsg
	rt.lastErr = errMsg
	rt.stateMu.Unlock()
	return changed
}

func (m *Manager) emit(st RuntimeState) {
	if m.onUpdate != nil {
		m.onUpdate(st)
	}
}

func (m *Manager) Start(ctx context.Context, t db.Tunnel) error {
	m.mu.Lock()
	if existing, ok := m.running[t.ID]; ok {
		snap := existing.snapshot()
		if snap.Status == "active" || snap.Status == "connecting" {
			m.mu.Unlock()
			return nil
		}
	}
	tCtx, cancel := context.WithCancel(context.Background())
	rt := &runningTunnel{
		tunnel: t,
		cancel: cancel,
		status: "connecting",
	}
	m.running[t.ID] = rt
	m.mu.Unlock()

	m.emit(rt.snapshot())

	client, cleanupSSH, err := m.dialSSH(ctx, t.SSHConnectionID)
	if err != nil {
		m.failTunnel(t.ID, fmt.Errorf("SSH-транспорт: %w", err))
		return err
	}

	var listeners []net.Listener
	closeListeners := func() {
		for _, ln := range listeners {
			_ = ln.Close()
		}
	}

	switch t.TunnelType {
	case db.TunnelLocal, db.TunnelDynamic:
		localHost := strings.TrimSpace(t.LocalHost)
		if localHost == "" {
			localHost = "127.0.0.1"
		}
		portStr := strconv.Itoa(t.LocalPort)

		isLoopback := localHost == "127.0.0.1" || strings.EqualFold(localHost, "localhost")
		primaryHost := localHost
		if strings.EqualFold(localHost, "localhost") {
			primaryHost = "127.0.0.1"
		}

		ln4, err := net.Listen("tcp4", net.JoinHostPort(primaryHost, portStr))
		if err != nil {
			// Fallback to generic tcp if primaryHost is an IPv6 literal
			ln4, err = net.Listen("tcp", net.JoinHostPort(localHost, portStr))
			if err != nil {
				cleanupSSH()
				m.failTunnel(t.ID, fmt.Errorf("не удалось открыть локальный порт %s:%s: %w", localHost, portStr, err))
				return err
			}
		}
		listeners = append(listeners, ln4)

		// Also listen on IPv6 loopback [::1] so `localhost` in Windows browsers connects with zero delay
		if isLoopback {
			if ln6, err6 := net.Listen("tcp6", net.JoinHostPort("::1", portStr)); err6 == nil {
				listeners = append(listeners, ln6)
			}
		}

	case db.TunnelRemote:
		remoteBind := strings.TrimSpace(t.RemoteHost)
		if remoteBind == "" {
			remoteBind = "127.0.0.1"
		}
		bindAddr := net.JoinHostPort(remoteBind, strconv.Itoa(t.RemotePort))
		ln, err := client.Listen("tcp", bindAddr)
		if err != nil {
			cleanupSSH()
			m.failTunnel(t.ID, fmt.Errorf("не удалось открыть удалённый порт %s: %w", bindAddr, err))
			return err
		}
		listeners = append(listeners, ln)

	default:
		cleanupSSH()
		err = fmt.Errorf("неизвестный тип туннеля: %s", t.TunnelType)
		m.failTunnel(t.ID, err)
		return err
	}

	m.mu.Lock()
	rt.client = client
	rt.cleanupSSH = cleanupSSH
	rt.listeners = listeners
	rt.setStatus("active", "")
	snap := rt.snapshot()
	m.mu.Unlock()
	m.emit(snap)

	// Start accept loops for all listeners
	var acceptWG sync.WaitGroup
	for i, ln := range listeners {
		acceptWG.Add(1)
		isPrimary := i == 0
		go func(l net.Listener, primary bool) {
			defer acceptWG.Done()
			m.acceptLoop(tCtx, rt, l, primary)
		}(ln, isPrimary)
	}

	// Keep-alive loop to detect dropped SSH transport cleanly
	go func() {
		ticker := time.NewTicker(tunnelKeepAliveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-tCtx.Done():
				return
			case <-ticker.C:
				_, _, kerr := client.SendRequest("keepalive@openssh.com", true, nil)
				if kerr != nil {
					closeListeners()
					m.failTunnel(t.ID, fmt.Errorf("SSH-соединение туннеля потеряно (keep-alive): %v", kerr))
					return
				}
			}
		}
	}()

	// Ensure resources clean up once all accept loops finish
	go func() {
		acceptWG.Wait()
		m.Stop(t.ID)
	}()

	return nil
}

func (m *Manager) failTunnel(tunnelID string, err error) {
	m.mu.Lock()
	rt, ok := m.running[tunnelID]
	if ok {
		delete(m.running, tunnelID)
	}
	m.mu.Unlock()
	if !ok {
		return
	}
	rt.closeOnce.Do(func() {
		rt.cancel()
		for _, ln := range rt.listeners {
			_ = ln.Close()
		}
		if rt.cleanupSSH != nil {
			rt.cleanupSSH()
		}
		rt.setStatus("error", err.Error())
		m.emit(rt.snapshot())
	})
}

func (m *Manager) Stop(tunnelID string) {
	m.mu.Lock()
	rt, ok := m.running[tunnelID]
	if ok {
		delete(m.running, tunnelID)
	}
	m.mu.Unlock()
	if !ok {
		return
	}
	rt.closeOnce.Do(func() {
		rt.cancel()
		for _, ln := range rt.listeners {
			_ = ln.Close()
		}
		if rt.cleanupSSH != nil {
			rt.cleanupSSH()
		}
		rt.setStatus("stopped", "")
		m.emit(rt.snapshot())
	})
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.running))
	for id := range m.running {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Stop(id)
	}
}

func (m *Manager) acceptLoop(ctx context.Context, rt *runningTunnel, ln net.Listener, isPrimary bool) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				if isPrimary {
					m.failTunnel(rt.tunnel.ID, fmt.Errorf("туннель остановлен: %w", err))
				}
				return
			}
		}

		go func(c net.Conn) {
			rt.activeConns.Add(1)
			m.emit(rt.snapshot())
			defer func() {
				_ = c.Close()
				rt.activeConns.Add(-1)
				m.emit(rt.snapshot())
			}()

			switch rt.tunnel.TunnelType {
			case db.TunnelLocal:
				remoteHost := strings.TrimSpace(rt.tunnel.RemoteHost)
				if remoteHost == "" {
					remoteHost = "127.0.0.1"
				}
				target := net.JoinHostPort(remoteHost, strconv.Itoa(rt.tunnel.RemotePort))
				remote, err := rt.client.Dial("tcp", target)
				if err != nil {
					if rt.setLastError(fmt.Sprintf("Ошибка проброса к %s: %v", target, err)) {
						m.emit(rt.snapshot())
					}
					return
				}
				if rt.setLastError("") {
					m.emit(rt.snapshot())
				}
				defer remote.Close()
				proxyBidirectional(c, remote, &rt.bytesOut, &rt.bytesIn)

			case db.TunnelRemote:
				localHost := strings.TrimSpace(rt.tunnel.LocalHost)
				if localHost == "" {
					localHost = "127.0.0.1"
				}
				localTarget := net.JoinHostPort(localHost, strconv.Itoa(rt.tunnel.LocalPort))
				localConn, err := net.DialTimeout("tcp", localTarget, 10*time.Second)
				if err != nil {
					if rt.setLastError(fmt.Sprintf("Локальный сервис %s недоступен: %v", localTarget, err)) {
						m.emit(rt.snapshot())
					}
					return
				}
				if rt.setLastError("") {
					m.emit(rt.snapshot())
				}
				defer localConn.Close()
				proxyBidirectional(c, localConn, &rt.bytesIn, &rt.bytesOut)

			case db.TunnelDynamic:
				if err := handleSOCKS5(c, rt.client, &rt.bytesOut, &rt.bytesIn); err != nil {
					if rt.setLastError(fmt.Sprintf("SOCKS5: %v", err)) {
						m.emit(rt.snapshot())
					}
				} else if rt.setLastError("") {
					m.emit(rt.snapshot())
				}
			}
		}(conn)
	}
}

func proxyBidirectional(a, b net.Conn, aToB, bToA *atomic.Int64) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		n, _ := io.Copy(b, a)
		aToB.Add(n)
		if cw, ok := b.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		n, _ := io.Copy(a, b)
		bToA.Add(n)
		if cw, ok := a.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
	}()
	wg.Wait()
}

// handleSOCKS5 implements RFC 1928 CONNECT forwarding through an SSH client (Dynamic -D).
func handleSOCKS5(clientConn net.Conn, sshClient *gossh.Client, bytesOut, bytesIn *atomic.Int64) error {
	header := make([]byte, 2)
	if _, err := io.ReadFull(clientConn, header); err != nil || header[0] != 0x05 {
		return nil
	}
	methods := make([]byte, int(header[1]))
	if _, err := io.ReadFull(clientConn, methods); err != nil {
		return nil
	}
	if _, err := clientConn.Write([]byte{0x05, 0x00}); err != nil {
		return nil
	}

	req := make([]byte, 4)
	if _, err := io.ReadFull(clientConn, req); err != nil || req[0] != 0x05 || req[1] != 0x01 {
		_, _ = clientConn.Write([]byte{0x05, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return nil
	}

	var host string
	switch req[3] {
	case 0x01:
		ip := make([]byte, 4)
		if _, err := io.ReadFull(clientConn, ip); err != nil {
			return nil
		}
		host = net.IP(ip).String()
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(clientConn, lenBuf); err != nil {
			return nil
		}
		dom := make([]byte, int(lenBuf[0]))
		if _, err := io.ReadFull(clientConn, dom); err != nil {
			return nil
		}
		host = string(dom)
	case 0x04:
		ip := make([]byte, 16)
		if _, err := io.ReadFull(clientConn, ip); err != nil {
			return nil
		}
		host = net.IP(ip).String()
	default:
		_, _ = clientConn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return nil
	}

	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(clientConn, portBuf); err != nil {
		return nil
	}
	port := int(binary.BigEndian.Uint16(portBuf))
	target := net.JoinHostPort(host, strconv.Itoa(port))

	remoteConn, err := sshClient.Dial("tcp", target)
	if err != nil {
		_, _ = clientConn.Write([]byte{0x05, 0x05, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return fmt.Errorf("не удалось подключиться к %s: %w", target, err)
	}
	defer remoteConn.Close()

	if _, err := clientConn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return nil
	}

	proxyBidirectional(clientConn, remoteConn, bytesOut, bytesIn)
	return nil
}
