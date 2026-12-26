package playground

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const publicSessionCookie = "glade_playground_session"
const publicSessionLimit = 64
const publicSessionsPerClient = 8
const publicSessionIdle = 30 * time.Minute

// publicQueuedPerClient bounds the shared wait slots one client IP can hold
// while its operations wait for their session turns. It matches the session
// cap, so one client holds at most half of the 16 shared slots.
const publicQueuedPerClient = publicSessionsPerClient

type publicSession struct {
	server    *Server
	root      string
	lastUsed  time.Time
	active    int
	clientIP  string
	actions   int
	refreshes int
	turn      chan struct{}
}

type publicSessions struct {
	mu              sync.Mutex
	opts            ServerOptions
	items           map[string]*publicSession
	closed          bool
	pending         chan struct{}
	queued          map[string]int
	creationLimiter *fixedWindowRateLimiter
}

func (p *publicSessions) serve(w http.ResponseWriter, r *http.Request, parent *Server, releasePending func()) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		writeError(w, http.StatusServiceUnavailable, "public playground is closed")
		return
	}
	now := time.Now()
	for id, session := range p.items {
		if session.active == 0 && now.Sub(session.lastUsed) > publicSessionIdle {
			delete(p.items, id)
			_ = os.RemoveAll(session.root)
		}
	}
	var id string
	if cookie, err := r.Cookie(publicSessionCookie); err == nil {
		id = cookie.Value
	}
	session := p.items[id]
	requests := parent.requests
	if session == nil {
		// Creating the workspace is execution work too.
		if !tryPublicSlot(requests) {
			p.mu.Unlock()
			writeError(w, http.StatusServiceUnavailable, "public playground is busy")
			return
		}
		defer func() { <-parent.requests }()
		requests = nil

		client := publicIngressClientIP(r, p.opts.TrustedProxy, p.opts.DigitalOceanIngress)
		if !p.creationLimiter.allow(client, now) {
			p.mu.Unlock()
			writeError(w, http.StatusTooManyRequests, "session creation rate limit exceeded")
			return
		}
		clientSessions := 0
		for _, existing := range p.items {
			if existing.clientIP == client {
				clientSessions++
			}
		}
		if clientSessions >= publicSessionsPerClient {
			p.mu.Unlock()
			writeError(w, http.StatusTooManyRequests, "public playground client session capacity reached")
			return
		}
		if len(p.items) >= publicSessionLimit {
			p.mu.Unlock()
			writeError(w, http.StatusServiceUnavailable, "public playground session capacity reached")
			return
		}
		var token [32]byte
		if _, err := rand.Read(token[:]); err != nil {
			p.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "cannot create session")
			return
		}
		root, err := os.MkdirTemp("", "glade-playground-session-")
		if err != nil {
			p.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "cannot create session workspace")
			return
		}
		ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: root})
		if err != nil {
			_ = os.RemoveAll(root)
			p.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "cannot create session workspace")
			return
		}
		if err := installPublicConfig(ws); err != nil {
			_ = os.RemoveAll(root)
			p.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "cannot initialize session configuration")
			return
		}
		opts := p.opts
		opts.DBPath = ""
		child := newServer(ws, opts)
		child.rateLimiter = parent.rateLimiter
		id = hex.EncodeToString(token[:])
		session = &publicSession{server: child, root: root, clientIP: client, turn: make(chan struct{}, 1)}
		p.items[id] = session
		cookie := &http.Cookie{Name: publicSessionCookie, Value: id, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
		if p.opts.InsecureLocalCookie && p.opts.TrustedProxy == "" && !p.opts.DigitalOceanIngress && r.TLS == nil && isLocalCookieHost(r.Host) {
			cookie.Secure = false
		}
		http.SetCookie(w, cookie)
	}
	exclusive := usesSessionLocks(r)
	// Two automatic database refreshes can overlap a run, an editor action,
	// Restore and Reset. Bound each group independently of arrival order.
	counter, limit := &session.actions, 4
	if r.Method == http.MethodGet {
		counter, limit = &session.refreshes, 2
	}
	// An exclusive request holds a shared wait slot until its turn is granted.
	queuedClient := publicIngressClientIP(r, p.opts.TrustedProxy, p.opts.DigitalOceanIngress)
	if exclusive {
		if *counter >= limit {
			p.mu.Unlock()
			writeError(w, http.StatusServiceUnavailable, "public playground session already has an operation in progress")
			return
		}
		if p.queued[queuedClient] >= publicQueuedPerClient {
			p.mu.Unlock()
			writeError(w, http.StatusTooManyRequests, "public playground client has too many queued operations")
			return
		}
		*counter++
		if p.queued == nil {
			p.queued = make(map[string]int)
		}
		p.queued[queuedClient]++
	}
	queued := exclusive
	dequeue := func() {
		if !queued {
			return
		}
		queued = false
		if p.queued[queuedClient]--; p.queued[queuedClient] == 0 {
			delete(p.queued, queuedClient)
		}
	}
	session.active++
	session.lastUsed = now
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		dequeue()
		session.active--
		if exclusive {
			*counter--
		}
		session.lastUsed = time.Now()
		if p.closed && session.active == 0 {
			delete(p.items, id)
			_ = os.RemoveAll(session.root)
		}
		p.mu.Unlock()
	}()
	if exclusive {
		select {
		case session.turn <- struct{}{}:
			defer func() { <-session.turn }()
		case <-r.Context().Done():
			return
		}
		p.mu.Lock()
		dequeue()
		p.mu.Unlock()
	}
	releasePending()
	session.server.serveHTTP(w, r, requests)
}

// Close prevents new sessions and removes idle session data. Active sessions
// are removed when their requests finish.
func (s *Server) Close() {
	if s == nil {
		return
	}
	if s.runner != nil && s.runner.store != nil {
		s.runner.store.close()
	}
	if s.sessions == nil {
		return
	}
	p := s.sessions
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for id, session := range p.items {
		if session.active == 0 {
			delete(p.items, id)
			_ = os.RemoveAll(session.root)
		}
	}
}

// installPublicConfig prevents the project loader from inheriting host config.
func installPublicConfig(workspace *Workspace) error {
	root, err := workspace.openRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := rejectSymlinkComponents(root, "glade.yml"); err != nil {
		return err
	}
	return root.WriteFile("glade.yml", []byte("# Managed by the public playground.\n"), 0600)
}

// isLocalCookieHost restricts the explicit local-HTTP exception to loopback
// URL hosts. It does not establish that the listener itself is private.
func isLocalCookieHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
