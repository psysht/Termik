package vnc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	gossh "golang.org/x/crypto/ssh"
)

type SessionInfo struct {
	SessionID string `json:"sessionId"`
	WSURL     string `json:"wsUrl"`
	Password  string `json:"password"`
}

type vncSession struct {
	id         string
	token      string
	targetAddr string
	sshClient  *gossh.Client
	cleanupSSH func()
	mu         sync.Mutex
	tcpConn    net.Conn
	wsConn     *websocket.Conn
	closeOnce  sync.Once
}

type Manager struct {
	mu       sync.Mutex
	server   *http.Server
	port     int
	sessions map[string]*vncSession
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  64 * 1024,
	WriteBufferSize: 64 * 1024,
	Subprotocols:    []string{"binary"},
	CheckOrigin: func(r *http.Request) bool {
		// Strictly local loopback server + per-session random token checked in handler.
		return true
	},
}

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*vncSession),
	}
}

func (m *Manager) ensureServerLocked() error {
	if m.server != nil {
		return nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("не удалось запустить локальный VNC-прокси: %w", err)
	}
	m.port = ln.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	mux.HandleFunc("/vnc", m.handleWS)
	srv := &http.Server{Handler: mux}
	m.server = srv

	go func() {
		_ = srv.Serve(ln)
	}()
	return nil
}

// Open registers a VNC proxy session. If sshClient is non-nil, TCP connects through that SSH tunnel.
func (m *Manager) Open(host string, port int, password string, sshClient *gossh.Client, cleanupSSH func()) (*SessionInfo, error) {
	if host == "" {
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return nil, errors.New("не указан хост VNC")
	}
	if port <= 0 {
		port = 5900
	}

	m.mu.Lock()
	if err := m.ensureServerLocked(); err != nil {
		m.mu.Unlock()
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return nil, err
	}

	tokenBytes := make([]byte, 24)
	_, _ = rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)
	id := uuid.NewString()

	vs := &vncSession{
		id:         id,
		token:      token,
		targetAddr: net.JoinHostPort(host, strconv.Itoa(port)),
		sshClient:  sshClient,
		cleanupSSH: cleanupSSH,
	}
	m.sessions[id] = vs
	listenPort := m.port
	m.mu.Unlock()

	wsURL := fmt.Sprintf("ws://127.0.0.1:%d/vnc?id=%s&token=%s", listenPort, id, token)
	return &SessionInfo{
		SessionID: id,
		WSURL:     wsURL,
		Password:  password,
	}, nil
}

func (m *Manager) handleWS(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	token := r.URL.Query().Get("token")

	m.mu.Lock()
	vs, ok := m.sessions[id]
	m.mu.Unlock()
	if !ok || token == "" || token != vs.token {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var tcpConn net.Conn
	var err error
	if vs.sshClient != nil {
		tcpConn, err = vs.sshClient.Dial("tcp", vs.targetAddr)
	} else {
		tcpConn, err = net.DialTimeout("tcp", vs.targetAddr, 12*time.Second)
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("dial vnc target failed: %v", err), http.StatusBadGateway)
		return
	}

	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		_ = tcpConn.Close()
		return
	}

	vs.mu.Lock()
	if vs.tcpConn != nil {
		_ = vs.tcpConn.Close()
	}
	if vs.wsConn != nil {
		_ = vs.wsConn.Close()
	}
	vs.tcpConn = tcpConn
	vs.wsConn = wsConn
	vs.mu.Unlock()

	done := make(chan struct{}, 2)

	// TCP -> WebSocket
	go func() {
		defer func() { done <- struct{}{} }()
		buf := make([]byte, 32*1024)
		for {
			n, rerr := tcpConn.Read(buf)
			if n > 0 {
				if werr := wsConn.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}()

	// WebSocket -> TCP
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			msgType, payload, rerr := wsConn.ReadMessage()
			if rerr != nil {
				return
			}
			if msgType == websocket.BinaryMessage || msgType == websocket.TextMessage {
				if _, werr := tcpConn.Write(payload); werr != nil {
					return
				}
			}
		}
	}()

	<-done
	_ = tcpConn.Close()
	_ = wsConn.Close()
}

func (m *Manager) Close(id string) {
	m.mu.Lock()
	vs, ok := m.sessions[id]
	if ok {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	if !ok {
		return
	}
	vs.closeOnce.Do(func() {
		vs.mu.Lock()
		if vs.tcpConn != nil {
			_ = vs.tcpConn.Close()
		}
		if vs.wsConn != nil {
			_ = vs.wsConn.Close()
		}
		vs.mu.Unlock()
		if vs.cleanupSSH != nil {
			vs.cleanupSSH()
		}
	})
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	srv := m.server
	m.server = nil
	m.mu.Unlock()

	for _, id := range ids {
		m.Close(id)
	}
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}
