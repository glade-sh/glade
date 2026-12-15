package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const previewTag = "v1.2.4-preview.2"

func runPreviewScript(t *testing.T, dir, name string, env []string, args ...string) (string, error) {
	t.Helper()
	script, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(script, args...)
	if strings.HasSuffix(name, ".py") {
		cmd = exec.Command("python3", append([]string{script}, args...)...)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func writePreviewIndex(t *testing.T, dir, latest string, rows ...map[string]string) string {
	t.Helper()
	versions := []map[string]string{}
	versions = append(versions, rows...)
	data, err := json.Marshal(map[string]any{"schemaVersion": 1, "channel": "stable", "latest": latest, "versions": versions})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "existing-index.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return "file://" + path
}

func readIndex(t *testing.T, path string) (string, []map[string]string) {
	t.Helper()
	var index struct {
		Latest   string              `json:"latest"`
		Versions []map[string]string `json:"versions"`
	}
	if err := json.Unmarshal(mustReadFile(t, path), &index); err != nil {
		t.Fatal(err)
	}
	return index.Latest, index.Versions
}

func TestReleaseIndexPreviewKeepsStableLatest(t *testing.T) {
	dir := t.TempDir()
	existing := writePreviewIndex(t, dir, "v1.2.3",
		map[string]string{"version": "v1.2.3", "manifest": "https://downloads.glade.sh/v1.2.3/release-manifest.json"},
		map[string]string{"version": "v1.2.4-preview.1", "channel": "preview", "manifest": "https://downloads.glade.sh/v1.2.4-preview.1/release-manifest.json"},
	)
	output := filepath.Join(dir, "index.json")
	if out, err := runPreviewScript(t, dir, "release-index.py", nil, "--version", previewTag, "--existing-index-url", existing, "--output", output); err != nil {
		t.Fatalf("release-index: %v\n%s", err, out)
	}
	latest, rows := readIndex(t, output)
	if latest != "v1.2.3" {
		t.Fatalf("a preview moved latest to %s", latest)
	}
	var got []string
	for _, row := range rows {
		got = append(got, row["version"]+"="+row["channel"])
	}
	// Semver order: previews sort below the release they precede, newest first.
	want := []string{previewTag + "=preview", "v1.2.4-preview.1=preview", "v1.2.3=stable"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("index rows = %v, want %v", got, want)
	}
}

func TestReleaseIndexStableMovesLatestAndSortsAbovePreviews(t *testing.T) {
	dir := t.TempDir()
	existing := writePreviewIndex(t, dir, "v1.2.3",
		map[string]string{"version": "v1.2.3", "manifest": "m3"},
		map[string]string{"version": "v1.2.4-preview.10", "channel": "preview", "manifest": "m10"},
		map[string]string{"version": "v1.2.4-preview.9", "channel": "preview", "manifest": "m9"},
	)
	output := filepath.Join(dir, "index.json")
	if out, err := runPreviewScript(t, dir, "release-index.py", nil, "--version", "v1.2.4", "--existing-index-url", existing, "--output", output); err != nil {
		t.Fatalf("release-index: %v\n%s", err, out)
	}
	latest, rows := readIndex(t, output)
	if latest != "v1.2.4" {
		t.Fatalf("latest = %s, want v1.2.4", latest)
	}
	var got []string
	for _, row := range rows {
		got = append(got, row["version"]+"="+row["channel"])
	}
	want := []string{"v1.2.4=stable", "v1.2.4-preview.10=preview", "v1.2.4-preview.9=preview", "v1.2.3=stable"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("index rows = %v, want %v", got, want)
	}
}

func TestReleaseIndexRejectsBadPreviewInputs(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "index.json")
	if out, err := runPreviewScript(t, dir, "release-index.py", nil, "--version", previewTag, "--existing-index-url", "file://"+filepath.Join(dir, "missing.json"), "--output", output); err == nil {
		t.Fatalf("a preview without a readable stable index was accepted\n%s", out)
	}
	existing := writePreviewIndex(t, dir, "v1.2.4-preview.1")
	if out, err := runPreviewScript(t, dir, "release-index.py", nil, "--version", previewTag, "--existing-index-url", existing, "--output", output); err == nil {
		t.Fatalf("a preview as the existing latest was accepted\n%s", out)
	}
	for _, version := range []string{"v1.2.4-preview.0", "v1.2.4-rc.1", "v1.2.4-preview", "1.2.4"} {
		if out, err := runPreviewScript(t, dir, "release-index.py", nil, "--version", version, "--existing-index-url", existing, "--output", output); err == nil {
			t.Fatalf("version %q was accepted\n%s", version, out)
		}
	}
}

func TestReleaseNotesForPreviewTags(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.md")
	body := "# Notes\n\n## v1.2.4 - 2026-12-20\n\nStable body.\n\n## v1.2.4-preview.1\n\nPreview one body.\n\n## v1.2.3\n\nOlder.\n"
	if err := os.WriteFile(notes, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"v1.2.4":           {"Stable body."},
		"v1.2.4-preview.1": {"Preview one body."},
		"v1.2.4-preview.2": {"Preview 2 of v1.2.4.", "Stable body."},
	}
	for version, wants := range cases {
		out, err := runPreviewScript(t, dir, "release-notes.sh", nil, version, notes)
		if err != nil {
			t.Fatalf("%s: %v\n%s", version, err, out)
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Fatalf("%s notes missing %q:\n%s", version, want, out)
			}
		}
		if version == "v1.2.4-preview.1" && strings.Contains(out, "Stable body") {
			t.Fatalf("explicit preview section fell back to stable notes:\n%s", out)
		}
	}
	if out, err := runPreviewScript(t, dir, "release-notes.sh", nil, "v9.9.9-preview.1", notes); err == nil {
		t.Fatalf("preview with no stable section was accepted\n%s", out)
	}
}

func TestVerifySalesforceCheckAcceptsPreviewTagWithSameTrailerRule(t *testing.T) {
	root := makeSalesforceCheckFixture(t)
	runGitSF(t, root, "init", "-q")
	runGitSF(t, root, "config", "user.name", "Test")
	runGitSF(t, root, "config", "user.email", "test@example.com")
	runGitSF(t, root, "add", ".")
	runGitSF(t, root, "commit", "-qm", "fixture")
	runGitSF(t, root, "tag", "-a", previewTag, "-m", "Release "+previewTag+"\n\nGlade-Tools-SHA: "+testToolsSHA)
	verify := filepath.Join(root, "scripts", "verify-salesforce-check.sh")
	cmd := exec.Command(verify, "--tag-tools-sha", previewTag)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != testToolsSHA {
		t.Fatalf("preview tag trailer: %v\n%s", err, out)
	}
	for _, args := range [][]string{
		{"tag", "v1.2.4-preview.3"},
		{"tag", "-a", "v1.2.4-preview.4", "-m", "No authority"},
		{"tag", "-a", "v1.2.4-preview.5", "-m", "Glade-Tools-SHA: " + testToolsSHA + "\nGlade-Tools-SHA: " + strings.Repeat("4", 40)},
		{"tag", "-a", "v1.2.4-preview.6", "-m", "Glade-Tools-SHA: " + strings.Repeat("A", 40)},
	} {
		runGitSF(t, root, args...)
		tag := args[1]
		if tag == "-a" {
			tag = args[2]
		}
		cmd := exec.Command(verify, "--tag-tools-sha", tag)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Fatalf("invalid preview tag %s accepted: %s", tag, out)
		}
	}
}

// promoteFixture builds a git checkout with an origin, an annotated preview
// tag, a RELEASE_NOTES section for the stable release and a preflight stub.
func promoteFixture(t *testing.T, preflight string) (root, sha, evidence string) {
	t.Helper()
	remote := t.TempDir()
	runGitSF(t, remote, "init", "-q", "--bare")
	root = makeSalesforceCheckFixture(t)
	for _, name := range []string{"release-promote.sh", "release-notes.sh"} {
		writeExecutable(t, filepath.Join(root, "scripts", name), string(mustReadFile(t, name)))
	}
	writeExecutable(t, filepath.Join(root, "scripts", "release-preflight.sh"), preflight)
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "RELEASE_NOTES.md"), []byte("# Notes\n\n## v1.2.4 - 2026-12-20\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitSF(t, root, "init", "-q")
	runGitSF(t, root, "config", "user.name", "Test")
	runGitSF(t, root, "config", "user.email", "test@example.com")
	runGitSF(t, root, "add", ".")
	runGitSF(t, root, "commit", "-qm", "fixture")
	runGitSF(t, root, "remote", "add", "origin", remote)
	runGitSF(t, root, "tag", "-a", previewTag, "-m", "Release "+previewTag+"\n\nGlade-Tools-SHA: "+testToolsSHA)
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha = strings.TrimSpace(string(out))
	evidence = filepath.Join(t.TempDir(), "evidence.txt")
	if err := os.WriteFile(evidence, []byte("full run and corpus gate passed at "+sha+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, sha, evidence
}

func TestReleasePromotePrintsTheSameCommitAndCreatesNothing(t *testing.T) {
	root, sha, evidence := promoteFixture(t, "#!/usr/bin/env bash\necho \"$@\" > \"$PREFLIGHT_ARGS\"\n")
	args := filepath.Join(root, "preflight.args")
	out, err := runPreviewScript(t, root, filepath.Join(root, "scripts", "release-promote.sh"), []string{"PREFLIGHT_ARGS=" + args}, previewTag, evidence)
	if err != nil {
		t.Fatalf("promote: %v\n%s", err, out)
	}
	want := `git tag -a "v1.2.4" "` + sha + `" -m "Release v1.2.4" -m "Glade-Tools-SHA: ` + testToolsSHA + `"`
	if !strings.Contains(out, want) || !strings.Contains(out, `git push origin "refs/tags/v1.2.4"`) {
		t.Fatalf("promotion commands missing %q:\n%s", want, out)
	}
	if got := strings.TrimSpace(string(mustReadFile(t, args))); got != sha+" "+testToolsSHA {
		t.Fatalf("preflight args = %q", got)
	}
	if tags, _ := exec.Command("git", "-C", root, "tag", "-l", "v1.2.4").Output(); len(strings.TrimSpace(string(tags))) != 0 {
		t.Fatalf("promotion created a tag: %s", tags)
	}
}

func TestReleasePromoteRefusals(t *testing.T) {
	promote := func(t *testing.T, root string, args ...string) (string, error) {
		return runPreviewScript(t, root, filepath.Join(root, "scripts", "release-promote.sh"), nil, args...)
	}
	pass := "#!/usr/bin/env bash\nexit 0\n"

	t.Run("failing preflight", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, "#!/usr/bin/env bash\necho Do not tag >&2\nexit 1\n")
		if out, err := promote(t, root, previewTag, evidence); err == nil {
			t.Fatalf("promotion passed without approvals\n%s", out)
		}
	})
	t.Run("evidence for another commit", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, pass)
		if err := os.WriteFile(evidence, []byte("passed at "+strings.Repeat("9", 40)), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := promote(t, root, previewTag, evidence); err == nil || !strings.Contains(out, "exactly") {
			t.Fatalf("mismatched evidence accepted: %v\n%s", err, out)
		}
	})
	t.Run("stable tag already exists", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, pass)
		runGitSF(t, root, "tag", "-a", "v1.2.4", "-m", "Glade-Tools-SHA: "+testToolsSHA)
		if out, err := promote(t, root, previewTag, evidence); err == nil || !strings.Contains(out, "already exists") {
			t.Fatalf("existing stable tag accepted: %v\n%s", err, out)
		}
	})
	t.Run("stable tag exists on origin", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, pass)
		runGitSF(t, root, "tag", "-a", "v1.2.4", "-m", "Glade-Tools-SHA: "+testToolsSHA)
		runGitSF(t, root, "push", "-q", "origin", "refs/tags/v1.2.4")
		runGitSF(t, root, "tag", "-d", "v1.2.4")
		if out, err := promote(t, root, previewTag, evidence); err == nil || !strings.Contains(out, "origin") {
			t.Fatalf("remote stable tag accepted: %v\n%s", err, out)
		}
	})
	t.Run("not a preview or lightweight", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, pass)
		runGitSF(t, root, "tag", "v1.2.4-preview.9")
		for _, tag := range []string{"v1.2.4", "v1.2.4-rc.1", "v1.2.4-preview.9"} {
			if out, err := promote(t, root, tag, evidence); err == nil {
				t.Fatalf("%s accepted\n%s", tag, out)
			}
		}
	})
	t.Run("missing stable release notes", func(t *testing.T) {
		root, _, evidence := promoteFixture(t, pass)
		if err := os.WriteFile(filepath.Join(root, "docs", "RELEASE_NOTES.md"), []byte("# Notes\n\n## v1.2.3\n\nOld.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGitSF(t, root, "commit", "-qam", "drop notes")
		runGitSF(t, root, "tag", "-a", "v1.2.4-preview.3", "-m", "Release v1.2.4-preview.3\n\nGlade-Tools-SHA: "+testToolsSHA)
		out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(evidence, out, 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := promote(t, root, "v1.2.4-preview.3", evidence); err == nil || !strings.Contains(out, "release notes") {
			t.Fatalf("promotion without stable notes accepted: %v\n%s", err, out)
		}
	})
}

func TestReleaseWorkflowPublishesPreviewsWithoutMovingLatest(t *testing.T) {
	document, text := readReleaseWorkflowDocument(t)
	prepare := releaseWorkflowJobBlock(t, text, "prepare", "shared-payload")
	for _, want := range []string{"-preview\\.[1-9][0-9]*$", "--prerelease --latest=false"} {
		if !strings.Contains(prepare, want) {
			t.Fatalf("preview GitHub Release creation missing %q", want)
		}
	}
	if strings.Contains(prepare, "--prerelease --latest=false\n            gh release create") {
		t.Fatal("prerelease flags must be passed to gh release create")
	}

	assemble := document.Jobs["publish"].Steps[releaseWorkflowStepIndex(t, document.Jobs["publish"], "Assemble checksums")].Run
	script := assemble[strings.Index(assemble, "python3 <<'PY'\n")+len("python3 <<'PY'\n"):]
	script = script[:strings.Index(script, "\nPY\n")]
	for _, tc := range []struct {
		version, channel string
		latest           bool
	}{{"v1.2.4", "stable", true}, {previewTag, "preview", false}} {
		t.Run(tc.channel, func(t *testing.T) {
			dir := t.TempDir()
			sha := strings.Repeat("a", 40)
			for name, body := range map[string]string{
				"required-ci-attestation.json":       `{"sha":"` + sha + `","conclusion":"success"}`,
				"salesforce-release-authority.json":  `{"gladeSHA":"` + sha + `"}`,
				"release-manifest-linux-amd64.json":  `{"schemaVersion":2,"channel":"` + tc.channel + `","version":"` + tc.version + `","assets":[]}`,
				"release-manifest-darwin-arm64.json": `{"schemaVersion":2,"channel":"` + tc.channel + `","version":"` + tc.version + `","assets":[]}`,
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("python3", "-")
			cmd.Dir = dir
			cmd.Stdin = strings.NewReader(script)
			cmd.Env = append(os.Environ(), "VERSION="+tc.version, "GITHUB_SHA="+sha)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("assemble: %v\n%s", err, out)
			}
			var manifest struct {
				Channel string `json:"channel"`
				Version string `json:"version"`
			}
			if err := json.Unmarshal(mustReadFile(t, filepath.Join(dir, "release-manifest.json")), &manifest); err != nil || manifest.Channel != tc.channel || manifest.Version != tc.version {
				t.Fatalf("combined manifest = %+v, %v", manifest, err)
			}
			if _, err := os.Stat(filepath.Join(dir, tc.version, "release-manifest.json")); err != nil {
				t.Fatalf("version directory manifest missing: %v", err)
			}
			_, err := os.Stat(filepath.Join(dir, "latest", "release-manifest.json"))
			if tc.latest != (err == nil) {
				t.Fatalf("latest/ present = %v, want %v", err == nil, tc.latest)
			}
		})
	}
	// A manifest from the wrong channel is refused.
	dir := t.TempDir()
	sha := strings.Repeat("a", 40)
	for name, body := range map[string]string{
		"required-ci-attestation.json":      `{"sha":"` + sha + `","conclusion":"success"}`,
		"salesforce-release-authority.json": `{"gladeSHA":"` + sha + `"}`,
		"release-manifest-linux-amd64.json": `{"schemaVersion":2,"channel":"stable","version":"` + previewTag + `","assets":[]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("python3", "-")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(script)
	cmd.Env = append(os.Environ(), "VERSION="+previewTag, "GITHUB_SHA="+sha)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("a stable manifest for a preview tag was assembled\n%s", out)
	}

	distribute := document.Jobs["distribute"]
	resolve := distribute.Steps[releaseWorkflowStepIndex(t, distribute, "Resolve published release")].Run
	for _, want := range []string{`-preview\.[1-9][0-9]*$`, "channel=preview", `RELEASE_CHANNEL=$channel`, "vX.Y.Z or vX.Y.Z-preview.N"} {
		if !strings.Contains(resolve, want) {
			t.Fatalf("distribute resolution missing %q", want)
		}
	}
	verify := distribute.Steps[releaseWorkflowStepIndex(t, distribute, "Verify public downloads")].Run
	for _, want := range []string{
		`.latest != $version and any(.versions[]; .version == $version and .channel == "preview")`,
		`.latest == $version and any(.versions[]; .version == $version and (.channel // "stable") == "stable")`,
		`test "$(jq -er .version "$public/latest-release-manifest.json")" != "$VERSION"`,
	} {
		if !strings.Contains(verify, want) {
			t.Fatalf("public verification missing %q", want)
		}
	}
	for _, name := range []string{"Wait for site release version", "Install site smoke dependencies", "Install Playwright Chromium", "Smoke-test the deployed site"} {
		if step := distribute.Steps[releaseWorkflowStepIndex(t, distribute, name)]; step.If != "${{ env.RELEASE_CHANNEL == 'stable' }}" {
			t.Fatalf("site step %q must be stable-only, if=%q", name, step.If)
		}
	}
	redeploy := distribute.Steps[releaseWorkflowStepIndex(t, distribute, "Redeploy site")].Run
	if !strings.Contains(redeploy, `"$RELEASE_CHANNEL" == preview`) {
		t.Fatal("a preview must not redeploy the site")
	}
}

func TestDistributionChecksAcceptPreviewTags(t *testing.T) {
	for _, script := range []string{"release-distribution-check.sh", "verify-release-download.sh"} {
		text := string(mustReadFile(t, script))
		if !strings.Contains(text, `preview\.[1-9][0-9]*`) {
			t.Errorf("%s does not accept vX.Y.Z-preview.N", script)
		}
	}
	for _, bad := range []string{"v1.2.4-preview.0", "v1.2.4-rc.1", "1.2.4", "latest"} {
		cmd := exec.Command("bash", "release-distribution-check.sh", bad)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "usage") {
			t.Errorf("distribution check accepted %q: %v\n%s", bad, err, out)
		}
		cmd = exec.Command("sh", "verify-release-download.sh", bad)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "usage") {
			t.Errorf("download verifier accepted %q: %v\n%s", bad, err, out)
		}
	}
}
