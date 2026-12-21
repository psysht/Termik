package serial

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	goserial "go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

type PortInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsUSB       bool   `json:"isUsb"`
}

type OpenConfig struct {
	PortName   string `json:"portName"`
	BaudRate   int    `json:"baudRate"`
	DataBits   int    `json:"dataBits"`   // 5, 6, 7, 8
	Parity     string `json:"parity"`     // "none" | "odd" | "even" | "mark" | "space"
	StopBits   string `json:"stopBits"`   // "1" | "1.5" | "2"
	LocalEcho  bool   `json:"localEcho"`
	LineEnding string `json:"lineEnding"` // "crlf" | "lf" | "cr"
}

type Callbacks struct {
	OnData   func(sessionID string, dataBase64 string)
	OnClosed func(sessionID string, reason string)
}

type activePort struct {
	id         string
	port       goserial.Port
	localEcho  bool
	lineEnding string
	closeOnce  sync.Once
}

type Manager struct {
	callbacks Callbacks
	mu        sync.Mutex
	sessions  map[string]*activePort
}

func NewManager(callbacks Callbacks) *Manager {
	return &Manager{
		callbacks: callbacks,
		sessions:  make(map[string]*activePort),
	}
}

func (m *Manager) ListPorts() ([]PortInfo, error) {
	detailed, err := enumerator.GetDetailedPortsList()
	if err == nil && len(detailed) > 0 {
		out := make([]PortInfo, 0, len(detailed))
		for _, p := range detailed {
			desc := p.Product
			if desc == "" {
				desc = p.Name
			}
			out = append(out, PortInfo{
				Name:        p.Name,
				Description: desc,
				IsUSB:       p.IsUSB,
			})
		}
		return out, nil
	}

	names, err := goserial.GetPortsList()
	if err != nil {
		return nil, err
	}
	out := make([]PortInfo, 0, len(names))
	for _, n := range names {
		out = append(out, PortInfo{Name: n, Description: n})
	}
	return out, nil
}

func (m *Manager) Open(cfg OpenConfig) (string, error) {
	if cfg.PortName == "" {
		return "", errors.New("не указан COM-порт")
	}
	if cfg.BaudRate <= 0 {
		cfg.BaudRate = 115200
	}
	if cfg.DataBits == 0 {
		cfg.DataBits = 8
	}

	mode := &goserial.Mode{
		BaudRate: cfg.BaudRate,
		DataBits: cfg.DataBits,
		Parity:   parseParity(cfg.Parity),
		StopBits: parseStopBits(cfg.StopBits),
	}

	port, err := goserial.Open(cfg.PortName, mode)
	if err != nil {
		return "", fmt.Errorf("не удалось открыть %s: %w", cfg.PortName, err)
	}

	id := uuid.NewString()
	ap := &activePort{
		id:         id,
		port:       port,
		localEcho:  cfg.LocalEcho,
		lineEnding: cfg.LineEnding,
	}

	m.mu.Lock()
	m.sessions[id] = ap
	m.mu.Unlock()

	go m.readLoop(ap)
	return id, nil
}

func (m *Manager) readLoop(ap *activePort) {
	buf := make([]byte, 4096)
	for {
		n, err := ap.port.Read(buf)
		if n > 0 && m.callbacks.OnData != nil {
			enc := base64.StdEncoding.EncodeToString(buf[:n])
			m.callbacks.OnData(ap.id, enc)
		}
		if err != nil {
			m.closeInternal(ap.id, fmt.Sprintf("COM-порт закрыт: %v", err))
			return
		}
	}
}

func (m *Manager) Write(sessionID, data string) error {
	m.mu.Lock()
	ap, ok := m.sessions[sessionID]
	m.mu.Unlock()
	if !ok {
		return errors.New("Serial-сессия не найдена")
	}

	out := data
	if out == "\r" {
		switch ap.lineEnding {
		case "crlf":
			out = "\r\n"
		case "lf":
			out = "\n"
		default:
			out = "\r"
		}
	}

	if _, err := ap.port.Write([]byte(out)); err != nil {
		return err
	}
	if ap.localEcho && m.callbacks.OnData != nil {
		echo := out
		if echo == "\r" {
			echo = "\r\n"
		}
		m.callbacks.OnData(sessionID, base64.StdEncoding.EncodeToString([]byte(echo)))
	}
	return nil
}

func (m *Manager) Close(sessionID string) {
	m.closeInternal(sessionID, "COM-порт отключён пользователем")
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.closeInternal(id, "Приложение закрывается")
	}
}

func (m *Manager) closeInternal(sessionID, reason string) {
	m.mu.Lock()
	ap, ok := m.sessions[sessionID]
	if ok {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if !ok {
		return
	}
	ap.closeOnce.Do(func() {
		_ = ap.port.Close()
		if m.callbacks.OnClosed != nil {
			m.callbacks.OnClosed(sessionID, reason)
		}
	})
}

func parseParity(p string) goserial.Parity {
	switch strings.ToLower(p) {
	case "odd":
		return goserial.OddParity
	case "even":
		return goserial.EvenParity
	case "mark":
		return goserial.MarkParity
	case "space":
		return goserial.SpaceParity
	default:
		return goserial.NoParity
	}
}

func parseStopBits(s string) goserial.StopBits {
	switch s {
	case "1.5":
		return goserial.OnePointFiveStopBits
	case "2":
		return goserial.TwoStopBits
	default:
		return goserial.OneStopBit
	}
}
