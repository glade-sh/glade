package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/lwc/compile"
	"github.com/glade-sh/glade/internal/lwcbrowser"
	lwcembed "github.com/glade-sh/glade/internal/lwcruntime/embed"
	"github.com/glade-sh/glade/internal/project"
)

type lightningState struct {
	cacheRoot string
	cacheDir  string
	compiled  compile.Manifest
	manifest  lwcbrowser.Manifest
	pageCfg   lwcbrowser.PageConfig
}

var ensureLightningRoot = gladehome.EnsureRootContext

// Close stops cursor expiry and releases the server's compiled Lightning cache.
func (s *Server) Close() (err error) {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if onClose := s.OnClose; onClose != nil {
		s.OnClose = nil
		defer func() { err = errors.Join(err, onClose()) }()
	}
	if s.queryExpiryTimer != nil {
		s.queryExpiryTimer.Stop()
		s.queryExpiryTimer = nil
	}
	s.clearBulkIngestJobs()
	if s.lightning.cacheRoot != "" {
		err = os.RemoveAll(s.lightning.cacheRoot)
	}
	s.lightning = lightningState{}
	return errors.Join(err, s.releaseToolingSources())
}

func (s *Server) ResetLightningCache() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resetLightningCacheLocked()
}

func (s *Server) resetLightningCacheLocked() {
	if s.lightning.cacheRoot != "" {
		_ = os.RemoveAll(s.lightning.cacheRoot)
	}
	s.lightning = lightningState{}
}

func (s *Server) ensureLightningLocked(ctx context.Context) error {
	ctx = lightningCompilationContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	if s == nil {
		return nil
	}
	if s.lightning.cacheDir != "" && len(s.lightning.manifest.Modules) > 0 {
		return nil
	}
	if _, err := ensureLightningRoot(ctx); err != nil {
		return err
	}
	cacheRoot := lightningCacheRoot(s.Source.Project)
	if cacheRoot == "" {
		return fmt.Errorf("cannot create private Lightning cache; check TMPDIR ownership, permissions, and free space")
	}
	keepCache := false
	defer func() {
		if !keepCache {
			_ = os.RemoveAll(cacheRoot)
		}
	}()
	cfg, compiled, err := lwcbrowser.PreparePageConfigContext(ctx, s.Source.Project, cacheRoot)
	if err != nil {
		return err
	}
	if oldRoot := s.lightning.cacheRoot; oldRoot != "" {
		if err := os.RemoveAll(oldRoot); err != nil {
			return err
		}
	}
	s.lightning = lightningState{
		cacheRoot: cacheRoot,
		cacheDir:  filepath.Join(cacheRoot, "lwc"),
		compiled:  compiled,
		manifest:  cfg.Manifest,
		pageCfg:   cfg,
	}
	keepCache = true
	return nil
}

func lightningCacheRoot(_ project.Project) string {
	if !trustedLightningTempParent(os.TempDir()) {
		return ""
	}
	root, err := os.MkdirTemp(os.TempDir(), "glade-lwc-cache-")
	if err != nil {
		return ""
	}
	return root
}

func (s *Server) lightningBootstrapConfigLocked(ctx context.Context) (*lwcbrowser.PageConfig, bool, error) {
	if err := s.ensureLightningLocked(ctx); err != nil {
		return nil, false, err
	}
	if len(s.lightning.manifest.Modules) == 0 {
		return nil, false, nil
	}
	cfg := s.lightning.pageCfg
	return &cfg, true, nil
}

func (s *Server) handleLightning(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		writeSalesforceError(w, errUnknownEndpoint, "missing lightning path")
		return
	}
	switch parts[0] {
	case "n":
		// The native custom-tab path uses the same metadata and host as preview.
		s.handleLWCShell(w, r, append([]string{"preview", "tab"}, parts[1:]...))
	case "cmp":
		// The native URL-addressable component route
		// /lightning/cmp/<namespace>__<Component> serves the component at
		// both bundle API 60.0 and 61.0 (url_addressable_navigation rows);
		// it shares the preview cmp validation and host.
		s.handleLightningCMP(w, r, parts[1:])
	case "glade.out.js":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		setDevNoStore(w)
		_, _ = w.Write(lwcembed.OutJS)
	case "vendor":
		s.handleLightningVendor(w, r, parts[1:])
	case "modules":
		s.handleLightningModules(w, r, parts[1:])
	case "shims":
		s.handleLightningShims(w, r, parts[1:])
	case "wire":
		s.handleLightningWire(w, r, parts[1:])
	case "apex":
		s.handleLightningApex(w, r, parts[1:])
	case "runtime":
		s.serveLightningShellRuntime(w, r, parts[1:])
	case "local":
		s.handleLightningLocal(w, r, parts[1:])
	default:
		writeSalesforceError(w, errUnknownEndpoint, "unknown lightning endpoint")
	}
}

func (s *Server) handleLightningCMP(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) != 1 {
		writeSalesforceError(w, errUnknownEndpoint, "unknown lightning endpoint")
		return
	}
	namespace, component, ok := splitURLAddressableComponentName(parts[0])
	if !ok {
		writeSalesforceError(w, errUnknownEndpoint, "unknown lightning endpoint")
		return
	}
	// Canonicalize the browser location before the component shell loads.
	// The native route carries only namespaced query keys as page state.
	if r.Method == http.MethodGet {
		query := r.URL.Query()
		if state := urlAddressableStateQuery(query); state != query.Encode() {
			location := *r.URL
			location.RawQuery = state
			location.ForceQuery = false
			setDevNoStore(w)
			http.Redirect(w, r, location.RequestURI(), http.StatusFound)
			return
		}
	}
	s.handleLWCShell(w, r, []string{"preview", "cmp", namespace, component})
}

// splitURLAddressableComponentName splits a /lightning/cmp path segment.
// The canonical LWC shape is namespace__Component; the legacy colon shape
// arrives percent-encoded and is the documented standard__component input
// (the org.tsv generate_urls rows: the c__ shape stays canonical, the colon
// shape percent-encodes).
func splitURLAddressableComponentName(segment string) (namespace, component string, ok bool) {
	segment = strings.TrimSpace(segment)
	if ns, name, cut := strings.Cut(segment, "__"); cut && ns != "" && name != "" {
		return ns, name, true
	}
	if ns, name, cut := strings.Cut(segment, ":"); cut && ns != "" && name != "" {
		return ns, name, true
	}
	return "", "", false
}

// urlAddressableStateQuery keeps only the namespaced (`__`) query keys the
// native cmp route carries as state.
func urlAddressableStateQuery(q url.Values) string {
	kept := url.Values{}
	for key, values := range q {
		if !strings.Contains(key, "__") {
			continue
		}
		for _, value := range values {
			kept.Add(key, value)
		}
	}
	return kept.Encode()
}

func (s *Server) handleLightningVendor(w http.ResponseWriter, r *http.Request, parts []string) {
	if r.Method != http.MethodGet || len(parts) != 1 {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	root, release, err := gladehome.LeaseRoot()
	if err != nil {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
		return
	}
	held := true
	defer func() {
		if held {
			release()
		}
	}()
	var rel string
	switch parts[0] {
	case "lwc.js":
		release()
		held = false
		content, err := readLightningStaticShim("lwc-engine.mjs")
		if err != nil {
			writeSalesforceError(w, errUnknownEndpoint, "lwc bootstrap missing")
			return
		}
		writeJavaScript(w, content)
		return
	case "engine-dom.js":
		rel = filepath.Join("@lwc", "engine-dom", "dist", "index.js")
	case "synthetic-shadow.js":
		rel = filepath.Join("@lwc", "synthetic-shadow", "dist", "index.js")
	default:
		release()
		held = false
		writeSalesforceError(w, errUnknownEndpoint, "unknown lightning vendor")
		return
	}
	path := filepath.Join(root, "third_party", "lwc", "node_modules", rel)
	content, err := os.ReadFile(path)
	// The in-memory bytes no longer depend on the installed toolchain.
	release()
	held = false
	if err != nil {
		writeSalesforceError(w, errUnknownEndpoint, "lwc vendor missing")
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	setDevNoStore(w)
	_, _ = w.Write(content)
}

type serverLifetimeContextKey struct{}

// WithServerLifetime marks the context supplied to http.Server.BaseContext.
// Shared Lightning module compilation uses it to stop on server shutdown.
func WithServerLifetime(ctx context.Context) context.Context {
	return context.WithValue(ctx, serverLifetimeContextKey{}, ctx)
}

func lightningCompilationContext(ctx context.Context) context.Context {
	// net/http cancels a request on TCP read EOF while the client may still
	// be reading the response. Compilation belongs to the server lifetime.
	if lifetime, ok := ctx.Value(serverLifetimeContextKey{}).(context.Context); ok {
		return lifetime
	}
	return context.WithoutCancel(ctx)
}

func (s *Server) handleLightningModules(w http.ResponseWriter, r *http.Request, parts []string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	if err := s.ensureLightningLocked(r.Context()); err != nil {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
		return
	}
	rel := strings.Join(parts, "/")
	if rel == "" || strings.Contains(rel, "..") || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		writeSalesforceError(w, errUnknownEndpoint, "invalid module path")
		return
	}
	path := filepath.Join(s.lightning.cacheDir, filepath.FromSlash(rel))
	if !pathWithinDir(s.lightning.cacheDir, path) {
		writeSalesforceError(w, errUnknownEndpoint, "invalid module path")
		return
	}
	content, err := os.ReadFile(path)
	if err != nil && !strings.HasSuffix(rel, ".js") {
		path = path + ".js"
		if !pathWithinDir(s.lightning.cacheDir, path) {
			writeSalesforceError(w, errUnknownEndpoint, "invalid module path")
			return
		}
		content, err = os.ReadFile(path)
	}
	if err != nil {
		writeSalesforceError(w, errUnknownEndpoint, "unknown lightning module")
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	setDevNoStore(w)
	_, _ = w.Write(content)
}

func pathWithinDir(root string, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
