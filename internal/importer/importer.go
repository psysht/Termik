package importer

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"termik/internal/db"
)

type ImportedConnection struct {
	FolderPath     string
	Name           string
	Protocol       db.Protocol
	Host           string
	Port           int
	Username       string
	PrivateKeyPath string
	JumpAlias      string
	Comment        string
}

// ParseSSHConfig parses an OpenSSH ~/.ssh/config file into Termik connection entries.
func ParseSSHConfig(content string) []ImportedConnection {
	scanner := bufio.NewScanner(strings.NewReader(content))

	type block struct {
		aliases  []string
		hostName string
		port     int
		user     string
		keyFile  string
		jump     string
	}

	var blocks []block
	var cur *block

	flush := func() {
		if cur != nil {
			blocks = append(blocks, *cur)
			cur = nil
		}
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Strip inline comments
		if idx := strings.Index(line, " #"); idx > 0 {
			line = strings.TrimSpace(line[:idx])
		}

		key, val := splitDirective(line)
		if key == "" || val == "" {
			continue
		}
		switch strings.ToLower(key) {
		case "host":
			flush()
			aliases := strings.Fields(val)
			cur = &block{aliases: aliases, port: 22}
		case "hostname":
			if cur != nil {
				cur.hostName = val
			}
		case "port":
			if cur != nil {
				if p, err := strconv.Atoi(val); err == nil && p > 0 {
					cur.port = p
				}
			}
		case "user":
			if cur != nil {
				cur.user = val
			}
		case "identityfile":
			if cur != nil && cur.keyFile == "" {
				cur.keyFile = expandHome(strings.Trim(val, `"`))
			}
		case "proxyjump":
			if cur != nil {
				// Take first jump hop alias if comma-separated
				parts := strings.Split(val, ",")
				cur.jump = strings.TrimSpace(parts[0])
			}
		}
	}
	flush()

	var out []ImportedConnection
	for _, b := range blocks {
		for _, alias := range b.aliases {
			if strings.ContainsAny(alias, "*?!") {
				continue
			}
			host := b.hostName
			if host == "" {
				host = alias
			}
			out = append(out, ImportedConnection{
				FolderPath:     "Импорт SSH Config",
				Name:           alias,
				Protocol:       db.ProtocolSSH,
				Host:           host,
				Port:           b.port,
				Username:       b.user,
				PrivateKeyPath: b.keyFile,
				JumpAlias:      b.jump,
				Comment:        "Импортировано из ~/.ssh/config",
			})
		}
	}
	return out
}

// ParseMobaXtermSessions parses a MobaXterm .mxtsessions export file.
func ParseMobaXtermSessions(content string) []ImportedConnection {
	scanner := bufio.NewScanner(strings.NewReader(content))
	// Handle very long session lines
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var out []ImportedConnection
	inBookmarks := false
	currentSubRep := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sec := line[1 : len(line)-1]
			inBookmarks = strings.HasPrefix(sec, "Bookmarks")
			currentSubRep = ""
			continue
		}
		if !inBookmarks {
			continue
		}

		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])

		if strings.EqualFold(key, "SubRep") {
			currentSubRep = strings.ReplaceAll(val, "\\", "/")
			continue
		}
		if strings.EqualFold(key, "ImgNum") {
			continue
		}

		// MobaXterm session format: Name=#<icon>#<type>%<host>%<port>%<user>%...
		if !strings.HasPrefix(val, "#") {
			continue
		}
		rest := val[1:]
		hash2 := strings.IndexByte(rest, '#')
		if hash2 < 0 {
			continue
		}
		payload := rest[hash2+1:]
		fields := strings.Split(payload, "%")
		if len(fields) < 3 {
			continue
		}

		sessType := strings.TrimSpace(fields[0])
		host := strings.TrimSpace(fields[1])
		portStr := strings.TrimSpace(fields[2])
		user := ""
		if len(fields) > 3 {
			user = strings.TrimSpace(fields[3])
		}

		var proto db.Protocol
		var defaultPort int
		switch sessType {
		case "0": // SSH
			proto = db.ProtocolSSH
			defaultPort = 22
		case "4": // RDP
			proto = db.ProtocolRDP
			defaultPort = 3389
		case "5": // VNC
			proto = db.ProtocolVNC
			defaultPort = 5900
		case "6": // FTP
			proto = db.ProtocolFTP
			defaultPort = 21
		case "7": // SFTP
			proto = db.ProtocolSFTP
			defaultPort = 22
		case "8": // Serial
			proto = db.ProtocolSerial
			defaultPort = 115200
		default:
			continue
		}

		if host == "" {
			continue
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 {
			port = defaultPort
		}

		folderPath := "Импорт MobaXterm"
		if currentSubRep != "" {
			folderPath = folderPath + "/" + strings.Trim(currentSubRep, "/")
		}

		out = append(out, ImportedConnection{
			FolderPath: folderPath,
			Name:       key,
			Protocol:   proto,
			Host:       host,
			Port:       port,
			Username:   user,
			Comment:    "Импортировано из MobaXterm (.mxtsessions)",
		})
	}
	return out
}

func splitDirective(line string) (string, string) {
	if idx := strings.IndexAny(line, " \t="); idx > 0 {
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(strings.TrimLeft(line[idx:], " \t="))
		return k, v
	}
	return "", ""
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}
