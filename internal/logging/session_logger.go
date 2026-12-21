package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*\x07|\x1b[()][A-Z0-9]`)

type sessionFile struct {
	file *os.File
	path string
}

type SessionLogger struct {
	logsDir string
	mu      sync.Mutex
	active  map[string]*sessionFile
}

func NewSessionLogger(logsDir string) *SessionLogger {
	return &SessionLogger{
		logsDir: logsDir,
		active:  make(map[string]*sessionFile),
	}
}

func (l *SessionLogger) Start(sessionID, sessionTitle string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if existing, ok := l.active[sessionID]; ok {
		return existing.path, nil
	}

	if err := os.MkdirAll(l.logsDir, 0o700); err != nil {
		return "", err
	}

	safeTitle := sanitizeFileName(sessionTitle)
	if safeTitle == "" {
		safeTitle = "session"
	}
	shortID := sessionID
	if len(shortID) > 6 {
		shortID = shortID[:6]
	}
	fileName := fmt.Sprintf("%s_%s_%s.log", time.Now().Format("2006-01-02_15-04-05"), safeTitle, shortID)
	fullPath := filepath.Join(l.logsDir, fileName)

	f, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	_, _ = fmt.Fprintf(f, "=== Termik session log started: %s (%s) ===\r\n", sessionTitle, time.Now().Format(time.RFC3339))

	l.active[sessionID] = &sessionFile{file: f, path: fullPath}
	return fullPath, nil
}

func (l *SessionLogger) Write(sessionID string, raw []byte) {
	l.mu.Lock()
	sf, ok := l.active[sessionID]
	if !ok {
		l.mu.Unlock()
		return
	}
	cleaned := ansiRegex.ReplaceAll(raw, nil)
	_, _ = sf.file.Write(cleaned)
	l.mu.Unlock()
}

func (l *SessionLogger) Stop(sessionID string) string {
	l.mu.Lock()
	sf, ok := l.active[sessionID]
	if ok {
		delete(l.active, sessionID)
	}
	l.mu.Unlock()
	if !ok {
		return ""
	}
	_, _ = fmt.Fprintf(sf.file, "\r\n=== Termik session log ended: %s ===\r\n", time.Now().Format(time.RFC3339))
	_ = sf.file.Close()
	return sf.path
}

func (l *SessionLogger) IsRecording(sessionID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.active[sessionID]
	return ok
}

func (l *SessionLogger) CloseAll() {
	l.mu.Lock()
	ids := make([]string, 0, len(l.active))
	for id := range l.active {
		ids = append(ids, id)
	}
	l.mu.Unlock()
	for _, id := range ids {
		l.Stop(id)
	}
}

func sanitizeFileName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case r >= 'а' && r <= 'я', r >= 'А' && r <= 'Я', r == 'ё', r == 'Ё':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	res := strings.Trim(b.String(), "_")
	if len(res) > 48 {
		res = res[:48]
	}
	return res
}
