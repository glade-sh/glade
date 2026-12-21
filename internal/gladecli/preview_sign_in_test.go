package gladecli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
	for _, name := range []string{"GLADE_SERVER_CAPABILITY", "GLADE_SERVER_ALLOWED_HOSTS", "GLADE_SERVER_PROXY_ORIGINS", "GLADE_VISUALFORCE_HTML_USER_ID"} {
		t.Setenv(name, "")
	}
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	readyPath := filepath.Join(t.TempDir(), "ready.json")
	reader, writer := io.Pipe()
	done := make(chan int, 1)
	go func() {
		code := Run(ctx, append(args, "--addr", "127.0.0.1:0", "--ready-file", readyPath, "--no-progress"), writer, io.Discard)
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
			if resp.StatusCode != http.StatusOK || resp.Request.URL.Path != tc.target || !strings.Contains(body, tc.want) {
				t.Fatalf("sign-in link landed on %s with status %d, want %s with %q", resp.Request.URL, resp.StatusCode, tc.target, tc.want)
			}
			if resp, _ := openInBrowser(t, browser, ready.URL+tc.target); resp.StatusCode != http.StatusOK {
				t.Fatalf("signed-in browser got %d for %s", resp.StatusCode, tc.target)
			}
			if resp, _ := openInBrowser(t, browser, link); resp.StatusCode != http.StatusOK {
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
