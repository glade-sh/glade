package gladecli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

var signInLinkLine = regexp.MustCompile(`(?m)^Sign-in link +(http://\S+)$`)

// writePreviewProject writes one Visualforce page with an Apex controller and
// one exposed Lightning web component.
func writePreviewProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(base, "pages/SignInProbe.page"), `<apex:page controller="SignInProbeController">{!message}</apex:page>`)
	writeTestFile(t, filepath.Join(base, "classes/SignInProbeController.cls"), `public class SignInProbeController { public String getMessage() { return 'Preview for ' + UserInfo.getUserId(); } }`)
	writeTestFile(t, filepath.Join(base, "lwc/signInProbe/signInProbe.js"), `import { LightningElement } from 'lwc';
export default class SignInProbe extends LightningElement {}`)
	writeTestFile(t, filepath.Join(base, "lwc/signInProbe/signInProbe.js-meta.xml"), `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><isExposed>true</isExposed></LightningComponentBundle>`)
	return root
}

// startPreview runs a preview command until the test ends and returns its
// readiness details and startup output.
func startPreview(t *testing.T, args ...string) (devLWCReadyFile, string) {
	t.Helper()
	return startPreviewWithProgress(t, io.Discard, append(args, "--no-progress")...)
}

// startPreviewWithProgress is startPreview for a test that reads the progress
// lines. They are complete once the startup output has been returned.
func startPreviewWithProgress(t *testing.T, progress io.Writer, args ...string) (devLWCReadyFile, string) {
	t.Helper()
	for _, name := range []string{"GLADE_SERVER_CAPABILITY", "GLADE_SERVER_ALLOWED_HOSTS", "GLADE_SERVER_PROXY_ORIGINS", "GLADE_VISUALFORCE_HTML_USER_ID"} {
		t.Setenv(name, "")
	}
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	readyPath := filepath.Join(t.TempDir(), "ready.json")
	reader, writer := io.Pipe()
	done := make(chan int, 1)
	go func() {
		code := Run(ctx, append(args, "--addr", "127.0.0.1:0", "--ready-file", readyPath), writer, progress)
		_ = writer.Close()
		done <- code
	}()
	t.Cleanup(func() {
		cancel()
		go func() { _, _ = io.Copy(io.Discard, reader) }()
		if code := <-done; code != 0 {
			t.Errorf("%v exit code = %d, want 0 on shutdown", args, code)
		}
	})
	var output bytes.Buffer
	buffer := make([]byte, 4096)
	for !strings.Contains(output.String(), "Owner credentials  ") || !strings.HasSuffix(output.String(), "\n") {
		n, err := reader.Read(buffer)
		output.Write(buffer[:n])
		if err != nil {
			t.Fatalf("startup output ended early: %v\n%s", err, output.String())
		}
	}
	return waitForDevLWCReadyFile(t, readyPath), output.String()
}

// openInBrowser follows a link the way a browser does when a person opens it.
func openInBrowser(t *testing.T, client *http.Client, link string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, link, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "none")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}

func newBrowser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: devLWCReadyFileTimeout}
	t.Cleanup(client.CloseIdleConnections)
	return client
}

func TestPreviewSignInLinkOpensWithoutCredentials(t *testing.T) {
	for _, tc := range []struct{ command, target, want string }{
		{"vf", "/apex/SignInProbe", "Preview for 005"},
		{"lwc", "/lwc", "signInProbe"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			ready, output := startPreview(t, "dev", tc.command, "--project", writePreviewProject(t))
			match := signInLinkLine.FindStringSubmatch(output)
			if match == nil {
				t.Fatalf("startup output has no sign-in link:\n%s", output)
			}
			link := match[1]
			if !strings.HasPrefix(link, ready.URL+"/") || !strings.HasSuffix(link, tc.target) {
				t.Fatalf("sign-in link = %q, want one on %s that ends in %s", link, ready.URL, tc.target)
			}
			credential := readTestListenerCredential(t, ready.CredentialsFile)
			if strings.Contains(output, credential.Capability) {
				t.Fatal("startup output shows the owner credential")
			}

			browser := newBrowser(t)
			resp, body := openInBrowser(t, browser, link)
			status, want := http.StatusOK, tc.want
			// Without the LWC compiler the signed-in browser reaches the page and
			// gets the compile error there. Sign-in is what this test covers.
			if _, err := os.Stat(filepath.Join("..", "..", "third_party", "lwc", "node_modules")); err != nil &&
				tc.command == "lwc" && resp.StatusCode == http.StatusNotImplemented {
				status, want = http.StatusNotImplemented, `"errorCode":"UNSUPPORTED_FEATURE"`
			}
			if resp.StatusCode != status || resp.Request.URL.Path != tc.target || !strings.Contains(body, want) {
				t.Fatalf("sign-in link landed on %s with status %d, want %s with %q", resp.Request.URL, resp.StatusCode, tc.target, want)
			}
			if resp, _ := openInBrowser(t, browser, ready.URL+tc.target); resp.StatusCode != status {
				t.Fatalf("signed-in browser got %d for %s", resp.StatusCode, tc.target)
			}
			if resp, _ := openInBrowser(t, browser, link); resp.StatusCode != status {
				t.Fatalf("signed-in browser got %d when it opened the link again", resp.StatusCode)
			}

			other := newBrowser(t)
			if resp, _ := openInBrowser(t, other, link); resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("a used link gave another browser status %d, want 401", resp.StatusCode)
			}
			if resp, _ := openInBrowser(t, other, ready.URL+tc.target); resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("a browser without the link got status %d, want 401", resp.StatusCode)
			}
		})
	}
}

func TestDevVFRendersAsTheSeededUserByDefault(t *testing.T) {
	ready, _ := startPreview(t, "dev", "vf", "--project", writePreviewProject(t))
	credential := readTestListenerCredential(t, ready.CredentialsFile)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ready.URL+"/apex/SignInProbe", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.SetBasicAuth("glade", credential.Capability)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Preview for 005000000000aBL") {
		t.Fatalf("page without a configured user returned %d: %s", resp.StatusCode, body)
	}
}

func TestDevVFOpensTheSignInLink(t *testing.T) {
	root := writePreviewProject(t)
	for _, tc := range []struct{ name, extraPage, target string }{
		{"one page", "", "/apex/SignInProbe"},
		{"several pages", "Another.page", "/apex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.extraPage != "" {
				writeTestFile(t, filepath.Join(root, "force-app/main/default/pages", tc.extraPage), `<apex:page>Second</apex:page>`)
			}
			opened := ""
			stop := errors.New("stop after opening")
			err := runDevVFWithOpenURL(t.Context(), []string{"--project", root, "--addr", "127.0.0.1:0", "--no-progress", "--open"}, io.Discard, io.Discard, func(url string) error {
				opened = url
				return stop
			})
			if !errors.Is(err, stop) {
				t.Fatalf("error = %v, want the opener's error", err)
			}
			if !regexp.MustCompile(`^http://127\.0\.0\.1:\d+/glade/open/[\w-]{43}` + regexp.QuoteMeta(tc.target) + `$`).MatchString(opened) {
				t.Fatalf("opened %q, want a sign-in link for %s", opened, tc.target)
			}
		})
	}
}

func TestPreviewServerUserDefaults(t *testing.T) {
	for _, tc := range []struct {
		name, configured string
		publicDemo       bool
		want             string
	}{
		{"private preview", "", false, storage.DefaultUserID},
		{"configured user", "005000000000001AAA", false, "005000000000001AAA"},
		{"public demo", "", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GLADE_VISUALFORCE_HTML_USER_ID", tc.configured)
			org := storage.NewOrgState()
			handler := server.New(&org)
			t.Cleanup(func() { _ = handler.Close() })
			configurePreviewServer(handler, tc.publicDemo)
			if string(handler.VisualforceHTMLUserID) != tc.want || handler.PublicDemo != tc.publicDemo {
				t.Fatalf("user = %q, public demo = %v", handler.VisualforceHTMLUserID, handler.PublicDemo)
			}
		})
	}
}

func TestDevLWCSaysWhenNodeIsMissing(t *testing.T) {
	root := writePreviewProject(t)
	t.Setenv("GLADE_NODE", "")
	t.Setenv("PATH", t.TempDir())
	_, output := startPreview(t, "dev", "lwc", "--project", root)
	if !strings.Contains(output, "LWC previews cannot compile: Node.js not found: install Node.js 22 or 24, or set GLADE_NODE") {
		t.Fatalf("startup output does not explain the missing Node.js:\n%s", output)
	}
}

func TestOrgManagementRefusesTheBrowserSignInLink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const addr = "127.0.0.1:1789"
	owner, err := newListenerOwner(addr, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.close)
	link, err := owner.signInURL("http://" + addr + "/services/oauth2/userinfo")
	if err != nil {
		t.Fatal(err)
	}
	pageListener := server.GuardHTTPAuthorityWithOptions(http.NotFoundHandler(), addr, owner.options)
	req := httptest.NewRequest(http.MethodGet, link, nil)
	req.Header.Set("Sec-Fetch-Site", "none")
	rec := httptest.NewRecorder()
	pageListener.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("page listener returned %d", rec.Code)
	}
	management := server.GuardHTTPAuthorityWithOptions(http.NotFoundHandler(), addr, owner.managementOptions())
	req = httptest.NewRequest(http.MethodGet, "http://"+addr+"/services/oauth2/userinfo", nil)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.AddCookie(rec.Result().Cookies()[0])
	rec = httptest.NewRecorder()
	management.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("management listener accepted the browser session: %d", rec.Code)
	}
}
