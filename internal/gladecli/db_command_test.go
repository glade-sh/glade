package gladecli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestParseDBUIOptions(t *testing.T) {
	opts, err := parseDBUIOptions([]string{
		"--project", "/tmp/project",
		"--env", "qa",
		"--addr", "127.0.0.1:4999",
		"--ready-file", "/tmp/ready.json",
		"--no-open",
	})
	if err != nil {
		t.Fatal(err)
	}
	if opts.root != "/tmp/project" || opts.envName != "qa" || opts.addr != "127.0.0.1:4999" || opts.readyFile != "/tmp/ready.json" || opts.open {
		t.Fatalf("opts = %#v", opts)
	}
}

func TestParseDBUIOptionsPort(t *testing.T) {
	opts, err := parseDBUIOptions([]string{"--port", "0"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.addr != "127.0.0.1:0" {
		t.Fatalf("addr = %q", opts.addr)
	}
}

func TestRunDBUIRejectsPublicBindWithoutOptIn(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	var stdout, stderr bytes.Buffer

	code := Run(context.Background(), []string{"db", "ui", "--project", root, "--addr", "0.0.0.0:0", "--no-open"}, &stdout, &stderr)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "GLADE_SERVER_PUBLIC=1") {
		t.Fatalf("stderr missing public bind guidance: %q", stderr.String())
	}
}

func TestRunDBUIWithOpenURLUsesListenerAddress(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var opened string

	err := runDBUIWithOpenURL(ctx, []string{"--project", root, "--addr", "127.0.0.1:0", "--open"}, &bytes.Buffer{}, &bytes.Buffer{}, func(url string) error {
		opened = url
		cancel()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(opened, "http://127.0.0.1:") || !strings.HasSuffix(opened, "/db") {
		t.Fatalf("opened = %q, want exact http://<listener>/db URL", opened)
	}
	addr := strings.TrimSuffix(strings.TrimPrefix(opened, "http://"), "/db")
	if _, _, err := net.SplitHostPort(addr); err != nil {
		t.Fatalf("opened listener address = %q: %v", addr, err)
	}
}

func TestRunDBUIWithOpenURLErrorClosesListener(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	wantErr := errors.New("open failed")
	var listener *dbUICloseTrackingListener

	err := runDBUIWithOpenURLAndListen(
		t.Context(),
		[]string{"--project", root, "--addr", "127.0.0.1:0", "--open"},
		&bytes.Buffer{},
		&bytes.Buffer{},
		func(string) error { return wantErr },
		func(network, address string) (net.Listener, error) {
			base, err := net.Listen(network, address)
			if err != nil {
				return nil, err
			}
			if err := base.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second)); err != nil {
				base.Close()
				return nil, err
			}
			listener = &dbUICloseTrackingListener{Listener: base}
			return listener, nil
		},
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if listener.closeCalls != 1 {
		t.Fatalf("listener close calls = %d, want 1", listener.closeCalls)
	}
	if _, err := listener.Listener.Accept(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("underlying listener Accept error = %v, want %v", err, net.ErrClosed)
	}
}

type dbUICloseTrackingListener struct {
	net.Listener
	closeCalls int
}

func (l *dbUICloseTrackingListener) Close() error {
	l.closeCalls++
	return l.Listener.Close()
}

func TestRunDBUIReadyFileUsesDefaultProjectEnv(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	readyPath := filepath.Join(t.TempDir(), "ready.json")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() {
		done <- Run(ctx, []string{"db", "ui", "--project", root, "--addr", "127.0.0.1:0", "--no-open", "--ready-file", readyPath}, &stdout, &stderr)
	}()
	got := waitForDBUIReadyFile(t, readyPath)
	credential := readTestListenerCredential(t, got.CredentialsFile)
	readyData, err := os.ReadFile(readyPath)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
		}
	case <-time.After(testutil.Deadline(5 * time.Second)):
		t.Fatalf("db ui did not stop after cancel; stdout=%s stderr=%s", stdout.String(), stderr.String())
	}
	for _, output := range [][]byte{stdout.Bytes(), stderr.Bytes(), readyData} {
		if bytes.Contains(output, []byte(credential.Capability)) {
			t.Fatal("startup output exposed the listener credential")
		}
	}
	if !strings.Contains(stdout.String(), got.CredentialsFile) {
		t.Fatal("startup output omitted the owner credentials file path")
	}
	if _, err := os.Stat(got.CredentialsFile); !os.IsNotExist(err) {
		t.Fatalf("owner credentials file after shutdown: %v", err)
	}
	wantDB := filepath.Join(root, ".glade", "envs", "dev.sqlite")
	if got.URL == "" || !strings.HasSuffix(got.URL, "/db") || filepath.Clean(got.DB) != filepath.Clean(wantDB) || got.Project != root || got.Env != "dev" {
		t.Fatalf("ready = %#v, want db %s", got, wantDB)
	}
	if !strings.Contains(stdout.String(), "Glade db ui") || !strings.Contains(stdout.String(), "/db") {
		t.Fatalf("stdout missing startup summary: %s", stdout.String())
	}
}

func TestRunDBUIScopesRoutesToDBManager(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	readyPath := filepath.Join(t.TempDir(), "ready.json")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() {
		done <- Run(ctx, []string{"db", "ui", "--project", root, "--addr", "127.0.0.1:0", "--no-open", "--ready-file", readyPath}, &stdout, &stderr)
	}()
	ready := waitForDBUIReadyFile(t, readyPath)
	credential := readTestListenerCredential(t, ready.CredentialsFile)
	client := http.Client{Timeout: 2 * time.Second}

	reset, err := http.NewRequest(http.MethodPost, "http://"+ready.Addr+"/services/data/v60.0/glade/reset", nil)
	if err != nil {
		t.Fatal(err)
	}
	reset.Header.Set("Sec-Fetch-Site", "same-origin")
	reset.SetBasicAuth("glade", credential.Capability)
	resetRes, err := client.Do(reset)
	if err != nil {
		t.Fatal(err)
	}
	resetRes.Body.Close()
	if resetRes.StatusCode != http.StatusNotFound {
		t.Fatalf("reset status = %d, want 404", resetRes.StatusCode)
	}

	dbRequest, err := http.NewRequest(http.MethodGet, "http://"+ready.Addr+"/services/data/v60.0/glade/db-manager/objects", nil)
	if err != nil {
		t.Fatal(err)
	}
	dbRequest.Header.Set("Sec-Fetch-Site", "same-origin")
	dbRequest.SetBasicAuth("glade", credential.Capability)
	dbRes, err := client.Do(dbRequest)
	if err != nil {
		t.Fatal(err)
	}
	dbRes.Body.Close()
	if dbRes.StatusCode != http.StatusOK {
		t.Fatalf("db-manager status = %d, want 200", dbRes.StatusCode)
	}
	edit, err := http.NewRequest(http.MethodPost, dbRequest.URL.String()+"/Account/records", nil)
	if err != nil {
		t.Fatal(err)
	}
	edit.Header = dbRequest.Header.Clone()
	result, err := client.Do(edit)
	if err != nil {
		t.Fatal(err)
	}
	result.Body.Close()
	if result.StatusCode != http.StatusConflict {
		t.Fatalf("unversioned write status = %d", result.StatusCode)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
		}
	case <-time.After(testutil.Deadline(5 * time.Second)):
		t.Fatalf("db ui did not stop after cancel; stdout=%s stderr=%s", stdout.String(), stderr.String())
	}
}

func readTestListenerCredential(t *testing.T, path string) listenerCredential {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var credential listenerCredential
	if err := json.Unmarshal(data, &credential); err != nil {
		t.Fatal(err)
	}
	if credential.Capability == "" {
		t.Fatal("missing listener capability")
	}
	return credential
}

func TestWriteDBUIReadyFile(t *testing.T) {
	readyPath := filepath.Join(t.TempDir(), "ready.json")
	dbPath := filepath.Join(t.TempDir(), "project", ".glade", "envs", "dev.sqlite")
	if err := writeDBUIReadyFile(readyPath, "127.0.0.1:43210", dbPath, "/tmp/project", "dev", ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(readyPath)
	if err != nil {
		t.Fatal(err)
	}
	var got dbUIReadyFile
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("ready file is not JSON: %v\n%s", err, data)
	}
	if got.URL != "http://127.0.0.1:43210/db" || got.Addr != "127.0.0.1:43210" || got.DB == "" || got.Project != "/tmp/project" || got.Env != "dev" {
		t.Fatalf("ready = %#v", got)
	}
}

func waitForDBUIReadyFile(t *testing.T, path string) dbUIReadyFile {
	t.Helper()
	deadline := time.Now().Add(testutil.Deadline(10 * time.Second))
	var lastErr error
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > 0 {
			var ready dbUIReadyFile
			if err := json.Unmarshal(data, &ready); err != nil {
				t.Fatalf("ready file is not JSON: %v\n%s", err, data)
			}
			return ready
		}
		lastErr = err
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("ready file was not written: %v", lastErr)
	return dbUIReadyFile{}
}

func TestDBCanonicalOrgOriginSeedAndStoredPrecedence(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  domainUrl: https://seed.example.test/\n")
	dbPath := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "https://seed.example.test" {
		store.Close()
		t.Fatalf("new org origin = %q", org.DomainURL)
	}
	if err := storage.ApplyFixture(&org, storage.Fixture{Version: storage.FixtureVersion, Org: storage.FixtureOrg{DomainURL: "https://stored.example.test/"}}); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  domainUrl: https://changed-seed.example.test\n")
	// A schema refresh must also preserve the saved org origin.
	writeProjectWithWidgetField(t, root, "Extra__c")
	store, org, err = openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if org.DomainURL != "https://stored.example.test" {
		t.Fatalf("saved org origin after config/schema change = %q", org.DomainURL)
	}
}

func TestDBCanonicalOrgOriginSeedsLegacyMetadataAndRejectsInvalidConfig(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Name__c")
	dbPath := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "" {
		store.Close()
		t.Fatalf("unset origin = %q, want persisted unset", org.DomainURL)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  domainUrl: https://legacy-seed.example.test/\n")
	store, org, err = openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "https://legacy-seed.example.test" {
		store.Close()
		t.Fatalf("legacy org origin = %q", org.DomainURL)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  domainUrl: https://invalid.example.test/path\n")
	if store, _, err := openDBStore(nil, dbPath, root); err == nil {
		store.Close()
		t.Fatal("invalid org.domainUrl config was accepted")
	}
}

func TestExecDBRefreshesProjectDeploymentOrdinals(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"first","default":true},{"path":"second"}],"sourceApiVersion":"67.0"}`)
	names := []string{"ZebraReview__c", "AlphaReview__c"}
	for i, pkg := range []string{"first", "second"} {
		name := names[i]
		writeTestFile(t, filepath.Join(root, pkg, "main/default/objects", name, name+".object-meta.xml"),
			`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Example</label><pluralLabel>Examples</pluralLabel></CustomObject>`)
	}
	dbPath := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	for i, name := range names {
		object := org.Objects[name]
		if got := object.Definition.DeploymentOrdinal; got != i+1 {
			t.Fatalf("fresh %s ordinal = %d, want %d", name, got, i+1)
		}
		object.Definition.DeploymentOrdinal = 0
		org.Objects[name] = object
	}
	// A runtime-only deployment is outside the project's ordering inputs.
	const runtimeObject = "RuntimeReview__c"
	org.Objects[runtimeObject] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: runtimeObject, DeploymentOrdinal: 3,
	}}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	const source = `
List<String> names = new List<String>();
for (String key : Schema.getGlobalDescribe().keySet()) {
    if (key == 'zebrareview__c' || key == 'alphareview__c') names.add(key);
}
System.assertEquals('zebrareview__c,alphareview__c', String.join(names, ','));
`
	if code := Run(context.Background(), []string{"exec", "--project", root, "--db", dbPath, source}, &stdout, &stderr); code != 0 {
		t.Fatalf("exec exit %d\nstdout: %s\nstderr: %s", code, &stdout, &stderr)
	}
	reopened, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	org, err = reopened.Load()
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range append(names, runtimeObject) {
		if got := org.Objects[name].Definition.DeploymentOrdinal; got != i+1 {
			t.Errorf("saved %s ordinal = %d, want %d", name, got, i+1)
		}
	}
}

func TestOpenDBStoreRefreshesSOQLFieldSnapshotCompleteness(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	dbPath := filepath.Join(root, "org.sqlite")
	const query = "SELECT pkgone__Absent__c FROM Account"
	for _, complete := range []bool{false, true, false} {
		raw := fmt.Sprintf(`{"objects":[{"name":"Account","fieldsComplete":%t,"fields":[{"name":"Name","type":"Text"}]}]}`, complete)
		writeTestFile(t, filepath.Join(root, "snapshot.json"), raw)
		writeTestFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256([]byte(raw))))
		store, org, err := openDBStore(nil, dbPath, root)
		if err != nil {
			t.Fatal(err)
		}
		_, queryErr := soql.ParseAndExecute(org, query)
		if err := store.SaveIfChanged(org); err != nil {
			store.Close()
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		if complete {
			var missing *soql.QueryError
			if !errors.As(queryErr, &missing) || missing.Message != soql.MissingColumnMessage("pkgone__Absent__c", "Account") {
				t.Fatalf("complete snapshot returned %v", queryErr)
			}
		} else if queryErr != nil {
			t.Fatalf("open snapshot returned %v", queryErr)
		}
	}
}

func TestOpenDBStoreRefreshesSnapshotFieldMetadata(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	dbPath := filepath.Join(root, "org.sqlite")
	const (
		objectName = "Widget__c"
		fieldName  = "Account__c"
		recordID   = storage.ID("a01000000000001")
	)
	writeSnapshot := func(t *testing.T, label, children string) {
		t.Helper()
		raw := fmt.Sprintf(`{"objects":[{"name":"Widget__c","keyPrefix":"a01","fields":[{"name":"Account__c","type":"Lookup","referenceTo":["Account"],"relationshipName":"Account__r","label":%q,"childRelationshipName":%q}]}]}`, label, children)
		writeTestFile(t, filepath.Join(root, "snapshot.json"), raw)
		writeTestFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256([]byte(raw))))
	}
	writeSnapshot(t, "Original Account", "OriginalWidgets__r")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	object := org.Objects[objectName]
	object.PutRecord(recordID, storage.Record{
		ID: recordID, Object: objectName, Fields: map[string]storage.Value{"Name": storage.StringValue("Kept")},
	})
	org.Objects[objectName] = object
	if err := store.Save(org); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	for _, edit := range []struct {
		name, label, children string
	}{
		{"label", "Current Account", "OriginalWidgets__r"},
		{"reverse relationship", "Current Account", "CurrentWidgets__r"},
	} {
		t.Run(edit.name, func(t *testing.T) {
			writeSnapshot(t, edit.label, edit.children)
			store, org, err := openDBStore(nil, dbPath, root)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			object := org.Objects[objectName]
			field := object.Definition.Fields[fieldName]
			if field.Label != edit.label || field.ChildRelationshipName != edit.children {
				t.Errorf("field label and reverse relationship = %q, %q, want %q, %q",
					field.Label, field.ChildRelationshipName, edit.label, edit.children)
			}
			if got := object.Records[recordID].Fields["Name"].String; len(object.Records) != 1 || got != "Kept" {
				t.Errorf("saved records = %d, record name = %q, want 1 record named Kept", len(object.Records), got)
			}
		})
	}
}

func TestDBSchemaUpgradePreservesLegacyCustomShareRows(t *testing.T) {
	testDBSchemaUpgradePreservesLegacyCustomShare(t, false)
}

func TestDBSchemaUpgradePreservesLegacyCustomShareFlow(t *testing.T) {
	testDBSchemaUpgradePreservesLegacyCustomShare(t, true)
}

func testDBSchemaUpgradePreservesLegacyCustomShare(t *testing.T, flowOnly bool) {
	t.Helper()
	t.Run("current-default", func(t *testing.T) {
		testDBSchemaUpgradeWithLegacySharingDefaults(t, flowOnly, "ReadWrite", "ReadWrite")
	})
	t.Run("stale-external-default", func(t *testing.T) {
		testDBSchemaUpgradeWithLegacySharingDefaults(t, flowOnly, "ReadWrite", "")
	})
	t.Run("stale-internal-and-external-defaults", func(t *testing.T) {
		testDBSchemaUpgradeWithLegacySharingDefaults(t, flowOnly, "Private", "Private")
	})
}

func testDBSchemaUpgradeWithLegacySharingDefaults(t *testing.T, flowOnly bool, savedInternalDefault, savedExternalDefault string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	objectPath := filepath.Join(root, "force-app/main/default/objects/Probe__c/Probe__c.object-meta.xml")
	const objectXML = `<CustomObject><label>Probe</label><pluralLabel>Probes</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel>%s</CustomObject>`
	// The old release generated this table regardless of external OWD.
	// An OWD-only edit could also leave the saved default stale.
	writeTestFile(t, objectPath, fmt.Sprintf(objectXML, ""))
	legacy, binding, ok, err := projectOrgAndDBBinding(root)
	if err != nil || !ok {
		t.Fatalf("build legacy project org: %v", err)
	}
	markProjectFlowSources(&legacy)
	parent := legacy.Objects["Probe__c"]
	parent.Definition.SharingModel = savedInternalDefault
	parent.Definition.ExternalSharingModel = savedExternalDefault
	parentID := storage.ID(parent.Definition.KeyPrefix + "000000000001")
	parent.PutRecord(parentID, storage.Record{ID: parentID, Object: "Probe__c", Fields: map[string]storage.Value{"Name": storage.StringValue("Existing probe")}})
	legacy.Objects["Probe__c"] = parent
	share := legacy.Objects["Probe__Share"]
	if !storage.IsGeneratedShareObject(share.Definition) {
		t.Fatal("legacy share table missing")
	}
	shareID := storage.ID(share.Definition.KeyPrefix + "000000000001")
	runtimeFlow := storage.FlowRule{Name: "RuntimeOnly", Active: true}
	if flowOnly {
		share.Definition.FlowRules = append(share.Definition.FlowRules, runtimeFlow)
	} else {
		share.PutRecord(shareID, storage.Record{ID: shareID, Object: "Probe__Share", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(parentID), "RowCause": storage.StringValue("Manual"), "AccessLevel": storage.StringValue("Edit"),
		}})
	}
	legacy.Objects["Probe__Share"] = share
	binding.SchemaFingerprint, err = storage.SchemaFingerprint(legacy)
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "legacy.sqlite")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(legacy); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.SetProjectBinding(binding); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, objectPath, fmt.Sprintf(objectXML, "<externalSharingModel>ReadWrite</externalSharingModel>"))
	for range 2 {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"db", "query", "--project", root, "--db", dbPath, "--json", "SELECT Name FROM Probe__c"}, &stdout, &stderr)
		if code != 0 || !strings.Contains(stdout.String(), "Existing probe") {
			t.Fatalf("query saved project database: exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
		}
	}
	store, err = storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	saved := org.Objects["Probe__Share"]
	if flowOnly {
		if len(saved.Records) != 0 || saved.OccupiedIDSequence != 0 ||
			!reflect.DeepEqual(saved.Definition.FlowRules, []storage.FlowRule{runtimeFlow}) {
			t.Fatalf("empty share table did not retain its saved Flow: %+v", saved)
		}
		return
	}
	savedShare := saved.Records[shareID]
	if savedShare.Fields["RowCause"].String != "Manual" || savedShare.Fields["ParentId"].ID != parentID {
		t.Fatalf("manual share row did not survive refresh: %+v", savedShare)
	}
}
