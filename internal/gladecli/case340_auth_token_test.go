package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCase340OrgAuthRequestsIssuedToken(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	for _, tc := range []struct {
		status    int
		body      string
		wantError bool
	}{
		{http.StatusOK, `{"access_token":"issued-example"}`, false},
		{http.StatusForbidden, `{"error":"forbidden"}`, true},
		{http.StatusOK, `{}`, true},
	} {
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.Path != "/services/oauth2/token" || r.Header.Get("X-Glade-Client") != "1" || r.Header.Get("X-Glade-Capability") != "" || r.Header.Get("X-GLADE-User-Id") != "005000000000123" {
				t.Errorf("unexpected local token request: %s %s", r.Method, r.URL.Path)
			}
			return &http.Response{StatusCode: tc.status, Status: http.StatusText(tc.status), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
		})
		token, err := requestOrgAccessToken(context.Background(), orgConfig{InstanceURL: "http://127.0.0.1:1789", UserID: "005000000000123"}, "")
		if (err != nil) != tc.wantError {
			t.Fatalf("status %d: error %v", tc.status, err)
		}
		if !tc.wantError && token != "issued-example" {
			t.Fatalf("token = %q", token)
		}
	}
}

func TestEnrolledOrgAuthRequestsIssuedToken(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	for _, tc := range []struct {
		status    int
		body      string
		wantError bool
	}{
		{http.StatusOK, `{"access_token":"issued-example"}`, false},
		{http.StatusForbidden, `{"error":"forbidden"}`, true},
		{http.StatusOK, `{}`, true},
	} {
		cfg, _ := startTestOrgManagement(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.TLS == nil || r.Method != "POST" || r.URL.Path != "/services/oauth2/token" || r.Header.Get("X-Glade-Client") != "1" || r.Header.Get("X-Glade-Capability") != "" || r.Header.Get("X-GLADE-User-Id") != "005000000000123" {
				t.Errorf("unexpected local token request: %s %s", r.Method, r.URL.Path)
			}
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		}))
		cfg.UserID = "005000000000123"
		token, err := requestOrgAccessToken(context.Background(), cfg, "")
		if (err != nil) != tc.wantError {
			t.Fatalf("status %d: error %v", tc.status, err)
		}
		if !tc.wantError && token != "issued-example" {
			t.Fatalf("token = %q", token)
		}
	}
}

func TestOrgCapabilityRequiresOwnerEnrollment(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "test-capability")
	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "")
	if _, err := orgEndpointForConfig(orgConfig{InstanceURL: "http://127.0.0.1:1789"}); err == nil {
		t.Fatal("expected to require owner enrollment")
	}

	t.Setenv("GLADE_SERVER_CAPABILITY_ADDR", "[::1]:1789")
	for _, origin := range []string{
		"http://[0:0:0:0:0:0:0:1]:1789/",
		"http://[::1]:1790", "http://127.0.0.1:1789", "http://[::1]:1789/preview",
		"http://[::1]:1789?view=local", "http://[::1]:1789#preview", "https://[::1]:1789",
	} {
		if _, err := orgEndpointForConfig(orgConfig{InstanceURL: origin}); err == nil {
			t.Errorf("expected to reject origin %q", origin)
		}
	}
}

func TestOrgCapabilityUsesDirectNonRedirectingClient(t *testing.T) {
	cfg, _ := startTestOrgManagement(t, http.NotFoundHandler())
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client := endpoint.client(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil {
		t.Fatal("capability client must connect directly")
	}
	if client.CheckRedirect == nil || client.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("capability client must decline redirects")
	}
}

func TestEnrolledOrgCapabilityAuthenticatesStatusAndLogin(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	t.Setenv("GLADE_SERVER_ALLOWED_HOSTS", "")
	routes := http.NewServeMux()
	routes.HandleFunc("GET /services/oauth2/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, gladeUserinfoFixture)
	})
	routes.HandleFunc("POST /services/oauth2/token", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"access_token":"fixture-issued-token"}`)
	})
	cfg, _ := startTestOrgManagement(t, routes)
	root, alias := cfg.Project, cfg.Alias
	if err := writeOrgConfig(root, cfg); err != nil {
		t.Fatal(err)
	}
	t.Run("print", func(t *testing.T) {
		var output bytes.Buffer
		if err := runOrgAuth(t.Context(), []string{alias, "--project", root, "--print"}, &output, &output); err != nil {
			t.Fatal(err)
		}
		if output.String() != shellCommand("glade", "org", "auth", alias, "--project", root, "--expect-instance-url", cfg.InstanceURL)+"\n" {
			t.Fatalf("printed login did not use the enrolled org: %s", output.String())
		}
	})
	t.Run("status", func(t *testing.T) {
		var output bytes.Buffer
		if err := runOrgStatus(t.Context(), []string{alias, "--project", root}, &output); err != nil {
			t.Fatal(err)
		}
		if output.String() != alias+"  running\n" {
			t.Fatalf("enrolled org status = %q, want running", output.String())
		}
	})
	t.Run("auth", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("sf fixture uses a POSIX executable script")
		}
		bin := t.TempDir()
		receipt := filepath.Join(bin, "input")
		t.Setenv("GLADE_TEST_HELPER_INPUT", receipt)
		if err := os.WriteFile(filepath.Join(bin, "sf"), []byte("#!/bin/sh\nprintf '%s\\n' \"$SF_ACCESS_TOKEN\" \"$4\" \"$5\" > \"$GLADE_TEST_HELPER_INPUT\"\nprintf '%s\\n' \"$SF_ACCESS_TOKEN\" \"$4\" \"$5\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		var output bytes.Buffer
		if err := runOrgAuth(t.Context(), []string{alias, "--project", root}, &output, &output); err != nil {
			t.Fatal(err)
		}
		want := defaultOrgID + "!fixture-issued-token\n--instance-url\n" + cfg.InstanceURL + "\n"
		data, err := os.ReadFile(receipt)
		if err != nil || string(data) != want {
			t.Fatal("sf did not receive the issued token for the trusted local URL")
		}
		if output.String() != "[REDACTED]\n--instance-url\n"+cfg.InstanceURL+"\n" {
			t.Fatal("login output lost its destination or exposed its issued credential")
		}
	})
}

func installCase340LoginHelper(t *testing.T, root, bin, script string) {
	t.Helper()
	cfg := orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789", Addr: "127.0.0.1:1789", UserID: "005000000000123"}
	if err := writeOrgConfig(root, cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "sf"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SF_CONFIG_DIR", t.TempDir())
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := `{}`
		if r.URL.Path == "/services/oauth2/userinfo" {
			body = gladeUserinfoFixture
		}
		if r.URL.Path == "/services/oauth2/token" {
			body = `{"access_token":"issued-example"}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
}

func TestCase340OrgAuthPassesIssuedToken(t *testing.T) {
	root := t.TempDir()
	receipt := filepath.Join(root, "helper-input")
	t.Setenv("GLADE_TEST_HELPER_INPUT", receipt)
	installCase340LoginHelper(t, root, t.TempDir(), "#!/bin/sh\nprintf '%s' \"$SF_ACCESS_TOKEN\" > \"$GLADE_TEST_HELPER_INPUT\"\nprintf '%s' \"$SF_ACCESS_TOKEN\"\n")
	out, err := os.CreateTemp(root, "sf-output-")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := runOrgAuth(context.Background(), []string{"demo", "--project", root}, out, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != defaultOrgID+"!issued-example" {
		t.Fatal("sf did not receive the issued token")
	}
	output, err := os.ReadFile(out.Name())
	if err != nil || string(output) != "[REDACTED]" {
		t.Fatal("redirected helper output did not mask the issued token")
	}
	var captured bytes.Buffer
	if err := runOrgAuth(t.Context(), []string{"demo", "--project", root}, &captured, io.Discard); err != nil {
		t.Fatal(err)
	}
	if captured.String() != "[REDACTED]" {
		t.Fatal("captured helper output did not mask the issued token")
	}
}

func TestCase340OrgAuthCapturesHelperOutputSafely(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake helper requires a shell")
	}
	root := t.TempDir()
	helper := "#!/bin/sh\n" +
		"if [ -n \"$GLADE_TEST_SF_TRUNCATION_STATUS\" ]; then\n" +
		"  printf 'early %s\\n' \"$SF_ACCESS_TOKEN\"\n" +
		"  if [ \"$GLADE_TEST_SF_TRUNCATION_STATUS\" = records ]; then printf '%1100000s\\n' filled; printf 'final %s\\n' \"$SF_ACCESS_TOKEN\"; exit 0; fi\n" +
		"  if [ \"$GLADE_TEST_SF_TRUNCATION_STATUS\" = oversize ]; then printf '%1100000s' tail; printf ' %s' \"$SF_ACCESS_TOKEN\"; exit 0; fi\n" +
		"  if [ \"$GLADE_TEST_SF_TRUNCATION_STATUS\" = signal ]; then\n" +
		"    printf 'partial unpublished-fixture'\n" +
		"    printf 'partial diagnostic' >&2\n" +
		"    kill -KILL \"$$\"\n" +
		"  fi\n" +
		"  printf 'partial %s' \"${SF_ACCESS_TOKEN%?}\"\n" +
		"  (sleep 2; printf '%s\\n' \"${SF_ACCESS_TOKEN#${SF_ACCESS_TOKEN%?}}\") &\n" +
		"  exit \"$GLADE_TEST_SF_TRUNCATION_STATUS\"\n" +
		"fi\n" +
		"printf 'diagnostic %s\\n' \"$SF_ACCESS_TOKEN\" >&2; printf 'success %s\\n' \"$SF_ACCESS_TOKEN\"; printf 'done\\n' >&2\n"
	installCase340LoginHelper(t, root, t.TempDir(), helper)
	t.Setenv("GLADE_TEST_SF_TRUNCATION_STATUS", "")
	args := []string{"demo", "--project", root}
	const combined = "diagnostic [REDACTED]\nsuccess [REDACTED]\ndone\n"
	t.Run("shared", func(t *testing.T) {
		var out bytes.Buffer
		if err := runOrgAuth(t.Context(), args, &out, &out); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != combined {
			t.Error("shared helper output lost masking or order")
		}
	})
	t.Run("CLI shared", func(t *testing.T) {
		var out bytes.Buffer
		if code := Run(t.Context(), append([]string{"org", "auth"}, args...), &out, &out); code != 0 {
			t.Fatalf("org auth exit code = %d", code)
		}
		if got := out.String(); got != combined {
			t.Error("shared CLI output lost masking or order")
		}
	})
	t.Run("separate", func(t *testing.T) {
		var out, stderr bytes.Buffer
		if err := runOrgAuth(t.Context(), args, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != "success [REDACTED]\n" || stderr.String() != "diagnostic [REDACTED]\ndone\n" {
			t.Error("separate output lost masking or stream boundaries")
		}
	})
	t.Run("complete large output", func(t *testing.T) {
		t.Setenv("GLADE_TEST_SF_TRUNCATION_STATUS", "records")
		var out bytes.Buffer
		if err := runOrgAuth(t.Context(), args, &out, &out); err != nil {
			t.Fatal(err)
		}
		if got, want := out.String(), fmt.Sprintf("early [REDACTED]\n%1100000s\nfinal [REDACTED]\n", "filled"); got != want {
			t.Error("successful login lost complete records or their masking")
		}
	})
	t.Run("complete large final record", func(t *testing.T) {
		t.Setenv("GLADE_TEST_SF_TRUNCATION_STATUS", "oversize")
		var out bytes.Buffer
		if err := runOrgAuth(t.Context(), args, &out, &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != fmt.Sprintf("early [REDACTED]\n%1100000s [REDACTED]", "tail") {
			t.Error("successful login lost its EOF-terminated record or its masking")
		}
	})
	t.Run("signaled", func(t *testing.T) {
		t.Setenv("GLADE_TEST_SF_TRUNCATION_STATUS", "signal")
		var out, stderr bytes.Buffer
		if err := runOrgAuth(t.Context(), args, &out, &stderr); err == nil {
			t.Fatal("org auth accepted a killed helper")
		}
		const omitted = "sf login output was truncated\n"
		if out.String() != "early [REDACTED]\n"+omitted || stderr.String() != omitted {
			t.Error("partial auth output was not fully omitted")
		}
	})
	for _, status := range []string{"0", "4"} {
		t.Run("truncation exit "+status, func(t *testing.T) {
			t.Setenv("GLADE_TEST_SF_TRUNCATION_STATUS", status)
			var out bytes.Buffer
			err := runOrgAuth(t.Context(), args, &out, &out)
			if (err != nil) != (status == "4") {
				t.Fatalf("unexpected result for helper exit %s: %v", status, err)
			}
			omitted := "sf login output was truncated\n"
			if out.String() != "early [REDACTED]\n"+omitted {
				t.Error("partial auth output was not fully omitted")
			}
		})
	}
}

func TestCase340OrgAuthPrintUsesIssuedToken(t *testing.T) {
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789"}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runOrgAuth(context.Background(), []string{"demo", "--project", root, "--print"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `(token=$(glade org token `) || !strings.Contains(out.String(), `--expect-instance-url http://127.0.0.1:1789) && SF_ACCESS_TOKEN='`+defaultOrgID+`!'"$token" sf `) {
		t.Fatalf("printed command does not obtain an issued token: %s", out.String())
	}
}

func TestOrgTokenRejectsChangedInstanceURL(t *testing.T) {
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1790"}); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("a changed origin must be rejected before making a request")
		return nil, nil
	})
	var out bytes.Buffer
	err := runOrgToken(context.Background(), []string{"demo", "--project", root, "--expect-instance-url", "http://127.0.0.1:1789"}, &out)
	if err == nil || !strings.Contains(err.Error(), "instance URL has changed") || out.Len() != 0 {
		t.Fatalf("changed origin produced output or did not fail: %v", err)
	}
}

func TestCase340OrgTokenReturnsIssuedToken(t *testing.T) {
	root := t.TempDir()
	if err := writeOrgConfig(root, orgConfig{Alias: "demo", Project: root, InstanceURL: "http://127.0.0.1:1789", UserID: "005000000000123"}); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"access_token":"issued-example"}`)), Request: r}, nil
	})
	var out bytes.Buffer
	if err := runOrg(context.Background(), []string{"token", "demo", "--project", root}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.String() != "issued-example\n" {
		t.Fatal("token command did not return the issued credential")
	}
}
