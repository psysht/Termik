package nettools

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// --- TCP Check ---

type TCPCheckTarget struct {
	ID      string `json:"id"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	ViaJump bool   `json:"viaJump"`
}

type TCPCheckResult struct {
	ID        string `json:"id"`
	Status    string `json:"status"` // "online" | "offline" | "jump"
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

func ExtractHostPort(rawHost string, fallbackPort int) (string, int) {
	h := strings.TrimSpace(rawHost)
	if strings.Contains(h, "://") {
		if u, err := url.Parse(h); err == nil && u.Hostname() != "" {
			port := fallbackPort
			if pStr := u.Port(); pStr != "" {
				if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
					port = p
				}
			} else if strings.EqualFold(u.Scheme, "https") {
				port = 443
			} else if strings.EqualFold(u.Scheme, "http") {
				port = 80
			}
			return u.Hostname(), port
		}
	}
	return h, fallbackPort
}

func CheckTCPBatch(ctx context.Context, targets []TCPCheckTarget, timeout time.Duration) []TCPCheckResult {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	results := make([]TCPCheckResult, len(targets))
	sem := make(chan struct{}, 32)
	var wg sync.WaitGroup

	for i, t := range targets {
		if t.ViaJump {
			results[i] = TCPCheckResult{ID: t.ID, Status: "jump"}
			continue
		}
		if t.Host == "" || t.Port <= 0 {
			results[i] = TCPCheckResult{ID: t.ID, Status: "offline", Error: "не указан хост/порт"}
			continue
		}
		wg.Add(1)
		go func(idx int, tgt TCPCheckTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			addr := net.JoinHostPort(tgt.Host, strconv.Itoa(tgt.Port))
			start := time.Now()
			d := &net.Dialer{Timeout: timeout}
			conn, err := d.DialContext(ctx, "tcp", addr)
			ms := time.Since(start).Milliseconds()
			if err != nil {
				results[idx] = TCPCheckResult{
					ID:     tgt.ID,
					Status: "offline",
					Error:  err.Error(),
				}
				return
			}
			_ = conn.Close()
			if ms < 1 {
				ms = 1
			}
			results[idx] = TCPCheckResult{
				ID:        tgt.ID,
				Status:    "online",
				LatencyMs: ms,
			}
		}(i, t)
	}
	wg.Wait()
	return results
}

// --- Multi-Ping (ICMP or TCP) ---

type PingTarget struct {
	ID   string `json:"id"`
	Host string `json:"host"`
	Mode string `json:"mode"` // "icmp" | "tcp"
	Port int    `json:"port"`
}

type PingResult struct {
	ID        string `json:"id"`
	Alive     bool   `json:"alive"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

var pingTimeRegex = regexp.MustCompile(`(?i)(?:time|время)\s*[=<]\s*([0-9]+(?:\.[0-9]+)?)\s*(?:ms|мс)`)

func PingBatch(ctx context.Context, targets []PingTarget) []PingResult {
	results := make([]PingResult, len(targets))
	sem := make(chan struct{}, 24)
	var wg sync.WaitGroup

	for i, t := range targets {
		wg.Add(1)
		go func(idx int, tgt PingTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			host, port := ExtractHostPort(tgt.Host, tgt.Port)
			if tgt.Mode == "tcp" {
				if port <= 0 {
					port = 22
				}
				addr := net.JoinHostPort(host, strconv.Itoa(port))
				start := time.Now()
				d := &net.Dialer{Timeout: 2 * time.Second}
				conn, err := d.DialContext(ctx, "tcp", addr)
				ms := time.Since(start).Milliseconds()
				if err != nil {
					results[idx] = PingResult{ID: tgt.ID, Alive: false, Error: err.Error()}
					return
				}
				_ = conn.Close()
				if ms < 1 {
					ms = 1
				}
				results[idx] = PingResult{ID: tgt.ID, Alive: true, LatencyMs: ms}
				return
			}

			// ICMP via native system ping (works without Administrator rights on Windows)
			res := pingICMPOnce(ctx, host)
			res.ID = tgt.ID
			results[idx] = res
		}(i, t)
	}
	wg.Wait()
	return results
}

func pingICMPOnce(ctx context.Context, host string) PingResult {
	if strings.TrimSpace(host) == "" {
		return PingResult{Alive: false, Error: "пустой хост"}
	}
	var args []string
	if runtime.GOOS == "windows" {
		args = []string{"-n", "1", "-w", "1500", host}
	} else {
		args = []string{"-c", "1", "-W", "2", host}
	}

	pCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(pCtx, "ping", args...)
	hideCmdWindow(cmd)
	start := time.Now()
	outBytes, err := cmd.CombinedOutput()
	elapsed := time.Since(start).Milliseconds()

	if err != nil {
		return PingResult{Alive: false, Error: "нет ответа"}
	}
	out := string(outBytes)
	// On Windows localized ping can return exit code 0 even on "Destination host unreachable"
	lower := strings.ToLower(out)
	if strings.Contains(lower, "unreachable") || strings.Contains(lower, "недоступен") || strings.Contains(lower, "timed out") || strings.Contains(lower, "превышен интервал") {
		return PingResult{Alive: false, Error: "хост недоступен"}
	}

	ms := elapsed
	if m := pingTimeRegex.FindStringSubmatch(out); len(m) >= 2 {
		if f, perr := strconv.ParseFloat(m[1], 64); perr == nil {
			ms = int64(f)
			if ms < 1 {
				ms = 1
			}
		}
	}
	return PingResult{Alive: true, LatencyMs: ms}
}

// --- Subnet IP & Port Scanner ---

type ScanHost struct {
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	OpenPorts []int  `json:"openPorts"`
	LatencyMs int64  `json:"latencyMs"`
}

type ScanProgress struct {
	Scanned int  `json:"scanned"`
	Total   int  `json:"total"`
	Found   int  `json:"found"`
	Done    bool `json:"done"`
}

// ExpandIPTargets parses CIDR ("192.168.1.0/24"), ranges ("192.168.1.1-192.168.1.50" or "192.168.1.1-50"), or single IP.
func ExpandIPTargets(spec string, maxHosts int) ([]string, error) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return nil, errors.New("укажите подсеть или диапазон IP (например 192.168.1.0/24)")
	}
	if maxHosts <= 0 {
		maxHosts = 1024
	}

	// CIDR notation
	if strings.Contains(s, "/") {
		ip, ipNet, err := net.ParseCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("некорректная подсеть CIDR: %w", err)
		}
		v4 := ip.To4()
		if v4 == nil {
			return nil, errors.New("поддерживаются только IPv4 подсети")
		}
		ones, bits := ipNet.Mask.Size()
		if bits != 32 {
			return nil, errors.New("поддерживаются только IPv4 подсети")
		}
		total := 1 << (32 - ones)
		if total > maxHosts+2 {
			return nil, fmt.Errorf("слишком большая подсеть (%d адресов, лимит %d — укажите /22 или меньше)", total, maxHosts)
		}

		startU32 := binary.BigEndian.Uint32(ipNet.IP.To4())
		var ips []string
		for i := 0; i < total; i++ {
			// Skip network and broadcast for subnets larger than /31
			if total > 2 && (i == 0 || i == total-1) {
				continue
			}
			cur := startU32 + uint32(i)
			b := make([]byte, 4)
			binary.BigEndian.PutUint32(b, cur)
			ips = append(ips, net.IP(b).String())
		}
		return ips, nil
	}

	// Range notation: 192.168.1.1-192.168.1.50 or 192.168.1.1-50
	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2)
		startIP := net.ParseIP(strings.TrimSpace(parts[0])).To4()
		if startIP == nil {
			return nil, errors.New("некорректный начальный IPv4-адрес")
		}
		endStr := strings.TrimSpace(parts[1])
		var endIP net.IP
		if strings.Contains(endStr, ".") {
			endIP = net.ParseIP(endStr).To4()
		} else {
			lastOctet, err := strconv.Atoi(endStr)
			if err != nil || lastOctet < 0 || lastOctet > 255 {
				return nil, errors.New("некорректный конечный октет диапазона")
			}
			endIP = net.IPv4(startIP[0], startIP[1], startIP[2], byte(lastOctet)).To4()
		}
		if endIP == nil {
			return nil, errors.New("некорректный конечный IPv4-адрес")
		}
		a := binary.BigEndian.Uint32(startIP)
		b := binary.BigEndian.Uint32(endIP)
		if b < a {
			return nil, errors.New("конечный IP меньше начального")
		}
		if int(b-a+1) > maxHosts {
			return nil, fmt.Errorf("слишком большой диапазон (%d адресов, лимит %d)", b-a+1, maxHosts)
		}
		ips := make([]string, 0, b-a+1)
		for cur := a; cur <= b; cur++ {
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, cur)
			ips = append(ips, net.IP(buf).String())
		}
		return ips, nil
	}

	// Single IP
	if ip := net.ParseIP(s).To4(); ip != nil {
		return []string{ip.String()}, nil
	}
	return nil, errors.New("укажите корректный IPv4, диапазон (192.168.1.1-50) или CIDR (192.168.1.0/24)")
}

func ScanSubnet(
	ctx context.Context,
	spec string,
	ports []int,
	onHost func(ScanHost),
	onProgress func(ScanProgress),
) error {
	ips, err := ExpandIPTargets(spec, 1024)
	if err != nil {
		return err
	}
	if len(ports) == 0 {
		ports = []int{22, 80, 443, 3389, 5900, 21}
	}

	total := len(ips)
	var scanned atomic.Int64
	var found atomic.Int64

	if onProgress != nil {
		onProgress(ScanProgress{Scanned: 0, Total: total, Found: 0, Done: false})
	}

	sem := make(chan struct{}, 64)
	var wg sync.WaitGroup

	for _, ip := range ips {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(targetIP string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			var openPorts []int
			var bestLatency int64 = -1

			for _, p := range ports {
				if ctx.Err() != nil {
					return
				}
				start := time.Now()
				d := &net.Dialer{Timeout: 650 * time.Millisecond}
				c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(targetIP, strconv.Itoa(p)))
				if err == nil {
					_ = c.Close()
					ms := time.Since(start).Milliseconds()
					if ms < 1 {
						ms = 1
					}
					if bestLatency < 0 || ms < bestLatency {
						bestLatency = ms
					}
					openPorts = append(openPorts, p)
				}
			}

			if len(openPorts) > 0 {
				sort.Ints(openPorts)
				hostname := resolvePTR(ctx, targetIP)
				fCount := int(found.Add(1))
				if onHost != nil {
					onHost(ScanHost{
						IP:        targetIP,
						Hostname:  hostname,
						OpenPorts: openPorts,
						LatencyMs: bestLatency,
					})
				}
				if onProgress != nil {
					onProgress(ScanProgress{
						Scanned: int(scanned.Load()),
						Total:   total,
						Found:   fCount,
						Done:    false,
					})
				}
			}

			sCount := int(scanned.Add(1))
			if onProgress != nil && (sCount%5 == 0 || sCount == total) {
				onProgress(ScanProgress{
					Scanned: sCount,
					Total:   total,
					Found:   int(found.Load()),
					Done:    false,
				})
			}
		}(ip)
	}

	wg.Wait()
	if onProgress != nil {
		onProgress(ScanProgress{
			Scanned: int(scanned.Load()),
			Total:   total,
			Found:   int(found.Load()),
			Done:    true,
		})
	}
	return nil
}

func resolvePTR(ctx context.Context, ip string) string {
	rCtx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(rCtx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return strings.TrimSuffix(names[0], ".")
}

// --- Wake-on-LAN ---

func SendWOL(macAddr, broadcastIP string, port int) error {
	clean := strings.TrimSpace(macAddr)
	hw, err := net.ParseMAC(clean)
	if err != nil || len(hw) != 6 {
		return errors.New("некорректный MAC-адрес (ожидается формат AA:BB:CC:DD:EE:FF или AA-BB-CC-DD-EE-FF)")
	}
	if strings.TrimSpace(broadcastIP) == "" {
		broadcastIP = "255.255.255.255"
	}
	if port <= 0 {
		port = 9
	}

	packet := make([]byte, 102)
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], hw)
	}

	addr := net.JoinHostPort(strings.TrimSpace(broadcastIP), strconv.Itoa(port))
	conn, err := net.DialTimeout("udp4", addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("ошибка UDP-отправки WoL: %w", err)
	}
	defer conn.Close()

	if _, err := conn.Write(packet); err != nil {
		return fmt.Errorf("ошибка записи Magic Packet: %w", err)
	}
	return nil
}

// --- DNS Lookup ---

type DNSResult struct {
	Query     string   `json:"query"`
	Addresses []string `json:"addresses"`
	CNAME     string   `json:"cname"`
	MX        []string `json:"mx"`
	NS        []string `json:"ns"`
	TXT       []string `json:"txt"`
	PTR       []string `json:"ptr"`
}

func LookupDNS(ctx context.Context, query string) (*DNSResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("введите домен или IP-адрес")
	}
	q, _ = ExtractHostPort(q, 0)

	rCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res := &DNSResult{
		Query:     q,
		Addresses: []string{},
		MX:        []string{},
		NS:        []string{},
		TXT:       []string{},
		PTR:       []string{},
	}

	if ip := net.ParseIP(q); ip != nil {
		if ptrs, err := net.DefaultResolver.LookupAddr(rCtx, q); err == nil {
			for _, p := range ptrs {
				res.PTR = append(res.PTR, strings.TrimSuffix(p, "."))
			}
		}
		return res, nil
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(5)
	go func() {
		defer wg.Done()
		if addrs, err := net.DefaultResolver.LookupHost(rCtx, q); err == nil {
			mu.Lock()
			res.Addresses = addrs
			mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		if cname, err := net.DefaultResolver.LookupCNAME(rCtx, q); err == nil {
			canonical := strings.TrimSuffix(cname, ".")
			if strings.EqualFold(canonical, strings.TrimSuffix(q, ".")) {
				return
			}
			mu.Lock()
			res.CNAME = canonical
			mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		if mxs, err := net.DefaultResolver.LookupMX(rCtx, q); err == nil {
			out := make([]string, 0, len(mxs))
			for _, m := range mxs {
				out = append(out, fmt.Sprintf("%d %s", m.Pref, strings.TrimSuffix(m.Host, ".")))
			}
			mu.Lock()
			res.MX = out
			mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		if nss, err := net.DefaultResolver.LookupNS(rCtx, q); err == nil {
			out := make([]string, 0, len(nss))
			for _, n := range nss {
				out = append(out, strings.TrimSuffix(n.Host, "."))
			}
			mu.Lock()
			res.NS = out
			mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		if txts, err := net.DefaultResolver.LookupTXT(rCtx, q); err == nil {
			mu.Lock()
			res.TXT = txts
			mu.Unlock()
		}
	}()

	wg.Wait()
	return res, nil
}
