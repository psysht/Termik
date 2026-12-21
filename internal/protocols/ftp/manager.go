package ftp

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	goftp "github.com/jlaffaye/ftp"

	sftpproto "termik/internal/protocols/sftp"
)

const maxEditableFileSize = 2 * 1024 * 1024

type ConnectConfig struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	TLSMode       string `json:"tlsMode"` // "none" | "explicit" | "implicit"
	SkipTLSVerify bool   `json:"skipTlsVerify"`
}

type session struct {
	id   string
	mu   sync.Mutex
	conn *goftp.ServerConn
}

type Manager struct {
	mu         sync.Mutex
	sessions   map[string]*session
	onProgress func(sftpproto.TransferProgress)
}

func NewManager(onProgress func(sftpproto.TransferProgress)) *Manager {
	return &Manager{
		sessions:   make(map[string]*session),
		onProgress: onProgress,
	}
}

func (m *Manager) Connect(cfg ConnectConfig) (string, error) {
	if cfg.Host == "" {
		return "", errors.New("не указан FTP-хост")
	}
	port := cfg.Port
	if port <= 0 {
		if cfg.TLSMode == "implicit" {
			port = 990
		} else {
			port = 21
		}
	}
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(port))

	opts := []goftp.DialOption{
		goftp.DialWithTimeout(15 * time.Second),
	}

	tlsCfg := &tls.Config{
		ServerName:         cfg.Host,
		InsecureSkipVerify: cfg.SkipTLSVerify,
	}
	switch strings.ToLower(cfg.TLSMode) {
	case "explicit":
		opts = append(opts, goftp.DialWithExplicitTLS(tlsCfg))
	case "implicit":
		opts = append(opts, goftp.DialWithTLS(tlsCfg))
	}

	c, err := goftp.Dial(addr, opts...)
	if err != nil {
		return "", fmt.Errorf("ошибка подключения к FTP %s: %w", addr, err)
	}

	user := cfg.Username
	pass := cfg.Password
	if user == "" {
		user = "anonymous"
		if pass == "" {
			pass = "anonymous@termik"
		}
	}

	if err := c.Login(user, pass); err != nil {
		_ = c.Quit()
		return "", fmt.Errorf("ошибка авторизации FTP: %w", err)
	}

	id := uuid.NewString()
	m.mu.Lock()
	m.sessions[id] = &session{id: id, conn: c}
	m.mu.Unlock()
	return id, nil
}

func (m *Manager) get(id string) (*session, error) {
	m.mu.Lock()
	s, ok := m.sessions[id]
	m.mu.Unlock()
	if !ok {
		return nil, errors.New("FTP-сессия не найдена")
	}
	return s, nil
}

func (m *Manager) Close(id string) {
	m.mu.Lock()
	s, ok := m.sessions[id]
	if ok {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	if !ok {
		return
	}
	s.mu.Lock()
	_ = s.conn.Quit()
	s.mu.Unlock()
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Close(id)
	}
}

func (m *Manager) ListDir(id, targetPath string) (*sftpproto.ListResult, error) {
	s, err := m.get(id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	resolved := targetPath
	if resolved == "" || resolved == "." || resolved == "~" {
		if cur, err := s.conn.CurrentDir(); err == nil && cur != "" {
			resolved = cur
		} else {
			resolved = "/"
		}
	}
	if !strings.HasPrefix(resolved, "/") {
		resolved = "/" + resolved
	}
	resolved = path.Clean(resolved)

	rawEntries, err := s.conn.List(resolved)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать каталог %s: %w", resolved, err)
	}

	entries := make([]sftpproto.FileEntry, 0, len(rawEntries))
	for _, e := range rawEntries {
		if e.Name == "." || e.Name == ".." {
			continue
		}
		isDir := e.Type == goftp.EntryTypeFolder
		isLink := e.Type == goftp.EntryTypeLink
		full := path.Join(resolved, e.Name)
		entries = append(entries, sftpproto.FileEntry{
			Name:       e.Name,
			FullPath:   full,
			Size:       int64(e.Size),
			IsDir:      isDir,
			IsSymlink:  isLink,
			ModeString: "",
			ModeOctal:  "—",
			ModTime:    e.Time,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Name < entries[j].Name
	})

	return &sftpproto.ListResult{
		Path:    resolved,
		Entries: entries,
	}, nil
}

func (m *Manager) Mkdir(id, remotePath string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.MakeDir(remotePath)
}

func (m *Manager) Rename(id, oldPath, newPath string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.Rename(oldPath, newPath)
}

func (m *Manager) Delete(id, remotePath string, isDir bool) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if isDir {
		return s.conn.RemoveDirRecur(remotePath)
	}
	if err := s.conn.Delete(remotePath); err != nil {
		// Fallback if caller didn't know it's a directory
		if rerr := s.conn.RemoveDirRecur(remotePath); rerr == nil {
			return nil
		}
		return err
	}
	return nil
}

func (m *Manager) ReadTextFile(id, remotePath string) (string, error) {
	s, err := m.get(id)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	resp, err := s.conn.Retr(remotePath)
	if err != nil {
		return "", err
	}
	defer resp.Close()

	data, err := io.ReadAll(io.LimitReader(resp, maxEditableFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxEditableFileSize {
		return "", errors.New("файл слишком большой для встроенного редактора (лимит 2 МБ)")
	}
	return string(data), nil
}

func (m *Manager) WriteTextFile(id, remotePath, content string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.Stor(remotePath, bytes.NewReader([]byte(content)))
}

func (m *Manager) DownloadFile(id, remotePath, localPath string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	total, _ := s.conn.FileSize(remotePath)
	resp, err := s.conn.Retr(remotePath)
	if err != nil {
		return err
	}
	defer resp.Close()

	dst, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	return m.copyWithProgress(id, "download", path.Base(remotePath), total, dst, resp)
}

func (m *Manager) UploadFile(id, localPath, remoteDir string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	st, err := os.Stat(localPath)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return errors.New("выберите файлы для загрузки")
	}

	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()

	s.mu.Lock()
	defer s.mu.Unlock()

	fileName := filepath.Base(localPath)
	remotePath := path.Join(remoteDir, fileName)

	pr, pw := io.Pipe()
	errCh := make(chan error, 1)
	go func() {
		err := m.copyWithProgress(id, "upload", fileName, st.Size(), pw, src)
		_ = pw.CloseWithError(err)
		errCh <- err
	}()

	storErr := s.conn.Stor(remotePath, pr)
	_ = pr.Close()
	copyErr := <-errCh
	if storErr != nil {
		return storErr
	}
	return copyErr
}

func (m *Manager) copyWithProgress(sessionID, direction, fileName string, total int64, dst io.Writer, src io.Reader) error {
	transferID := uuid.NewString()
	emit := func(done int64, status, errMsg string) {
		if m.onProgress != nil {
			m.onProgress(sftpproto.TransferProgress{
				TransferID: transferID,
				SessionID:  sessionID,
				Direction:  direction,
				FileName:   fileName,
				DoneBytes:  done,
				TotalBytes: total,
				Status:     status,
				Error:      errMsg,
			})
		}
	}

	emit(0, "running", "")
	buf := make([]byte, 64*1024)
	var done int64
	lastEmit := time.Now()

	for {
		n, rerr := src.Read(buf)
		if n > 0 {
			wn, werr := dst.Write(buf[:n])
			done += int64(wn)
			if werr != nil {
				emit(done, "error", werr.Error())
				return werr
			}
			if time.Since(lastEmit) >= 120*time.Millisecond {
				emit(done, "running", "")
				lastEmit = time.Now()
			}
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			emit(done, "error", rerr.Error())
			return rerr
		}
	}
	emit(done, "done", "")
	return nil
}
