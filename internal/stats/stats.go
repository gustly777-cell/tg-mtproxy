package stats

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Connection tracks a single active proxy connection.
type Connection struct {
	IP   string
	DC   int
	At   time.Time
	conn net.Conn
}

// Tracker maintains active connections and the ban list.
type Tracker struct {
	mu     sync.Mutex
	conns  map[string][]*Connection // IP > active connections
	banned map[string]bool
	active atomic.Int64
}

func New() *Tracker {
	return &Tracker{
		conns:  make(map[string][]*Connection),
		banned: make(map[string]bool),
	}
}

func extractIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

func (t *Tracker) Register(c net.Conn, dc int) *Connection {
	entry := &Connection{
		IP:   extractIP(c.RemoteAddr().String()),
		DC:   dc,
		At:   time.Now(),
		conn: c,
	}
	t.mu.Lock()
	t.conns[entry.IP] = append(t.conns[entry.IP], entry)
	t.mu.Unlock()
	t.active.Add(1)
	return entry
}

func (t *Tracker) Unregister(entry *Connection) {
	t.mu.Lock()
	list := t.conns[entry.IP]
	for i, e := range list {
		if e == entry {
			t.conns[entry.IP] = append(list[:i], list[i+1:]...)
			break
		}
	}
	if len(t.conns[entry.IP]) == 0 {
		delete(t.conns, entry.IP)
	}
	t.mu.Unlock()
	t.active.Add(-1)
}

func (t *Tracker) IsBanned(c net.Conn) bool {
	ip := extractIP(c.RemoteAddr().String())
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.banned[ip]
}

func (t *Tracker) Count() int64 { return t.active.Load() }

type ConnInfo struct {
	IP    string `json:"ip"`
	Count int    `json:"count"`
	DC    int    `json:"dc"`
	Since string `json:"since"`
}

func (t *Tracker) Connections() []ConnInfo {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []ConnInfo
	for ip, list := range t.conns {
		if len(list) == 0 {
			continue
		}
		out = append(out, ConnInfo{
			IP:    ip,
			Count: len(list),
			DC:    list[0].DC,
			Since: list[0].At.Format("15:04:05"),
		})
	}
	return out
}

func (t *Tracker) Disconnect(ip string) int {
	t.mu.Lock()
	cp := make([]*Connection, len(t.conns[ip]))
	copy(cp, t.conns[ip])
	t.mu.Unlock()
	for _, c := range cp {
		c.conn.Close()
	}
	return len(cp)
}

func (t *Tracker) Ban(ip string) int {
	t.mu.Lock()
	t.banned[ip] = true
	t.mu.Unlock()
	return t.Disconnect(ip)
}

func (t *Tracker) Unban(ip string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.banned[ip] {
		return false
	}
	delete(t.banned, ip)
	return true
}

func (t *Tracker) BannedList() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, 0, len(t.banned))
	for ip := range t.banned {
		out = append(out, ip)
	}
	return out
}

// ServeAPI starts the local management HTTP API on 127.0.0.1:port.
func (t *Tracker) ServeAPI(port int) {
	mux := http.NewServeMux()

	mux.HandleFunc("/count", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int64{"active": t.Count()})
	})

	mux.HandleFunc("/connections", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		list := t.Connections()
		if list == nil {
			list = []ConnInfo{}
		}
		json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("/bans", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		list := t.BannedList()
		if list == nil {
			list = []string{}
		}
		json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("/disconnect/", func(w http.ResponseWriter, r *http.Request) {
		ip := strings.TrimPrefix(r.URL.Path, "/disconnect/")
		n := t.Disconnect(ip)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"disconnected": n})
	})

	mux.HandleFunc("/ban/", func(w http.ResponseWriter, r *http.Request) {
		ip := strings.TrimPrefix(r.URL.Path, "/ban/")
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			json.NewEncoder(w).Encode(map[string]bool{"unbanned": t.Unban(ip)})
		} else {
			json.NewEncoder(w).Encode(map[string]int{"disconnected": t.Ban(ip)})
		}
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	http.ListenAndServe(addr, mux) //nolint:errcheck
}

// MgmtPort returns the management API port for the given proxy port.
func MgmtPort(proxyPort int) int { return proxyPort + 1 }
