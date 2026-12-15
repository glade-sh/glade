package redact

import (
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegisterURLCredentialsFromKnownSources(t *testing.T) {
	// Use lowercase escapes to distinguish the original spelling from the
	// canonical escaping produced by net/url.
	const decoded = "fixture+part/value"
	const encoded = "fixture%2bpart%2fvalue"
	const clientSecret = "fixture:client/secret"
	const public = "public-client-name"
	host := "endpoint.invalid"
	salesforce := "force://" + public + ":fixture%3aclient%2fsecret:" + encoded + "@" + host
	connection := "postgres://" + public + ":" + encoded + "@" + host
	instance := "https://" + host + "/?refresh_token=" + encoded + "&label=" + public
	for _, tc := range []struct {
		name, env, field, value string
		clientSecret            bool
	}{
		{name: "auth environment", env: "SF_AUTH_URL", value: salesforce, clientSecret: true},
		{name: "connection environment", env: "DATABASE_URL", value: connection},
		{name: "auth file", field: "sfdxAuthUrl", value: salesforce, clientSecret: true},
		{name: "connection field", field: "connectionString", value: connection},
		{name: "instance query", field: "instanceUrl", value: instance},
		{name: "explicit connection", value: connection},
		{name: "explicit refresh token only", value: "force://" + encoded + "@" + host},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var extra, dirs []string
			switch {
			case tc.env != "":
				t.Setenv(tc.env, tc.value)
			case tc.field != "":
				dir := t.TempDir()
				data, err := json.Marshal(map[string]string{tc.field: tc.value})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "auth.json"), data, 0o600); err != nil {
					t.Fatal(err)
				}
				dirs = []string{dir}
			default:
				extra = []string{tc.value}
			}
			r := fromAuthDirs(dirs, extra...)
			for _, spelling := range []string{decoded, encoded, url.QueryEscape(decoded)} {
				if got := r.Text("detail " + spelling); got != "detail "+marker {
					t.Error("credential component visible in diagnostic")
				}
			}
			if tc.clientSecret && r.Text(clientSecret) != marker {
				t.Error("client secret visible in diagnostic")
			}
			if r.Text(host+" "+public) != host+" "+public {
				t.Error("public connection details changed")
			}
		})
	}
}

func TestURLComponentRegistrationPreservesOrdinaryText(t *testing.T) {
	const host = "public-endpoint.invalid"
	const ignored = "unrelated-credential"
	dir := t.TempDir()
	data, err := json.Marshal(map[string]string{
		"instanceUrl": "https://" + host,
		"notes":       "https://:" + ignored + "@" + host,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	r := fromAuthDirs([]string{dir}, "postgres://:p%77d@"+host,
		"force://::%70assword@"+host, "https://"+host+"/?password=%78%79%7a")
	unchanged := strings.Join([]string{"https://" + host, ignored, "pwd", "password", "%70assword", "%78%79%7a"}, " ")
	if r.Text(unchanged) != unchanged {
		t.Error("changed public fields, unrelated text or excluded credentials")
	}
}

func TestConnectionURLMasksShortPasswordInContext(t *testing.T) {
	// Short values also occur in ordinary prose. The configured URL gives
	// enough context to protect the password when that connection is logged.
	for _, address := range []string{
		"postgres://" + "db:x" + "@db.invalid/catalog",
		"https://db.invalid/catalog?pwd=x",
	} {
		t.Setenv("DATABASE_URL", address)
		r := fromAuthDirs(nil)
		got := r.Text("failed to open " + address)
		if got != "failed to open "+marker {
			t.Fatal("a configured connection exposed its short password")
		}
		if r.Text("ordinary x") != "ordinary x" {
			t.Fatal("short password affected unrelated text")
		}
	}
}

func TestConfiguredKeywordConnectionCredentials(t *testing.T) {
	for _, tc := range []struct{ dsn, secret string }{
		{`host=public-host application_name='password=public-label' password='fixture database\'password'`, `fixture database'password`},
		{`host=public-host password=fixture;database`, `fixture;database`},
		{`application_name=one;two password=fixture-database`, "fixture-database"},
		{`application_name=app;password=public-label;mode=dev password=fixture-database`, "fixture-database"},
		{`dbname=app;password=public-label;mode=dev password=fixture-database`, "fixture-database"},
		{`password=fixture-database dbname=app;password=public-label;mode=dev`, "fixture-database"},
		{`Server=public-host;Database=app dbname=ordinary;Password=fixture-database`, "fixture-database"},
		{`host=public-host;password=fixture-database`, "fixture-database"},
		{`;; Server=public-host; ;Pwd=fixture-database;;;`, "fixture-database"},
		{`Data Source=public-host;Pwd={fixture database}}value};`, `fixture database}value`},
		{`Server=public-host;Password="fixture;""database";`, `fixture;"database`},
		{`Server=public-host;Password="fixture password=public-label;database"`, `fixture password=public-label;database`},
		{`Server=public-host;Password='fixture;''database';`, `fixture;'database`},
		{`host=public-host application_name='app;password=public-label;mode=dev' password=fixture-database`, "fixture-database"},
		{`options=-c;password=public-label;mode=dev password=fixture-database`, "fixture-database"},
		{"postgresql:///db?password=fixture-database", "fixture-database"},
		{"postgresql://db:fixture-database@%2Fvar%2Frun%2Fpostgresql/db", "fixture-database"},
		{"postgresql://public-host/db?sslpassword=fixture-database", "fixture-database"},
		{"host=public-host sslpassword=fixture-database", "fixture-database"},
		{"host=public-host password=x", "password=x"},
		{"password=x", "password=x"},
		{"host=a password=x", "host=a password=x"},
		{"postgresql://db:x@public-host/db", "password=x"},
	} {
		for _, source := range []string{"DATABASE_URL", "auth file"} {
			t.Run(source, func(t *testing.T) {
				var dirs []string
				if source == "DATABASE_URL" {
					t.Setenv(source, tc.dsn)
				} else {
					dirs = []string{t.TempDir()}
					data, err := json.Marshal(map[string]string{"connectionString": tc.dsn})
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dirs[0], "auth.json"), data, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				r := fromAuthDirs(dirs)
				message := "failed with " + tc.secret + " at public-host public-label"
				want := "failed with " + marker + " at public-host public-label"
				if tc.secret == "password=x" {
					message += "; password=xy x"
					want = "failed with password=" + marker + " at public-host public-label; password=xy x"
				}
				if r.DiagnosticText(message) != want {
					t.Fatal("diagnostic failed to mask the configured password or changed public fields")
				}
				var out strings.Builder
				stream := r.DiagnosticStream(&out)
				for i := range len(message) {
					_, _ = stream.Write([]byte(message[i : i+1]))
				}
				if err := stream.Close(); err != nil || out.String() != want {
					t.Fatal("split helper output failed to mask the configured password or changed public fields")
				}
			})
		}
	}
}

func TestConnectionPasswordSourcesPreservePublicFields(t *testing.T) {
	const private = "fixture-private-value"
	const public = "visible-public-label"
	for _, tc := range []struct{ name, connection, label, want string }{
		{"service", "service=profile;password=" + public + ";mode=dev password=" + private, private + " " + public, marker + " " + public},
		{"mixed hosts", "postgresql://db:" + private + "@[::1]:5440,other.invalid:5450/data", private + " " + public, marker + " " + public},
		{"mixed socket", "postgresql://db:" + private + "@host.invalid:5440,%2Ftmp%2Fsock:5450/data", private + " " + public, marker + " " + public},
		{"literal plus", "postgresql:///data?password=private+value", "private+value private value", marker + " private value"},
		{"escaped short", `service=profile password=a\+b`, `password=a\+b; password=a+b; a+b`, "password=" + marker + "; password=" + marker + "; a+b"},
	} {
		for _, source := range []string{"environment", "auth file"} {
			t.Run(tc.name+"/"+source, func(t *testing.T) {
				var dirs []string
				if source == "environment" {
					t.Setenv("DATABASE_URL", tc.connection)
				} else {
					t.Setenv("DATABASE_URL", "")
					dirs = []string{t.TempDir()}
					data, err := json.Marshal(map[string]string{"connectionString": tc.connection})
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dirs[0], "fixture.json"), data, 0600); err != nil {
						t.Fatal(err)
					}
				}
				r := fromAuthDirs(dirs)
				if r.DiagnosticText(tc.label) != tc.want {
					t.Error("diagnostic changed the public field or exposed the configured password")
				}
				var out strings.Builder
				stream := r.DiagnosticStream(&out)
				for _, c := range tc.label {
					if _, err := io.WriteString(stream, string(c)); err != nil {
						t.Fatal(err)
					}
				}
				if err := stream.Close(); err != nil || out.String() != tc.want {
					t.Error("split diagnostic did not match the complete message")
				}
			})
		}
	}
}

func TestAuthFileShortPasswordInQuotedFields(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixture.json"), []byte(`{"password":"a+b"}`), 0600); err != nil {
		t.Fatal(err)
	}
	r := fromAuthDirs([]string{dir})
	line := `{"password":"a+b","note":"a+b"}`
	want := `{"password":"[REDACTED]","note":"a+b"}`
	if string(r.JSON([]byte(line))) != want || r.DiagnosticText(line) != want {
		t.Error("quoted password leaked or changed unrelated JSON")
	}
	var out strings.Builder
	stream := r.DiagnosticStream(&out)
	for _, c := range line {
		if _, err := io.WriteString(stream, string(c)); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.Close(); err != nil || out.String() != want {
		t.Error("split JSON changed a public value or exposed its password")
	}
}
