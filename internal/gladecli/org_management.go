package gladecli

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/server"
)

type orgListenerKey struct {
	project string
	alias   string
}

func (k orgListenerKey) recordName() (string, error) {
	project, err := filepath.Abs(k.project)
	if err != nil {
		return "", err
	}
	project, err = filepath.EvalSymlinks(project)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		project = strings.ToLower(project)
	}
	return fmt.Sprintf("org-%x.json", sha256.Sum256([]byte(project+"\x00"+k.alias))), nil
}

type orgManagementAddress struct {
	Address     string `json:"address"`
	Certificate string `json:"certificate"`
}

// Start a separate, pinned TLS endpoint for OAuth and status. The main HTTP
// listener stays usable with browsers and with the Salesforce CLI. The org
// commands send the owner credential only after proving the live peer owns
// the key generated for this particular listener.
func startOrgManagement(handler http.Handler, key orgListenerKey, owner listenerOwner, origin string) (func(), error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	started := false
	defer func() {
		if !started {
			_ = listener.Close()
		}
	}()
	certificate, certPEM, err := orgManagementCertificate()
	if err != nil {
		return nil, err
	}
	address := listener.Addr().String()
	credential, err := json.Marshal(listenerCredential{
		Origin:     origin,
		Capability: owner.options.OwnerCapability,
		Management: &orgManagementAddress{Address: address, Certificate: certPEM},
	})
	if err != nil {
		return nil, err
	}
	if err := writeReadyFileAtomically(owner.file, credential, 0o600, os.Rename); err != nil {
		return nil, err
	}
	name, err := key.recordName()
	if err != nil {
		return nil, err
	}
	// The alias record only points at this immutable, unique handoff. When
	// the process shuts down it removes its handoff, leaving a later process's
	// alias record and credentials intact.
	if err := writeReadyFileAtomically(filepath.Join(filepath.Dir(owner.file), name), []byte(filepath.Base(owner.file)), 0o600, os.Rename); err != nil {
		return nil, err
	}
	managementRoutes := http.NewServeMux()
	managementRoutes.Handle("POST /services/oauth2/token", handler)
	managementRoutes.Handle("GET /services/oauth2/userinfo", handler)
	httpServer := &http.Server{
		Handler:           server.GuardHTTPAuthorityWithOptions(managementRoutes, address, owner.managementOptions()),
		ReadHeaderTimeout: localHTTPReadHeaderTimeout,
		ReadTimeout:       localHTTPReadTimeout,
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = httpServer.ServeTLS(listener, "", "")
	}()
	started = true
	return func() {
		_ = httpServer.Close()
		_ = listener.Close()
		<-done
	}, nil
}

func orgManagementCertificate() (tls.Certificate, string, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	now := time.Now()
	template := &x509.Certificate{
		NotBefore:   now.Add(-time.Minute),
		NotAfter:    now.AddDate(1, 0, 0),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: private}
	return cert, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), nil
}

func readOrgManagement(key orgListenerKey) (orgEndpoint, bool, error) {
	dirs, err := listenerReadDirectories()
	if errors.Is(err, os.ErrNotExist) {
		return orgEndpoint{}, false, nil
	}
	if err != nil {
		return orgEndpoint{}, false, err
	}
	name, err := key.recordName()
	if err != nil {
		return orgEndpoint{}, false, err
	}
	var dir string
	var data []byte
	for _, candidate := range dirs {
		data, err = os.ReadFile(filepath.Join(candidate, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return orgEndpoint{}, false, err
		}
		dir = candidate
		break
	}
	if dir == "" {
		return orgEndpoint{}, false, nil
	}
	filename := string(data)
	if filepath.Base(filename) != filename || !strings.HasPrefix(filename, "listener-") || !strings.HasSuffix(filename, ".json") {
		return orgEndpoint{}, false, errors.New("invalid local org listener record")
	}
	credentialBytes, err := os.ReadFile(filepath.Join(dir, filename))
	if errors.Is(err, os.ErrNotExist) {
		return orgEndpoint{}, false, errors.New("local org listener has stopped")
	}
	if err != nil {
		return orgEndpoint{}, false, err
	}
	var credential listenerCredential
	if err := json.Unmarshal(credentialBytes, &credential); err != nil {
		return orgEndpoint{}, false, err
	}
	if credential.Management == nil || credential.Capability == "" {
		return orgEndpoint{}, false, errors.New("local org listener credentials are incomplete")
	}
	address, err := netip.ParseAddrPort(credential.Management.Address)
	if err != nil || !address.Addr().IsLoopback() || address.Addr().Zone() != "" || address.Port() == 0 {
		return orgEndpoint{}, false, errors.New("invalid local org management address")
	}
	if _, err := parseOrgCapabilityOrigin(credential.Origin); err != nil {
		return orgEndpoint{}, false, errors.New("invalid owner-enrolled org origin")
	}
	certificates := x509.NewCertPool()
	if !certificates.AppendCertsFromPEM([]byte(credential.Management.Certificate)) {
		return orgEndpoint{}, false, errors.New("invalid local org management certificate")
	}
	return orgEndpoint{
		origin:           credential.Origin,
		capability:       credential.Capability,
		managementOrigin: "https://" + address.String(),
		transport: &http.Transport{
			DisableKeepAlives: true,
			ForceAttemptHTTP2: true,
			TLSClientConfig:   &tls.Config{RootCAs: certificates, MinVersion: tls.VersionTLS12},
		},
	}, true, nil
}
