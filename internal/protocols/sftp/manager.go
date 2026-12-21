package sftp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	pkgsftp "github.com/pkg/sftp"
	gossh "golang.org/x/crypto/ssh"
)

const maxEditableFileSize = 2 * 1024 * 1024 // 2 MiB

type FileEntry struct {
	Name       string    `json:"name"`
	FullPath   string    `json:"fullPath"`
	Size       int64     `json:"size"`
	IsDir      bool      `json:"isDir"`
	IsSymlink  bool      `json:"isSymlink"`
	ModeString string    `json:"modeString"`
	ModeOctal  string    `json:"modeOctal"`
	ModTime    time.Time `json:"modTime"`
}

type ListResult struct {
	Path    string      `json:"path"`
	Entries []FileEntry `json:"entries"`
}

type TransferProgress struct {
	TransferID string `json:"transferId"`
	SessionID  string `json:"sessionId"`
	Direction  string `json:"direction"` // "upload" | "download"
	FileName   string `json:"fileName"`
	DoneBytes  int64  `json:"doneBytes"`
	TotalBytes int64  `json:"totalBytes"`
	Status     string `json:"status"` // "running" | "done" | "error"
	Error      string `json:"error,omitempty"`
}

type session struct {
	id      string
	client  *pkgsftp.Client
	cleanup func() // non-nil for standalone sessions (closes underlying SSH transport)
}

type Manager struct {
	mu         sync.Mutex
	sessions   map[string]*session
	onProgress func(TransferProgress)
}

func NewManager(onProgress func(TransferProgress)) *Manager {
	return &Manager{
		sessions:   make(map[string]*session),
		onProgress: onProgress,
	}
}

// OpenAttached opens an SFTP subsystem on an existing SSH client (side-panel mode).
func (m *Manager) OpenAttached(sshClient *gossh.Client) (string, error) {
	return m.open(sshClient, nil)
}

// OpenStandalone opens an SFTP subsystem that owns the underlying SSH transport.
func (m *Manager) OpenStandalone(sshClient *gossh.Client, cleanup func()) (string, error) {
	return m.open(sshClient, cleanup)
}

func (m *Manager) open(sshClient *gossh.Client, cleanup func()) (string, error) {
	c, err := pkgsftp.NewClient(sshClient)
	if err != nil {
		if cleanup != nil {
			cleanup()
		}
		return "", fmt.Errorf("не удалось открыть SFTP-подсистему: %w", err)
	}
	id := uuid.NewString()
	m.mu.Lock()
	m.sessions[id] = &session{
		id:      id,
		client:  c,
		cleanup: cleanup,
	}
	m.mu.Unlock()
	return id, nil
}

func (m *Manager) get(id string) (*pkgsftp.Client, error) {
	m.mu.Lock()
	s, ok := m.sessions[id]
	m.mu.Unlock()
	if !ok {
		return nil, errors.New("SFTP-сессия не найдена")
	}
	return s.client, nil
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
	_ = s.client.Close()
	if s.cleanup != nil {
		s.cleanup()
	}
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

func (m *Manager) ListDir(id, targetPath string) (*ListResult, error) {
	c, err := m.get(id)
	if err != nil {
		return nil, err
	}

	resolved := targetPath
	if resolved == "" || resolved == "." || resolved == "~" {
		if wd, err := c.Getwd(); err == nil && wd != "" {
			resolved = wd
		} else {
			resolved = "/"
		}
	} else {
		if rp, err := c.RealPath(resolved); err == nil && rp != "" {
			resolved = rp
		}
	}

	infos, err := c.ReadDir(resolved)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать каталог %s: %w", resolved, err)
	}

	entries := make([]FileEntry, 0, len(infos))
	for _, info := range infos {
		full := path.Join(resolved, info.Name())
		isSymlink := info.Mode()&os.ModeSymlink != 0
		isDir := info.IsDir()
		if isSymlink {
			if st, serr := c.Stat(full); serr == nil && st.IsDir() {
				isDir = true
			}
		}
		entries = append(entries, FileEntry{
			Name:       info.Name(),
			FullPath:   full,
			Size:       info.Size(),
			IsDir:      isDir,
			IsSymlink:  isSymlink,
			ModeString: info.Mode().String(),
			ModeOctal:  fmt.Sprintf("%04o", info.Mode().Perm()),
			ModTime:    info.ModTime(),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Name < entries[j].Name
	})

	return &ListResult{
		Path:    resolved,
		Entries: entries,
	}, nil
}

func (m *Manager) Mkdir(id, remotePath string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	return c.MkdirAll(remotePath)
}

func (m *Manager) Rename(id, oldPath, newPath string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	return c.Rename(oldPath, newPath)
}

func (m *Manager) Delete(id, remotePath string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	info, err := c.Lstat(remotePath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return c.Remove(remotePath)
	}
	return removeDirRecursive(c, remotePath)
}

func removeDirRecursive(c *pkgsftp.Client, dirPath string) error {
	entries, err := c.ReadDir(dirPath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		child := path.Join(dirPath, e.Name())
		if e.IsDir() && e.Mode()&os.ModeSymlink == 0 {
			if err := removeDirRecursive(c, child); err != nil {
				return err
			}
		} else {
			if err := c.Remove(child); err != nil {
				return err
			}
		}
	}
	return c.RemoveDirectory(dirPath)
}

func (m *Manager) Chmod(id, remotePath string, mode uint32) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	return c.Chmod(remotePath, os.FileMode(mode))
}

func (m *Manager) ReadTextFile(id, remotePath string) (string, error) {
	c, err := m.get(id)
	if err != nil {
		return "", err
	}
	st, err := c.Stat(remotePath)
	if err != nil {
		return "", err
	}
	if st.IsDir() {
		return "", errors.New("нельзя открыть каталог как текстовый файл")
	}
	if st.Size() > maxEditableFileSize {
		return "", fmt.Errorf("файл слишком большой для встроенного редактора (%d МБ, лимит 2 МБ)", st.Size()/(1024*1024))
	}
	f, err := c.Open(remotePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxEditableFileSize+1))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (m *Manager) WriteTextFile(id, remotePath, content string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	f, err := c.OpenFile(remotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.WriteString(f, content)
	return err
}

func (m *Manager) DownloadFile(id, remotePath, localPath string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	st, err := c.Stat(remotePath)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return errors.New("скачивание каталогов пока не поддерживается — выберите файл")
	}

	src, err := c.Open(remotePath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	return m.copyWithProgress(id, "download", path.Base(remotePath), st.Size(), dst, src)
}

func (m *Manager) UploadFile(id, localPath, remoteDir string) error {
	c, err := m.get(id)
	if err != nil {
		return err
	}
	st, err := os.Stat(localPath)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return errors.New("загрузка целых папок пока не поддерживается — выберите файлы")
	}

	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()

	fileName := filepath.Base(localPath)
	remotePath := path.Join(remoteDir, fileName)
	dst, err := c.Create(remotePath)
	if err != nil {
		return err
	}
	defer dst.Close()

	return m.copyWithProgress(id, "upload", fileName, st.Size(), dst, src)
}

func (m *Manager) copyWithProgress(sessionID, direction, fileName string, total int64, dst io.Writer, src io.Reader) error {
	transferID := uuid.NewString()
	emit := func(done int64, status, errMsg string) {
		if m.onProgress != nil {
			m.onProgress(TransferProgress{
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
