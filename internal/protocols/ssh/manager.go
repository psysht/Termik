package ssh

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	gossh "golang.org/x/crypto/ssh"

	"termik/internal/db"
)

type ConnectConfig struct {
	Host           string
	Port           int
	Username       string
	AuthType       db.AuthType
	Password       string
	PrivateKey     string
	PrivateKeyPath string
	Passphrase     string
	Cols           int
	Rows           int
	KeepAliveSec   int
	JumpChain      []JumpHop // Ordered from outermost bastion to closest bastion
}

type JumpHop struct {
	Host           string
	Port           int
	Username       string
	AuthType       db.AuthType
	Password       string
	PrivateKey     string
	PrivateKeyPath string
	Passphrase     string
}

type HostKeyPrompt struct {
	RequestID   string `json:"requestId"`
	HostPort    string `json:"hostPort"`
	KeyType     string `json:"keyType"`
	Fingerprint string `json:"fingerprint"`
}

type Callbacks struct {
	OnData          func(sessionID string, dataBase64 string)
	OnClosed        func(sessionID string, reason string)
	OnHostKeyPrompt func(prompt HostKeyPrompt)
}

type activeSession struct {
	id          string
	client      *gossh.Client
	jumpClients []*gossh.Client
	session     *gossh.Session
	stdin       io.WriteCloser
	cancel      context.CancelFunc
	closeOnce   sync.Once
}

type Manager struct {
	store     *db.Store
	callbacks Callbacks

	mu        sync.Mutex
	sessions  map[string]*activeSession
	hostWaits map[string]chan bool
}

func NewManager(store *db.Store, callbacks Callbacks) *Manager {
	return &Manager{
		store:     store,
		callbacks: callbacks,
		sessions:  make(map[string]*activeSession),
		hostWaits: make(map[string]chan bool),
	}
}

func (m *Manager) RespondHostKey(requestID string, trust bool) {
	m.mu.Lock()
	ch, ok := m.hostWaits[requestID]
	if ok {
		delete(m.hostWaits, requestID)
	}
	m.mu.Unlock()
	if ok {
		select {
		case ch <- trust:
		default:
		}
	}
}

func (m *Manager) GetClient(sessionID string) (*gossh.Client, error) {
	m.mu.Lock()
	as, ok := m.sessions[sessionID]
	m.mu.Unlock()
	if !ok {
		return nil, errors.New("SSH-сессия не найдена")
	}
	return as.client, nil
}

// DialTransport establishes an SSH client (including any ProxyJump hops) without starting a PTY shell.
// The returned cleanup function closes both the target client and all jump clients.
func (m *Manager) DialTransport(ctx context.Context, cfg ConnectConfig) (*gossh.Client, func(), error) {
	if cfg.Host == "" {
		return nil, nil, errors.New("не указан хост")
	}
	if cfg.Port <= 0 {
		cfg.Port = 22
	}
	if cfg.Username == "" {
		return nil, nil, errors.New("не указано имя пользователя")
	}

	var jumpClients []*gossh.Client
	cleanupJumps := func() {
		for i := len(jumpClients) - 1; i >= 0; i-- {
			_ = jumpClients[i].Close()
		}
	}

	var prevClient *gossh.Client
	for _, hop := range cfg.JumpChain {
		hopPort := hop.Port
		if hopPort <= 0 {
			hopPort = 22
		}
		hopAddr := net.JoinHostPort(hop.Host, fmt.Sprintf("%d", hopPort))
		hopClientCfg, err := m.buildClientConfig(hopAddr, hop.Username, hop.AuthType, hop.Password, hop.PrivateKey, hop.PrivateKeyPath, hop.Passphrase)
		if err != nil {
			cleanupJumps()
			return nil, nil, fmt.Errorf("jump-хост %s: %w", hopAddr, err)
		}
		var nextClient *gossh.Client
		if prevClient == nil {
			nextClient, err = dialDirect(ctx, hopAddr, hopClientCfg)
		} else {
			nextClient, err = dialThroughJump(prevClient, hopAddr, hopClientCfg)
		}
		if err != nil {
			cleanupJumps()
			return nil, nil, fmt.Errorf("подключение к jump-хосту %s: %w", hopAddr, err)
		}
		jumpClients = append(jumpClients, nextClient)
		prevClient = nextClient
	}

	targetAddr := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	clientCfg, err := m.buildClientConfig(targetAddr, cfg.Username, cfg.AuthType, cfg.Password, cfg.PrivateKey, cfg.PrivateKeyPath, cfg.Passphrase)
	if err != nil {
		cleanupJumps()
		return nil, nil, err
	}

	var client *gossh.Client
	if prevClient == nil {
		client, err = dialDirect(ctx, targetAddr, clientCfg)
	} else {
		client, err = dialThroughJump(prevClient, targetAddr, clientCfg)
	}
	if err != nil {
		cleanupJumps()
		return nil, nil, fmt.Errorf("ошибка SSH-подключения к %s: %w", targetAddr, err)
	}

	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			_ = client.Close()
			cleanupJumps()
		})
	}
	return client, cleanup, nil
}

func (m *Manager) Connect(ctx context.Context, cfg ConnectConfig) (string, error) {
	if cfg.Host == "" {
		return "", errors.New("не указан хост")
	}
	if cfg.Port <= 0 {
		cfg.Port = 22
	}
	if cfg.Username == "" {
		return "", errors.New("не указано имя пользователя")
	}
	if cfg.Cols <= 0 {
		cfg.Cols = 100
	}
	if cfg.Rows <= 0 {
		cfg.Rows = 30
	}
	if cfg.KeepAliveSec <= 0 {
		cfg.KeepAliveSec = 30
	}

	var jumpClients []*gossh.Client
	cleanupJumps := func() {
		for i := len(jumpClients) - 1; i >= 0; i-- {
			_ = jumpClients[i].Close()
		}
	}

	var prevClient *gossh.Client
	for _, hop := range cfg.JumpChain {
		hopPort := hop.Port
		if hopPort <= 0 {
			hopPort = 22
		}
		hopAddr := net.JoinHostPort(hop.Host, fmt.Sprintf("%d", hopPort))
		hopClientCfg, err := m.buildClientConfig(hopAddr, hop.Username, hop.AuthType, hop.Password, hop.PrivateKey, hop.PrivateKeyPath, hop.Passphrase)
		if err != nil {
			cleanupJumps()
			return "", fmt.Errorf("jump-хост %s: %w", hopAddr, err)
		}
		var nextClient *gossh.Client
		if prevClient == nil {
			nextClient, err = dialDirect(ctx, hopAddr, hopClientCfg)
		} else {
			nextClient, err = dialThroughJump(prevClient, hopAddr, hopClientCfg)
		}
		if err != nil {
			cleanupJumps()
			return "", fmt.Errorf("подключение к jump-хосту %s: %w", hopAddr, err)
		}
		jumpClients = append(jumpClients, nextClient)
		prevClient = nextClient
	}

	targetAddr := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	clientCfg, err := m.buildClientConfig(targetAddr, cfg.Username, cfg.AuthType, cfg.Password, cfg.PrivateKey, cfg.PrivateKeyPath, cfg.Passphrase)
	if err != nil {
		cleanupJumps()
		return "", err
	}

	var client *gossh.Client
	if prevClient == nil {
		client, err = dialDirect(ctx, targetAddr, clientCfg)
	} else {
		client, err = dialThroughJump(prevClient, targetAddr, clientCfg)
	}
	if err != nil {
		cleanupJumps()
		return "", fmt.Errorf("ошибка SSH-подключения к %s: %w", targetAddr, err)
	}

	sshSess, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		cleanupJumps()
		return "", fmt.Errorf("не удалось открыть SSH-сессию: %w", err)
	}

	modes := gossh.TerminalModes{
		gossh.ECHO:          1,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}
	if err := sshSess.RequestPty("xterm-256color", cfg.Rows, cfg.Cols, modes); err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		cleanupJumps()
		return "", fmt.Errorf("не удалось запросить PTY: %w", err)
	}

	stdin, err := sshSess.StdinPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		cleanupJumps()
		return "", err
	}
	stdout, err := sshSess.StdoutPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		cleanupJumps()
		return "", err
	}
	stderr, err := sshSess.StderrPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		cleanupJumps()
		return "", err
	}

	if err := sshSess.Shell(); err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		cleanupJumps()
		return "", fmt.Errorf("не удалось запустить оболочку shell: %w", err)
	}

	sessionID := uuid.NewString()
	sessCtx, cancel := context.WithCancel(context.Background())

	as := &activeSession{
		id:          sessionID,
		client:      client,
		jumpClients: jumpClients,
		session:     sshSess,
		stdin:       stdin,
		cancel:      cancel,
	}

	m.mu.Lock()
	m.sessions[sessionID] = as
	m.mu.Unlock()

	// Stream stdout and stderr
	go m.pipeOutput(sessionID, stdout)
	go m.pipeOutput(sessionID, stderr)

	// Keep-alive loop
	go func() {
		ticker := time.NewTicker(time.Duration(cfg.KeepAliveSec) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-sessCtx.Done():
				return
			case <-ticker.C:
				_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
				if err != nil {
					m.closeInternal(sessionID, "Соединение потеряно (keep-alive)")
					return
				}
			}
		}
	}()

	// Wait for session exit
	go func() {
		err := sshSess.Wait()
		reason := "Сессия завершена"
		if err != nil && !errors.Is(err, io.EOF) {
			reason = fmt.Sprintf("Сессия закрыта: %v", err)
		}
		m.closeInternal(sessionID, reason)
	}()

	return sessionID, nil
}

func (m *Manager) Write(sessionID string, data string) error {
	m.mu.Lock()
	as, ok := m.sessions[sessionID]
	m.mu.Unlock()
	if !ok {
		return errors.New("сессия не найдена")
	}
	_, err := as.stdin.Write([]byte(data))
	return err
}

func (m *Manager) Resize(sessionID string, cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return nil
	}
	m.mu.Lock()
	as, ok := m.sessions[sessionID]
	m.mu.Unlock()
	if !ok {
		return nil
	}
	return as.session.WindowChange(rows, cols)
}

func (m *Manager) Close(sessionID string) {
	m.closeInternal(sessionID, "Отключено пользователем")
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
	as, ok := m.sessions[sessionID]
	if ok {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if !ok {
		return
	}

	as.closeOnce.Do(func() {
		as.cancel()
		_ = as.stdin.Close()
		_ = as.session.Close()
		_ = as.client.Close()
		for i := len(as.jumpClients) - 1; i >= 0; i-- {
			_ = as.jumpClients[i].Close()
		}
		if m.callbacks.OnClosed != nil {
			m.callbacks.OnClosed(sessionID, reason)
		}
	})
}

func (m *Manager) pipeOutput(sessionID string, r io.Reader) {
	buf := make([]byte, 16*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 && m.callbacks.OnData != nil {
			encoded := base64.StdEncoding.EncodeToString(buf[:n])
			m.callbacks.OnData(sessionID, encoded)
		}
		if err != nil {
			return
		}
	}
}

func (m *Manager) buildClientConfig(hostPort, username string, authType db.AuthType, password, privKey, privKeyPath, passphrase string) (*gossh.ClientConfig, error) {
	var authMethods []gossh.AuthMethod

	switch authType {
	case db.AuthKey:
		if privKey == "" {
			return nil, errors.New("не указан приватный SSH-ключ")
		}
		signer, err := parsePrivateKey([]byte(privKey), passphrase)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения SSH-ключа: %w", err)
		}
		authMethods = append(authMethods, gossh.PublicKeys(signer))
	case db.AuthKeyFile:
		if privKeyPath == "" {
			return nil, errors.New("не указан путь к файлу SSH-ключа")
		}
		raw, err := os.ReadFile(privKeyPath)
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать файл ключа %s: %w", privKeyPath, err)
		}
		signer, err := parsePrivateKey(raw, passphrase)
		if err != nil {
			return nil, fmt.Errorf("ошибка разбора файла ключа: %w", err)
		}
		authMethods = append(authMethods, gossh.PublicKeys(signer))
	default:
		if password != "" {
			authMethods = append(authMethods, gossh.Password(password))
			authMethods = append(authMethods, gossh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = password
				}
				return answers, nil
			}))
		}
	}

	if len(authMethods) == 0 {
		return nil, errors.New("не заданы данные для аутентификации (пароль или SSH-ключ)")
	}

	return &gossh.ClientConfig{
		User:            username,
		Auth:            authMethods,
		HostKeyCallback: m.hostKeyCallback(hostPort),
		Timeout:         15 * time.Second,
	}, nil
}

func (m *Manager) hostKeyCallback(hostPort string) gossh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key gossh.PublicKey) error {
		keyType := key.Type()
		fp := gossh.FingerprintSHA256(key)
		pubB64 := base64.StdEncoding.EncodeToString(key.Marshal())

		existing, err := m.store.GetKnownHost(hostPort)
		if err == nil {
			if existing.PublicKeyB64 == pubB64 {
				_ = m.store.SaveKnownHost(existing)
				return nil
			}
			return fmt.Errorf(
				"КЛЮЧ ХОСТА ИЗМЕНИЛСЯ для %s! Сохранён: %s, получен: %s. Удалите старый ключ в Настройках → Известные хосты, если сервер был переустановлен",
				hostPort, existing.Fingerprint, fp,
			)
		}

		// Unknown host: prompt user if callback is available
		if m.callbacks.OnHostKeyPrompt == nil {
			return errors.New("неизвестный ключ хоста и отсутствует обработчик подтверждения")
		}

		reqID := uuid.NewString()
		ch := make(chan bool, 1)
		m.mu.Lock()
		m.hostWaits[reqID] = ch
		m.mu.Unlock()

		m.callbacks.OnHostKeyPrompt(HostKeyPrompt{
			RequestID:   reqID,
			HostPort:    hostPort,
			KeyType:     keyType,
			Fingerprint: fp,
		})

		select {
		case trusted := <-ch:
			if !trusted {
				return errors.New("ключ хоста отклонён пользователем")
			}
			return m.store.SaveKnownHost(&db.KnownHost{
				HostPort:     hostPort,
				KeyType:      keyType,
				Fingerprint:  fp,
				PublicKeyB64: pubB64,
			})
		case <-time.After(60 * time.Second):
			m.mu.Lock()
			delete(m.hostWaits, reqID)
			m.mu.Unlock()
			return errors.New("истекло время ожидания подтверждения ключа хоста")
		}
	}
}

func parsePrivateKey(pemBytes []byte, passphrase string) (gossh.Signer, error) {
	if passphrase != "" {
		return gossh.ParsePrivateKeyWithPassphrase(pemBytes, []byte(passphrase))
	}
	return gossh.ParsePrivateKey(pemBytes)
}

func dialDirect(ctx context.Context, addr string, cfg *gossh.ClientConfig) (*gossh.Client, error) {
	d := &net.Dialer{Timeout: cfg.Timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	c, chans, reqs, err := gossh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return gossh.NewClient(c, chans, reqs), nil
}

func dialThroughJump(jump *gossh.Client, addr string, cfg *gossh.ClientConfig) (*gossh.Client, error) {
	conn, err := jump.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	c, chans, reqs, err := gossh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return gossh.NewClient(c, chans, reqs), nil
}
