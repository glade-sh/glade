package repoguard

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"regexp/syntax"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/project"
)

type repoScanFile struct {
	rel  string
	text string
}

type repoScanSnapshot struct {
	paths []string
	files []repoScanFile
	byRel map[string]repoScanFile
}

type repoScanCache[T any] struct {
	once  sync.Once
	build func() (T, error)
	value T
	err   error
}

type repoScanBuilder struct {
	inventory func(string) ([]string, error)
	stat      func(string) (os.FileInfo, error)
	readFile  func(string) ([]byte, error)
}

func (cache *repoScanCache[T]) snapshot() (T, error) {
	cache.once.Do(func() {
		cache.value, cache.err = cache.build()
	})
	return cache.value, cache.err
}

var canonicalRepoRoot = repositoryRootPath()

var canonicalRepoScan = repoScanCache[repoScanSnapshot]{build: func() (repoScanSnapshot, error) {
	return buildRepoScan(canonicalRepoRoot)
}}

func TestNoCorpusSpecificReferencesInRuntimeCode(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range repoGoFiles(t, root) {
		if allowsCorpusTerms(rel) {
			continue
		}
		for index, matched := range matchGuardedCorpusTerms(guardedCorpusTerms, readRepoFile(t, root, rel), true) {
			if matched {
				t.Errorf("%s contains forbidden corpus term %s", rel, guardedCorpusTerms[index].label)
			}
		}
	}
}

func TestNoPrivateExamplePackageReferences(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range repoExistingTrackedPaths(t, root) {
		checkPrivateExamplePackageText(t, rel, rel)
	}
	for _, file := range repoRegularFiles(t, root) {
		if strings.IndexByte(file.text, 0) >= 0 {
			continue
		}
		checkPrivateExamplePackageText(t, file.rel, file.text)
	}
}

func TestNoPersonalAbsolutePathsInTrackedText(t *testing.T) {
	root := repoRoot(t)
	forbidden := "/Users/" + "matt"
	for _, file := range repoRegularFiles(t, root) {
		if strings.IndexByte(file.text, 0) >= 0 {
			continue
		}
		if strings.Contains(file.text, forbidden) {
			t.Errorf("%s contains a personal absolute path", file.rel)
		}
	}
}

func TestNoPrivateOrgAliasesInPublicDocs(t *testing.T) {
	for _, file := range repoRegularFiles(t, repoRoot(t)) {
		if !isHumanFacingExampleSurface(file.rel) || strings.IndexByte(file.text, 0) >= 0 {
			continue
		}
		if match := findGuardedOrgAlias(guardedOrgAliases, file.text, true); match.index >= 0 {
			t.Errorf("%s contains private org alias %s at byte %d", file.rel, guardedOrgAliases[match.index].label, match.start)
		}
	}
}

func TestPublicExampleNamesAvoidGenericPlaceholders(t *testing.T) {
	root := repoRoot(t)
	for _, file := range repoRegularFiles(t, root) {
		if !isHumanFacingExampleSurface(file.rel) {
			continue
		}
		if strings.IndexByte(file.text, 0) >= 0 {
			continue
		}
		text := file.text
		for _, term := range genericExampleNameTerms() {
			if strings.Contains(text, term) {
				t.Errorf("%s contains generic example name %q; use macrodata-apex, RefinementService, FileRow, or refinement-local instead", file.rel, term)
			}
		}
	}
}

func TestNoAgentPlanningDocsInReleaseSurface(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range repoExistingTrackedPaths(t, root) {
		if strings.HasPrefix(rel, "docs/superpowers/") {
			t.Errorf("%s is an agent planning artifact; keep release docs product-facing", rel)
		}
	}
	for _, file := range repoRegularFiles(t, root) {
		if strings.HasPrefix(file.rel, "docs/superpowers/") || (!strings.HasPrefix(file.rel, "docs/") && !strings.HasPrefix(file.rel, "site/docs-src/")) {
			continue
		}
		if strings.IndexByte(file.text, 0) >= 0 {
			continue
		}
		if strings.Contains(file.text, "For agentic workers") {
			t.Errorf("%s contains agent planning instructions; keep release docs product-facing", file.rel)
		}
	}
}

func TestCaseInsensitiveEqualityAvoidsToLower(t *testing.T) {
	root := repoRoot(t)
	pattern := regexp.MustCompile(`strings\.ToLower\([^\n]+\)\s*(?:==|!=)|(?:==|!=)\s*strings\.ToLower\(`)
	for _, rel := range repoGoFiles(t, root) {
		for _, match := range pattern.FindAllString(readRepoFile(t, root, rel), -1) {
			// Preserve this existing lowercase-normalized form-key comparison until
			// an org-backed change establishes broader Unicode simple-fold behavior.
			if rel == "internal/visualforce/form_binding.go" && match == "strings."+"ToLower(formFieldBindingName(key)) !=" {
				continue
			}
			// Type-owner deduplication keeps the strings.ToLower identity the
			// previous map key used; Unicode simple folding differs for final
			// sigma, long s and dotted capital I. ASCII pairs use EqualFold.
			if rel == "internal/vm/construct_runtime.go" && match == "strings."+"ToLower(left) ==" {
				continue
			}
			// The class index is keyed by strings.ToLower; folding long s or the
			// Kelvin sign would accept names that the index itself does not have.
			if rel == "internal/visualforce/apex_classes.go" && match == "strings."+"ToLower(declaration.Name) ==" {
				continue
			}
			t.Errorf("%s uses ToLower for equality; use strings.EqualFold: %s", rel, match)
		}
	}
}

func TestNoStringByteLengthAllocation(t *testing.T) {
	root := repoRoot(t)
	needle := "len(" + "[]byte("
	for _, rel := range repoGoFiles(t, root) {
		if strings.Contains(readRepoFile(t, root, rel), needle) {
			t.Errorf("%s converts a string to bytes just to count it; use len(string) or reuse a byte slice", rel)
		}
	}
}

// storage's object-name cache treats an Objects map with an unchanged count as
// holding unchanged names, so product code removes objects through
// storage.DeleteObject, which drops that cache.
func TestOrgObjectDeletesDropObjectNameCache(t *testing.T) {
	root := repoRoot(t)
	pattern := regexp.MustCompile(`\bdelete\([^,()]*\bObjects,`)
	allowed := map[string]string{
		"internal/storage/object_name_index.go": "delete(org.Objects,",
		// A private copy of the map, cloned into a fresh cache before any lookup.
		"internal/apextest/runtime_patch.go": "delete(ambientOrg.Objects,",
	}
	for _, rel := range repoGoFiles(t, root) {
		if strings.HasSuffix(rel, "_test.go") {
			continue
		}
		for _, match := range pattern.FindAllString(readRepoFile(t, root, rel), -1) {
			if allowed[rel] == match {
				continue
			}
			t.Errorf("%s deletes from an org's Objects map directly; use storage.DeleteObject: %s", rel, match)
		}
	}
}

func TestReleaseBuildProducesParserCapableArtifacts(t *testing.T) {
	root := repoRoot(t)
	text := readRepoFile(t, root, "scripts/release-build.sh")
	if !regexp.MustCompile(`(?m)^\s*CGO_ENABLED=1 go build [^\n]+ \./cmd/glade[ \t]*$`).MatchString(text) {
		t.Fatal("scripts/release-build.sh must build cmd/glade with CGO enabled for the Apex parser")
	}
	if !strings.Contains(text, "doctor --json") || !strings.Contains(text, `"parserOK": true`) {
		t.Fatal("scripts/release-build.sh must verify doctor --json reports parserOK true")
	}
	if strings.Contains(text, "doctor 2>/dev/null | grep -q") {
		t.Fatal("scripts/release-build.sh must not pipe doctor into grep -q under pipefail")
	}
}

func TestNoTrackedBuildArtifacts(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range repoCachedFiles(t, root) {
		if isTrackedBuildArtifact(rel) {
			t.Errorf("%s is a tracked build artifact", rel)
		}
	}
}

func TestRepoRootProjectScopeStaysNarrow(t *testing.T) {
	root := repoRoot(t)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	wantPackageDirs := []string{"testdata/local-tests/lwc-shell/force-app"}
	if got := packageDirPaths(p.PackageDirectories); !stringSlicesEqual(got, wantPackageDirs) {
		t.Fatalf("repo root packageDirs = %#v, want %#v", got, wantPackageDirs)
	}

	for _, file := range projectFiles(p) {
		rel, err := filepath.Rel(root, file)
		if err != nil {
			t.Fatalf("rel %s: %v", file, err)
		}
		rel = filepath.ToSlash(rel)
		if isBroadRootProjectFile(rel) {
			t.Errorf("repo root project loaded out-of-scope file %s", rel)
		}
	}
}

func TestTrackedBuildArtifactMatcher(t *testing.T) {
	tests := map[string]bool{
		"apextest.test":              true,
		"internal/vm/vm.test":        true,
		"bin/glade":                  true,
		"dist/SHA256SUMS.txt":        true,
		"coverage.out":               true,
		"internal/server/.DS_Store":  true,
		"docs/coverage.out.md":       false,
		"internal/testreport/report": false,
	}
	for rel, want := range tests {
		if got := isTrackedBuildArtifact(rel); got != want {
			t.Fatalf("isTrackedBuildArtifact(%q) = %v, want %v", rel, got, want)
		}
	}
}

func packageDirPaths(dirs []project.PackageDirectory) []string {
	out := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		out = append(out, filepath.ToSlash(dir.Path))
	}
	return out
}

func stringSlicesEqual(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func projectFiles(p project.Project) []string {
	var out []string
	out = append(out, p.ApexFiles...)
	out = append(out, p.ObjectFiles...)
	out = append(out, p.FieldFiles...)
	out = append(out, p.FieldSetFiles...)
	out = append(out, p.FeatureParameterFiles...)
	out = append(out, p.RecordTypeFiles...)
	out = append(out, p.ValidationRuleFiles...)
	out = append(out, p.LabelFiles...)
	out = append(out, p.TranslationFiles...)
	out = append(out, p.StaticResourceFiles...)
	out = append(out, p.StaticResourceMetas...)
	out = append(out, p.DataCategoryGroupFiles...)
	out = append(out, p.DataWeaveFiles...)
	out = append(out, p.DataWeaveMetas...)
	out = append(out, p.ContentAssetFiles...)
	out = append(out, p.ContentAssetMetas...)
	out = append(out, p.EmailTemplateFiles...)
	out = append(out, p.FolderFiles...)
	out = append(out, p.ReportFiles...)
	out = append(out, p.DashboardFiles...)
	out = append(out, p.NamedCredentialFiles...)
	out = append(out, p.RemoteSiteFiles...)
	out = append(out, p.CustomMetadataFiles...)
	out = append(out, p.WorkflowFiles...)
	out = append(out, p.FlowFiles...)
	out = append(out, p.ProfileFiles...)
	out = append(out, p.PermissionSetFiles...)
	out = append(out, p.PermissionSetGroupFiles...)
	out = append(out, p.PermissionAssignmentFiles...)
	out = append(out, p.ListViewFiles...)
	out = append(out, p.LayoutFiles...)
	out = append(out, p.CompactLayoutFiles...)
	out = append(out, p.TabFiles...)
	out = append(out, p.WebLinkFiles...)
	out = append(out, p.QuickActionFiles...)
	out = append(out, p.GlobalValueSetFiles...)
	out = append(out, p.StandardValueSetFiles...)
	out = append(out, p.ValueSetTranslationFiles...)
	out = append(out, p.FlexiPageFiles...)
	out = append(out, p.ApplicationFiles...)
	out = append(out, p.VisualforcePageFiles...)
	out = append(out, p.VisualforceComponentFiles...)
	out = append(out, p.AuraFiles...)
	out = append(out, p.LWCFiles...)
	out = append(out, p.LWCHTMLFiles...)
	out = append(out, p.LWCCSSFiles...)
	out = append(out, p.LWCMetaFiles...)
	return out
}

func isBroadRootProjectFile(rel string) bool {
	if inGuardedCorpusDir(rel) || strings.HasPrefix(rel, ".sfdx/") || strings.HasPrefix(rel, ".sf/") {
		return true
	}
	if strings.Contains(rel, "/testdata/") || strings.HasPrefix(rel, "internal/") {
		return true
	}
	return false
}

// inGuardedCorpusDir reports whether rel's first path segment is exactly
// the first guarded corpus term, a local corpus checkout directory.
func inGuardedCorpusDir(rel string) bool {
	segment, _, nested := strings.Cut(rel, "/")
	return nested && guardedCorpusTerms[0].is([]byte(segment), false)
}

func regularFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func TestGenericSObjectHandlersAvoidStandardObjectShortcuts(t *testing.T) {
	root := repoRoot(t)
	paths := []string{
		"internal/vm/platform_sobject_members.go",
		"internal/vm/sobject_member_dispatch.go",
		"internal/vm/lookup_assign.go",
	}
	terms := []string{"Opportunity", "OpportunityStage", "StageName", "IsClosed", "IsWon"}
	for _, rel := range paths {
		text := readRepoFile(t, root, rel)
		for _, term := range terms {
			if strings.Contains(text, term) {
				t.Errorf("%s contains generic SObject shortcut term %q", rel, term)
			}
		}
	}
}

func TestPluginMaintenanceBoundary(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range []string{
		"internal/apexdocs",
		"internal/" + "perfscan",
		"internal/surfaceledger",
		"internal/projectscan",
		"internal/compat",
		"docs/fixtures",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s must live in a plugin, not the product repo", rel)
		} else if !os.IsNotExist(err) {
			t.Errorf("stat %s: %v", rel, err)
		}
	}

	for _, rel := range repoGoFiles(t, root) {
		text := readRepoFile(t, root, rel)
		toolsImport := regexp.MustCompile(`(?m)^\s*(?:\w+\s+)?"github\.com/glade-sh/glade/` + "tools")
		if toolsImport.MatchString(text) {
			t.Errorf("%s imports glade-tools; product repo must not depend on plugins", rel)
		}
		perfscanImport := regexp.MustCompile(`(?m)^\s*(?:\w+\s+)?"github\.com/glade-sh/glade/internal/` + "perfscan")
		if perfscanImport.MatchString(text) {
			t.Errorf("%s imports %s; performance scan belongs to the plugin", rel, "internal/"+"perfscan")
		}
	}

	help := readRepoFile(t, root, "internal/cliui/help.go")
	if strings.Contains(help, "inspect performance") {
		t.Error("product help still lists inspect performance")
	}

	for _, rel := range []string{"README.md", "docs/LOCAL_TESTING.md", "docs/INSTALL.md", "docs/COMPATIBILITY.md"} {
		if strings.Contains(readRepoFile(t, root, rel), "glade inspect performance") {
			t.Errorf("%s still routes performance scans through glade inspect performance", rel)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	return canonicalRepoRoot
}

func TestRepositoryRootPathFindsModuleRoot(t *testing.T) {
	root := repositoryRootPath()
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatal("repository root does not contain go.mod")
	}
	if _, err := os.Stat(filepath.Join(root, "internal", "repoguard", "repo_standards_test.go")); err != nil {
		t.Fatal("repository root does not contain the repoguard package")
	}
}

func repositoryRootPath() string {
	dir, err := os.Getwd()
	if err != nil {
		panic("working directory unavailable")
	}
	for dir = filepath.Clean(dir); ; {
		module := filepath.Join(dir, "go.mod")
		packageDir := filepath.Join(dir, "internal", "repoguard")
		if _, err := os.Stat(module); err == nil {
			if info, err := os.Stat(packageDir); err == nil && info.IsDir() {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	panic("repository root not found")
}

func repoGoFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	for _, dir := range []string{"cmd", "internal"} {
		base := filepath.Join(root, dir)
		err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func repoTrackedFiles(t *testing.T, root string) []string {
	t.Helper()
	return repoCachedFiles(t, root)
}

func repoCachedFiles(t *testing.T, root string) []string {
	t.Helper()
	snapshot, err := repoScan(root)
	if err != nil {
		t.Fatal(err)
	}
	return append([]string(nil), snapshot.paths...)
}

func repoRegularFiles(t *testing.T, root string) []repoScanFile {
	t.Helper()
	snapshot, err := repoScan(root)
	if err != nil {
		t.Fatal(err)
	}
	return append([]repoScanFile(nil), snapshot.files...)
}

func repoExistingTrackedPaths(t *testing.T, root string) []string {
	t.Helper()
	files := repoRegularFiles(t, root)
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, file.rel)
	}
	return paths
}

func repoScan(root string) (repoScanSnapshot, error) {
	if filepath.Clean(root) == canonicalRepoRoot {
		return canonicalRepoScan.snapshot()
	}
	return buildRepoScan(root)
}

func buildRepoScan(root string) (repoScanSnapshot, error) {
	return repoScanBuilder{
		inventory: repoCachedFileInventory,
		stat:      os.Stat,
		readFile:  os.ReadFile,
	}.scan(root)
}

func (builder repoScanBuilder) scan(root string) (repoScanSnapshot, error) {
	files, err := builder.inventory(root)
	if err != nil {
		return repoScanSnapshot{}, err
	}
	snapshot := repoScanSnapshot{
		paths: append([]string(nil), files...),
		files: make([]repoScanFile, 0, len(files)),
		byRel: make(map[string]repoScanFile, len(files)),
	}
	for _, rel := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := builder.stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return repoScanSnapshot{}, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := builder.readFile(path)
		if err != nil {
			return repoScanSnapshot{}, err
		}
		file := repoScanFile{rel: rel, text: string(data)}
		snapshot.files = append(snapshot.files, file)
		snapshot.byRel[rel] = file
	}
	return snapshot, nil
}

func repoCachedFileInventory(root string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "--cached")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files --cached: %w", err)
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			continue
		}
		files = append(files, filepath.ToSlash(line))
	}
	return files, nil
}

func isTrackedBuildArtifact(rel string) bool {
	path := filepath.ToSlash(rel)
	base := filepath.Base(path)
	return strings.HasSuffix(base, ".test") ||
		base == ".DS_Store" ||
		base == "coverage.out" ||
		strings.HasPrefix(path, "bin/") ||
		strings.HasPrefix(path, "dist/")
}

func readRepoFile(t *testing.T, root, rel string) string {
	t.Helper()
	snapshot, err := repoScan(root)
	if err != nil {
		t.Fatal(err)
	}
	if file, ok := snapshot.byRel[filepath.ToSlash(rel)]; ok {
		return file.text
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// publicAssetDecoder expands one tracked file into the bounded text members
// both public-data rulesets inspect. scanPublicAsset is the product decoder;
// tests substitute a counting decoder to prove the members are decoded once
// per file, not once per guard.
type publicAssetDecoder func(rel, text string, visit func(member, text string)) error

// publicScanFinding is one redacted finding against a decoded member: the
// archive-member label, the line inside that member and the finding category.
// The matched text itself is never stored or reported.
type publicScanFinding struct {
	member string
	line   int
	kind   string
}

// publicScanFile holds both public-data rulesets' findings for one tracked
// file, plus the asset-decode error both guards report. The release guard
// scans every tracked file, private capture artifacts included; the campaign
// guard skips those files entirely, so they carry no campaign findings.
type publicScanFile struct {
	rel            string
	privateCapture bool
	campaignPath   []string // findings against the file's own path
	release        []publicScanFinding
	campaign       []publicScanFinding
	err            error
}

// scanTrackedFileForPublicData scans one tracked file for both public-data
// rulesets. One decode feeds both rulesets; each member is normalized once
// and dropped after both matchers run, so no expanded payload is retained.
func scanTrackedFileForPublicData(file repoScanFile, names *campaignNameMatch, decode publicAssetDecoder) publicScanFile {
	entry := publicScanFile{rel: file.rel, privateCapture: privateCaptureArtifact(file.rel)}
	if !entry.privateCapture {
		for _, finding := range publicCampaignFindings(names, file.rel, file.rel) {
			entry.campaignPath = append(entry.campaignPath, finding.kind)
		}
	}
	entry.err = decode(file.rel, file.text, func(member, raw string) {
		text := normalizePublicText(raw)
		mailboxText := text
		if member == "" {
			mailboxText = noticeMailboxText(file.rel, raw, text)
		}
		for _, finding := range publicDataFindingsNormalized(file.rel, text, mailboxText) {
			entry.release = append(entry.release, publicScanFinding{member: member, line: finding.line, kind: finding.kind})
		}
		if !entry.privateCapture {
			for _, finding := range publicCampaignFindingsNormalized(names, file.rel, text) {
				entry.campaign = append(entry.campaign, publicScanFinding{member: member, line: finding.line, kind: finding.kind})
			}
		}
	})
	return entry
}

// scanTrackedFilesForPublicData runs both public-data rulesets over one
// decode of every tracked file: each bounded member is decoded once,
// normalized once, and fed to the release and campaign matchers together.
// Decoded members are visited and dropped, never retained.
func scanTrackedFilesForPublicData(files []repoScanFile, names *campaignNameMatch, decode publicAssetDecoder) []publicScanFile {
	scans := make([]publicScanFile, 0, len(files))
	for _, file := range files {
		scans = append(scans, scanTrackedFileForPublicData(file, names, decode))
	}
	return scans
}

// publicScanRulesetInput is one hashed source that pins the public-data
// scan's ruleset version: a repository-relative guard source and its bytes.
type publicScanRulesetInput struct {
	rel  string
	data string
}

// publicScanRulesetVersion derives the record store's ruleset version from
// the bytes that decide what the public-data scan reports: the guard
// package's own Go sources, where the release rules, the campaign rules
// and name tables, the normalizers and the asset decoder all live, plus
// the Go toolchain running them. A rule, matcher, normalizer, table or
// decoder edit therefore moves the version, so stored records cannot
// suppress the edited ruleset's findings; a manual constant left the
// same hole whenever someone forgot to bump it. Sources are hashed in
// path order, so the version is stable across runs and checkouts while
// input order cannot flap the store cold.
func publicScanRulesetVersion(inputs []publicScanRulesetInput, goVersion string) string {
	ordered := slices.Clone(inputs)
	slices.SortFunc(ordered, func(left, right publicScanRulesetInput) int {
		return strings.Compare(left.rel, right.rel)
	})
	digest := sha256.New()
	for _, input := range ordered {
		_, _ = fmt.Fprintf(digest, "%s\x00%d\x00", input.rel, len(input.data))
		_, _ = io.WriteString(digest, input.data)
	}
	_, _ = io.WriteString(digest, goVersion)
	return hex.EncodeToString(digest.Sum(nil))
}

// publicScanRulesetInputs reads the hashed sources from the repository
// checkout at test time: every Go file of this guard package in its own
// bytes, rules, matchers, normalizers, tables and the product asset
// decoder included, plus the running Go toolchain. An unavailable guard
// package fails the run instead of deriving a version that cannot see
// the rules it guards with. Tests swap this seam to pin synthetic
// inputs.
var publicScanRulesetInputs = func() ([]publicScanRulesetInput, string) {
	dir := filepath.Join(canonicalRepoRoot, "internal", "repoguard")
	entries, err := os.ReadDir(dir)
	if err != nil {
		panic("repoguard package sources unavailable: " + err.Error())
	}
	var inputs []publicScanRulesetInput
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			panic("repoguard package source unreadable: " + err.Error())
		}
		inputs = append(inputs, publicScanRulesetInput{rel: "internal/repoguard/" + entry.Name(), data: string(data)})
	}
	if len(inputs) == 0 {
		panic("repoguard package has no Go sources to version")
	}
	return inputs, runtime.Version()
}

// currentPublicScanRulesetVersion derives the ruleset version the canonical
// scan keys its records on.
func currentPublicScanRulesetVersion() string {
	inputs, goVersion := publicScanRulesetInputs()
	return publicScanRulesetVersion(inputs, goVersion)
}

// scanTrackedFilesForPublicDataCached scans every tracked file whose
// (ruleset version, path, blob) has no stored record and reuses the stored
// records for the rest, so unchanged files are not rescanned across runs.
// Files without records are scanned on a bounded worker pool; each worker
// owns a campaign matcher clone, so the shared name tables are read-only to
// the pool and no lock sits on the scan's hot path.
func scanTrackedFilesForPublicDataCached(files []repoScanFile, names *campaignNameMatch, decode publicAssetDecoder, cache *publicScanBlobCache, workers int) []publicScanFile {
	scans := make([]publicScanFile, len(files))
	keys := make([]string, len(files))
	pending := make([]int, 0, len(files))
	for index, file := range files {
		key := publicScanCacheKey(cache.version, file.rel, gitBlobHash(file.text))
		cache.live[key] = true
		if record, ok := cache.records[key]; ok {
			scans[index] = publicScanFileFromRecord(file.rel, record)
			continue
		}
		keys[index] = key
		pending = append(pending, index)
	}
	if len(pending) == 0 {
		return scans
	}
	if workers > len(pending) {
		workers = len(pending)
	}
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int, len(pending))
	for _, index := range pending {
		jobs <- index
	}
	close(jobs)
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			workerNames := names.clone()
			for index := range jobs {
				scans[index] = scanTrackedFileForPublicData(files[index], workerNames, decode)
			}
		}()
	}
	group.Wait()
	// Records land after the pool drains: every scan slot is written by one
	// worker only, and the shared map is touched from this goroutine alone.
	for _, index := range pending {
		cache.records[keys[index]] = publicScanFileRecord(scans[index])
	}
	return scans
}

// publicScanFindingRecord is the stored form of one redacted finding: the
// archive-member label, the line inside that member and the finding category.
// The matched text itself is never stored.
type publicScanFindingRecord struct {
	Member string `json:"member"`
	Line   int    `json:"line"`
	Kind   string `json:"kind"`
}

// publicScanCacheRecord is one tracked file's findings for both public-data
// rulesets. Decode failures are stored too, so a corrupt asset still fails
// its guard on a warm run.
type publicScanCacheRecord struct {
	CampaignPath []string                  `json:"campaignPath,omitempty"`
	Release      []publicScanFindingRecord `json:"release,omitempty"`
	Campaign     []publicScanFindingRecord `json:"campaign,omitempty"`
	Err          string                    `json:"err,omitempty"`
}

// publicScanBlobCache holds one ruleset version's per-blob records, keyed
// by path and blob hash so unchanged files are not rescanned across runs.
type publicScanBlobCache struct {
	version string
	dir     string
	path    string
	records map[string]publicScanCacheRecord
	live    map[string]bool
}

// loadPublicScanBlobCache reads one ruleset version's stored records. A
// missing or corrupt store starts empty, so a run falls back to scanning
// every file again.
func loadPublicScanBlobCache(dir, version string) *publicScanBlobCache {
	cache := &publicScanBlobCache{version: version, dir: dir, records: map[string]publicScanCacheRecord{}, live: map[string]bool{}}
	if dir == "" {
		return cache
	}
	cache.path = filepath.Join(dir, fmt.Sprintf("repoguard-public-scan-v%s.json", version))
	data, err := os.ReadFile(cache.path)
	if err != nil {
		return cache
	}
	var records map[string]publicScanCacheRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return cache
	}
	if records != nil {
		cache.records = records
	}
	return cache
}

// save stores the version's records for the next run: only the files this
// run scanned are kept, so records for deleted files do not accumulate, and
// the write lands through one atomic rename so a concurrent reader never
// sees a partial store. Failures are ignored: the records are an
// optimization, and a run that cannot store them scans in full next time.
func (cache *publicScanBlobCache) save() {
	if cache.path == "" {
		return
	}
	records := make(map[string]publicScanCacheRecord, len(cache.live))
	for key := range cache.live {
		if record, ok := cache.records[key]; ok {
			records[key] = record
		}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(cache.path), 0o755); err != nil {
		return
	}
	temp, err := os.CreateTemp(filepath.Dir(cache.path), ".repoguard-public-scan-*")
	if err != nil {
		return
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil || temp.Close() != nil {
		os.Remove(tempName)
		return
	}
	if err := os.Rename(tempName, cache.path); err != nil {
		os.Remove(tempName)
		return
	}
	// One version's store is authoritative; a bump retires the old file
	// instead of leaving it to grow stale in the cache directory.
	if stale, err := filepath.Glob(filepath.Join(cache.dir, "repoguard-public-scan-v*.json")); err == nil {
		for _, path := range stale {
			if path != cache.path {
				os.Remove(path)
			}
		}
	}
}

// publicScanCacheKey identifies one tracked file's records: the ruleset
// version, the tracked path and the git blob hash of the file's content.
// Both rulesets read the path, and the blob hash fixes the content, so a
// ruleset change or a content change can never reuse stored records.
func publicScanCacheKey(version, rel, blob string) string {
	return version + "\x00" + rel + "\x00" + blob
}

// gitBlobHash returns the git blob hash of data: SHA-1 over git's blob header
// and payload. Unchanged content keeps its hash across runs and checkouts,
// and changed content hashes differently, which is what keys the records.
func gitBlobHash(data string) string {
	digest := sha1.New()
	_, _ = fmt.Fprintf(digest, "blob %d\x00", len(data))
	_, _ = io.WriteString(digest, data)
	return hex.EncodeToString(digest.Sum(nil))
}

// publicScanFileRecord stores one file's scan for the next run.
func publicScanFileRecord(scan publicScanFile) publicScanCacheRecord {
	var record publicScanCacheRecord
	record.CampaignPath = append([]string(nil), scan.campaignPath...)
	for _, finding := range scan.release {
		record.Release = append(record.Release, publicScanFindingRecord{Member: finding.member, Line: finding.line, Kind: finding.kind})
	}
	for _, finding := range scan.campaign {
		record.Campaign = append(record.Campaign, publicScanFindingRecord{Member: finding.member, Line: finding.line, Kind: finding.kind})
	}
	if scan.err != nil {
		record.Err = scan.err.Error()
	}
	return record
}

// publicScanFileFromRecord rebuilds one file's scan from stored records. The
// private-capture flag follows the path alone, so it is recomputed here.
func publicScanFileFromRecord(rel string, record publicScanCacheRecord) publicScanFile {
	scan := publicScanFile{
		rel:            rel,
		privateCapture: privateCaptureArtifact(rel),
		campaignPath:   append([]string(nil), record.CampaignPath...),
	}
	for _, finding := range record.Release {
		scan.release = append(scan.release, publicScanFinding{member: finding.Member, line: finding.Line, kind: finding.Kind})
	}
	for _, finding := range record.Campaign {
		scan.campaign = append(scan.campaign, publicScanFinding{member: finding.Member, line: finding.Line, kind: finding.Kind})
	}
	if record.Err != "" {
		scan.err = errors.New(record.Err)
	}
	return scan
}

// Use the effective Go build cache for every gate, including checkouts
// configured with go env -w. A test process inherits the caller's environment,
// which need not contain the GOCACHE the go command actually used.
func publicScanCacheDir() string {
	dir := os.Getenv("GOCACHE")
	if dir == "" {
		// Reading Go's local settings must not start a toolchain download.
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "env", "GOCACHE")
		cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local")
		cmd.WaitDelay = 100 * time.Millisecond
		out, err := cmd.Output()
		if err == nil {
			dir = strings.TrimSuffix(string(out), "\n")
		} else {
			// A standalone guard can outlive its build toolchain and
			// still reuse records under Go's platform default.
			base, err := os.UserCacheDir()
			if err != nil {
				return ""
			}
			dir = filepath.Join(base, "go-build")
		}
	}
	if !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "glade-repoguard")
}

// publicScanWorkerBound caps the scan pool: workers follow GOMAXPROCS so the
// guard stays a fair neighbor on shared CI runners, and never exceed eight so
// a generous core count cannot balloon transient member memory.
func publicScanWorkerBound() int {
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers < 1 {
		workers = 1
	}
	return workers
}

// canonicalPublicDataScan scans the canonical tracked-file snapshot once for
// both public-data guards, extending the snapshot cache the text guards
// already share, and stores each file's findings under its git blob hash so
// the next run scans only what changed. The release guard reads every scan
// entry; the campaign guard skips the private capture files the release guard
// reports.
var canonicalPublicDataScan = repoScanCache[[]publicScanFile]{build: func() ([]publicScanFile, error) {
	snapshot, err := canonicalRepoScan.snapshot()
	if err != nil {
		return nil, err
	}
	cache := loadPublicScanBlobCache(publicScanCacheDir(), currentPublicScanRulesetVersion())
	scans := scanTrackedFilesForPublicDataCached(snapshot.files, campaignNameMatcher(campaignNameTable), scanPublicAsset, cache, publicScanWorkerBound())
	cache.save()
	return scans, nil
}}

func publicDataScanFiles(t *testing.T) []publicScanFile {
	t.Helper()
	files, err := canonicalPublicDataScan.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// structuralRepoFileScan holds the structural repository guards' findings for
// one working-tree Go file. The cookie-sink review scans every non-test Go
// file in the tree; the record-write funnel scans the non-test Go files
// under internal/ and cmd/ outside testdata, so recordScanned marks the
// files whose parse errors fail the funnel.
type structuralRepoFileScan struct {
	rel           string
	parseErr      error
	cookieUses    []string
	cookieSink    *cookieSinkFileScan
	recordScanned bool
	recordWrites  []string
}

// parseRepoGoFileForStructuralGuards parses one working-tree Go file for the
// structural repository guards. Both guards inspect statements and
// expressions only, so the shared parse skips object resolution; the browser
// warmup guard, which reads Ident.Obj, keeps its own resolved parses.
func parseRepoGoFileForStructuralGuards(positions *token.FileSet, path string) (*ast.File, error) {
	return parser.ParseFile(positions, path, nil, parser.SkipObjectResolution)
}

// scanWorkingTreeGoFiles walks the working tree once for the structural
// repository guards and parses each in-scope Go file through parse. The walk
// itself skips only .git and node_modules; every other directory the guards'
// walks skipped is decided per file by their scope rules.
func scanWorkingTreeGoFiles(root string, parse func(positions *token.FileSet, path string) (*ast.File, error)) ([]structuralRepoFileScan, error) {
	positions := token.NewFileSet()
	var scans []structuralRepoFileScan
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			// Neither structural guard reads repository history or vendored
			// dependencies; each guard's own scope rule handles every other
			// skipped directory per file.
			switch entry.Name() {
			case ".git", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		cookieScope := cookieSinkScope(rel)
		recordScope := recordFunnelScope(rel)
		if !cookieScope && !recordScope {
			return nil
		}
		scan := structuralRepoFileScan{rel: rel, recordScanned: recordScope}
		// One parse feeds both guards: the cookie-sink review inspects every
		// use in its scope, and the record-write funnel inspects the files in
		// its own scope from the same syntax tree.
		file, parseErr := parse(positions, path)
		scan.parseErr = parseErr
		if file != nil {
			if cookieScope {
				scan.cookieUses, scan.cookieSink = cookieSinkScanFile(rel, file)
			}
			if recordScope {
				for _, finding := range scanRecordWrites(positions, file) {
					if recordsOwnerAllowed(rel, finding.recv) {
						continue
					}
					scan.recordWrites = append(scan.recordWrites, fmt.Sprintf("%d: %s", finding.line, finding.what))
				}
			}
		}
		scans = append(scans, scan)
		return nil
	})
	return scans, err
}

// canonicalStructuralScan parses the canonical working tree's in-scope Go
// files once for the structural guards, cached like the tracked-file
// snapshot. Planted fixtures call scanWorkingTreeGoFiles directly, so their
// temporary roots stay uncached and successive edits remain observable.
var canonicalStructuralScan = repoScanCache[[]structuralRepoFileScan]{build: func() ([]structuralRepoFileScan, error) {
	return scanWorkingTreeGoFiles(canonicalRepoRoot, parseRepoGoFileForStructuralGuards)
}}

func structuralScanFiles(t *testing.T) []structuralRepoFileScan {
	t.Helper()
	files, err := canonicalStructuralScan.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func isHumanFacingExampleSurface(rel string) bool {
	return rel == "README.md" ||
		rel == "AGENTS.md" ||
		rel == "internal/cliui/help.go" ||
		rel == "internal/playground/examples.go" ||
		strings.HasPrefix(rel, "docs/") ||
		strings.HasPrefix(rel, "site/docs-src/")
}

func genericExampleNameTerms() []string {
	return []string{
		"example-project",
		"help-fixture",
		"my-project",
		"my-glade-org",
		"local-org.sqlite",
		"account-service",
		"AccountService",
		"InvoiceService",
		"BillingService",
	}
}

func allowsCorpusTerms(rel string) bool {
	return false
}

// Guarded corpus terms and private org aliases are kept only as digests,
// like privateNameTable: each row is the term's length in bytes,
// privateNameFingerprint of the lower-case term, and the hex SHA-256 of
// privateNameSalt and that term. Terms are lower-case ASCII letters, with
// hyphens and dots.

// guardedCorpusTermTable lists terms that runtime Go code must not contain
// anywhere, as a substring of strings.ToLower of the file.
var guardedCorpusTermTable = []guardedNameRow{
	{16, 0x097d, "fbee210d153db69427cecb1775d4f08b6aeeccdcb081590b8920879e228ce804"},
	{4, 0xd233, "69fdb8576aecd954585dd28aaa7a6002bb02d41a81b30bbba7e245541e228872"},
	{11, 0x0c5a, "555158bcc58b91ee92c87346a60575fac3c14287068995881a57ebcf6b0ed9ab"},
	{7, 0xc9bb, "f58ebba1ad45c628dc5ef48064a3f2ed210c93851521d1a4e03e33e6df402f0c"},
	{7, 0xc021, "961e13803a735bb30ac93db55dd9aa8119a3cdee3d3905b65929d62696cb9170"},
	{14, 0x7919, "320aeeb9ce1aac0f03f1c322742018962540201d8866f35f46333c5f58e33191"},
	{12, 0xef72, "d89f3e022e8d39e9149a32116c6156c83c02044fb8ee8745f737631df70dad43"},
	{5, 0x0245, "050e004664fc55b9535ef8075b994284d76e4bdeac03291bfa1b79d0e6fb6e45"},
	{9, 0x2734, "bde8ba5988b6190b86a802c65563b00167afe93e57f8b204a9b0a1e20eb029f8"},
	{7, 0xd3a1, "9cdd22c3674f3c34be677585538b1053c04cfae01a74ef53bc84fa82fe9adb83"},
	{12, 0x5557, "fdcdb98d12f8cf4088d64fbd5854502ca16aa59cbe9c0e5a59f761241dd8e0f1"},
	{12, 0x6585, "2ba0afdefeeb7d11b4524904ccb3aef9a7d3d986e82ceaf86a33f192a582ef09"},
	{9, 0x389b, "5a234ffeaae9440d7f11d6981fb597b13ba461877d2d4476c66ee807e41f49c4"},
	{7, 0x6b5e, "b5219cb2447bc432a94b7e7fe871bff22cdbe5b070d74cbe5a8f998540c8a1ef"},
}

// guardedOrgAliasTable lists org aliases that human-facing docs must not use
// as words: (?i)\bALIAS\b, tried in table order at the leftmost position.
var guardedOrgAliasTable = []guardedNameRow{
	{2, 0x0f3a, "9cfd1f2d31418a841032bc365dcfb243a351fb245a35854cdfc1b423520eecb6"},
	{2, 0x0b20, "4d9e36fd0f435f23d8776707aaa26902d232cd223bfc20770c94bf78c6a59555"},
	{4, 0x4505, "5d0e4b276f06f6f8b64bee1bd49161de0ec984c624809f9df9322236cf18377d"},
	{7, 0xc9bb, "f58ebba1ad45c628dc5ef48064a3f2ed210c93851521d1a4e03e33e6df402f0c"},
}

type guardedNameRow struct {
	length      int
	fingerprint uint16
	digest      string
}

type guardedName struct {
	label       string
	length      int
	fingerprint uint16
	digest      [sha256.Size]byte
}

var (
	guardedCorpusTerms = buildGuardedNames("corpus-term", guardedCorpusTermTable)
	guardedOrgAliases  = buildGuardedNames("org-alias", guardedOrgAliasTable)
)

func buildGuardedNames(prefix string, rows []guardedNameRow) []guardedName {
	names := make([]guardedName, len(rows))
	for index, row := range rows {
		digest, err := hex.DecodeString(row.digest)
		if err != nil || len(digest) != sha256.Size || row.length <= 0 {
			panic(fmt.Sprintf("%s table row %d is malformed", prefix, index+1))
		}
		names[index] = guardedName{
			label:       fmt.Sprintf("%s-%02d", prefix, index+1),
			length:      row.length,
			fingerprint: row.fingerprint,
		}
		copy(names[index].digest[:], digest)
	}
	return names
}

// guardedNameFor returns a one-row guarded name set for name; tests use it
// to plant dummy names.
func guardedNameFor(label, name string) guardedName {
	return guardedName{
		label:       label,
		length:      len(name),
		fingerprint: privateNameFingerprint([]byte(name)),
		digest:      privateNameSum([]byte(name)),
	}
}

func (name *guardedName) is(span []byte, prefilter bool) bool {
	if len(span) != name.length || (prefilter && privateNameFingerprint(span) != name.fingerprint) {
		return false
	}
	return privateNameSum(span) == name.digest
}

func guardedTermByte(c byte) bool {
	return privateLetter(c) || c == '-' || c == '.'
}

// matchGuardedCorpusTerms reports, for each term, whether strings.ToLower(text)
// contains it. Every span of term bytes up to the longest term is a
// candidate; with prefilter set, the fingerprint rejects most candidates
// before their SHA-256 is computed.
func matchGuardedCorpusTerms(terms []guardedName, text string, prefilter bool) []bool {
	matched := make([]bool, len(terms))
	longest := 0
	for _, term := range terms {
		longest = max(longest, term.length)
	}
	byLength := make([][]int, longest+1)
	for index, term := range terms {
		byLength[term.length] = append(byLength[term.length], index)
	}
	lower := strings.ToLower(text)
	for start := 0; start < len(lower); start++ {
		if !guardedTermByte(lower[start]) {
			continue
		}
		h := privateFNVOffset
		for end := start; end < len(lower) && end-start < longest && guardedTermByte(lower[end]); end++ {
			h = privateFNVStep(h, lower[end])
			candidates := byLength[end-start+1]
			if len(candidates) == 0 {
				continue
			}
			fingerprint := privateFNVFold(h)
			for _, index := range candidates {
				term := &terms[index]
				if matched[index] || (prefilter && term.fingerprint != fingerprint) {
					continue
				}
				if privateNameSum([]byte(lower[start:end+1])) == term.digest {
					matched[index] = true
				}
			}
		}
	}
	return matched
}

// guardedAliasMatch is the leftmost match of (?i)\b(?:ALIAS|...)\b in text:
// the alias index and the byte span of the match, or index -1.
type guardedAliasMatch struct {
	index, start, end int
}

// findGuardedOrgAlias returns the match that the regexp
// (?i)\b(?:ALIAS1|ALIAS2|...)\b would find first: the leftmost start, and
// at that start the first alias in table order. Runes fold as (?i) folds
// them, and \b treats only ASCII word characters as word runes, so a
// folded non-ASCII rune such as U+212A can sit on either side of \b.
func findGuardedOrgAlias(aliases []guardedName, text string, prefilter bool) guardedAliasMatch {
	runes := privateNameRunes(text)
	offsets := []int(nil)
	if len(runes) != len(text) {
		offsets = make([]int, 0, len(runes)+1)
		for offset := range text {
			offsets = append(offsets, offset)
		}
	}
	offsets = append(offsets, len(text))
	byteOffset := func(index int) int {
		if len(offsets) == 1 {
			return index
		}
		return offsets[index]
	}
	// boundary is \b before rune index: exactly one neighbour is a word rune.
	boundary := func(index int) bool {
		before := index > 0 && privateRuneWord[runes[index-1]]
		after := index < len(runes) && privateRuneWord[runes[index]]
		return before != after
	}
	var span [64]byte
	for start := 0; start < len(runes); start++ {
		if !boundary(start) {
			continue
		}
		for index := range aliases {
			alias := &aliases[index]
			end := start + alias.length
			if end > len(runes) || alias.length > len(span) || !boundary(end) {
				continue
			}
			name := span[:alias.length]
			for offset := range name {
				name[offset] = privateRuneFold[runes[start+offset]]
			}
			if alias.is(name, prefilter) {
				return guardedAliasMatch{index: index, start: byteOffset(start), end: byteOffset(end)}
			}
		}
	}
	return guardedAliasMatch{index: -1}
}

type privatePackageReporter interface {
	Helper()
	Errorf(string, ...any)
}

func checkPrivateExamplePackageText(t privatePackageReporter, rel, text string) {
	t.Helper()
	checkPrivateNameText(t, privateExamplePackagePatternSet, rel, text)
}

func checkPrivateNameText(t privatePackageReporter, patterns []privatePackagePattern, rel, text string) {
	t.Helper()
	for index, matched := range matchPrivateNames(patterns, text, true) {
		if matched {
			t.Errorf("%s contains private example package marker %q", rel, patterns[index].label)
		}
	}
}

func privateExamplePackageFinding(text string) string {
	return privateNameFinding(privateExamplePackagePatternSet, text)
}

func privateNameFinding(patterns []privatePackagePattern, text string) string {
	for index, matched := range matchPrivateNames(patterns, text, true) {
		if matched {
			return patterns[index].label
		}
	}
	return ""
}

var privateExamplePackagePatternSet = buildPrivateExamplePackagePatterns()

func privateExamplePackagePatterns() []privatePackagePattern {
	return append([]privatePackagePattern(nil), privateExamplePackagePatternSet...)
}

// Private example names are kept only as salted SHA-256 digests of their
// lower-case form, so this guard finds them without spelling them out. A
// pattern's kind fixes the syntax around its name; matchPrivateNames finds the
// spans of a text that the kind allows and compares their digests.
const privateNameSalt = "glade repoguard private name v1\x00"

type privateNameKind uint8

const (
	// privateNameHyphenated is (?i)NAME anywhere; NAME is letters joined by
	// single hyphens.
	privateNameHyphenated privateNameKind = iota
	// privateNameWord is (?i)\bNAME\b.
	privateNameWord
	// privateNameWordPrefix is (?i)\bNAME[[:alnum:]_]*\b.
	privateNameWordPrefix
	// privateNamePackage is (?i)\bNAME(?:__|\b|\.).
	privateNamePackage
	// privateNameProduct is (?i)\bNAME\b|NAME__|NAME[:/-]|\bNAME[A-Z_].
	privateNameProduct
	// privateNameNamespace is NAME, written in upper case, as a namespace:
	// (?i:\bNAME__|\bzNAME__|namespace"\s*:\s*"NAME"|Namespace:\s*"NAME"|
	// Namespace\s*=\s*"NAME"|SetCurrentNamespace\("NAME"\)|Type\.forName\('NAME')
	// or the case-sensitive \bNAME\.[A-Za-z].
	privateNameNamespace
	// privateNamePhrase is (?i)\bNAME\b; NAME is letters separated by spaces.
	privateNamePhrase
)

// privateNameTable lists the guarded names in finding order: the kind, the
// name's length in runes, privateNameFingerprint of the lower-case name (a
// cheap prefilter), and the hex SHA-256 of privateNameSalt and that name.
// Names are ASCII letters, with hyphens for privateNameHyphenated and
// spaces for privateNamePhrase.
var privateNameTable = []struct {
	kind        privateNameKind
	length      int
	fingerprint uint16
	digest      string
}{
	{privateNameHyphenated, 22, 0xa826, "efbeaaec446d00569c25d1f611cb6a9b8523e34f6dff0527e07d1d71792d13da"},
	{privateNameHyphenated, 25, 0xee64, "d740ea594fcda17f1c029e873c3ddad6f430626866089dcc7b1fead392f903f4"},
	{privateNameHyphenated, 18, 0x8e86, "a4fbdfbe205df67091c6a474b71d0f86b6c6c2e61fc36d036c6f24476cee73c3"},
	{privateNameHyphenated, 18, 0xf977, "55786f086c337ee2e2fcabc7ea2ebff2f06ad00e0cd5bd04bb41de5f0f35c0ab"},
	{privateNameHyphenated, 21, 0xd914, "b9400938d1ef900ef637125fde04a4350007f64a3430bd1159b390dba72149f2"},
	{privateNameHyphenated, 19, 0x7e04, "61c31d07aeab74d1a63af83db788aea64c35e24ecd1391be66a15559d1707feb"},
	{privateNameHyphenated, 21, 0x41d4, "3e051b48b277ebe78922fd4036e9391716886ee9a5ed58b822f205df434ad825"},
	{privateNameHyphenated, 21, 0xde2e, "e1d94ad5a58426fb87da4633109865af4815ac8ee4b85f8307b46a1997b8e974"},
	{privateNameHyphenated, 19, 0x49be, "976ae88a565535a1321b57f3dc5b513b4ad328622ffe9830d4d51541f4f84067"},
	{privateNamePackage, 4, 0x405e, "d6f4cf24eb84ac8f7d7e6d6a4f3182b3704a23ed8b57856ffa05a43da305e1d2"},
	{privateNameNamespace, 2, 0x0f3a, "9cfd1f2d31418a841032bc365dcfb243a351fb245a35854cdfc1b423520eecb6"},
	{privateNameProduct, 10, 0xf109, "b65da6f09c152e8f69bca11c2ab2d15308c064af16048bfaaef98cec6137af5d"},
	{privateNameWordPrefix, 6, 0x0948, "da68d32409c8384360ce2f00685673e58aa946de54b892c62d5082c60a4d4c28"},
	{privateNameWord, 9, 0x6581, "805cef92237b3652b373adf53c284dd57a7ea51fed398a3cb8527632e8f2ea7f"},
	{privateNameHyphenated, 7, 0xc9bb, "f58ebba1ad45c628dc5ef48064a3f2ed210c93851521d1a4e03e33e6df402f0c"},
	{privateNameWordPrefix, 13, 0x4c09, "1cbeb634e4e8c9d1874a40e4ff083347909dfdff62294ff97b7fd6ff6ff6416c"},
	{privateNameWordPrefix, 22, 0xa9a7, "483719d7ce249d9a8a92f0d356d02583023c13589085e11517cf5ea8ff57a10a"},
	{privateNameWordPrefix, 11, 0x36aa, "8ab70b2b4c792a336e785c569cbae2bfa5d19adab2913ca68dd8e282621145ce"},
	{privateNameWordPrefix, 10, 0x2ea4, "2f915681f283abe9cd72a23519503a49549cf4ee751c025e21cb416dbfa6d4ce"},
	{privateNameWordPrefix, 13, 0x48b5, "738f947092646c23753821093b0a711ea47ee27ae49d5971921e0fc75cfa08dc"},
	{privateNameWordPrefix, 16, 0x6dc9, "308f1ecef2ee1fb50883c7959fbb1660ecee86142308e1416b5955486ab29903"},
	{privateNameWordPrefix, 24, 0xb497, "8e78b1c099d33b82380e7ac37750710e416b4a0a7df3b159261db78488eda5e7"},
	{privateNamePhrase, 15, 0x88a4, "dd538701916e4588093d6b1ac427561ad5250bc03ef812cb0940f99c66526414"},
	{privateNamePhrase, 30, 0x1011, "0063f9509f624b3f44c98edf0ec395238beaf73b2517d11b45486e151f46bcc7"},
}

type privatePackagePattern struct {
	label       string
	kind        privateNameKind
	length      int
	fingerprint uint16
	digest      [sha256.Size]byte
}

func buildPrivateExamplePackagePatterns() []privatePackagePattern {
	patterns := make([]privatePackagePattern, len(privateNameTable))
	for index, row := range privateNameTable {
		digest, err := hex.DecodeString(row.digest)
		if err != nil || len(digest) != sha256.Size || row.length <= 0 {
			panic(fmt.Sprintf("private name table row %d is malformed", index+1))
		}
		patterns[index] = privatePackagePattern{
			label:       fmt.Sprintf("private-pattern-%02d", index+1),
			kind:        row.kind,
			length:      row.length,
			fingerprint: row.fingerprint,
		}
		copy(patterns[index].digest[:], digest)
	}
	return patterns
}

// matches reports whether text contains the pattern's name.
func (pattern privatePackagePattern) matches(text string) bool {
	return matchPrivateNames([]privatePackagePattern{pattern}, text, true)[0]
}

func privateNameSum(name []byte) [sha256.Size]byte {
	var buffer [96]byte
	return sha256.Sum256(append(append(buffer[:0], privateNameSalt...), name...))
}

const (
	privateFNVOffset uint32 = 2166136261
	privateFNVPrime  uint32 = 16777619
)

// privateNameFingerprint is FNV-1a over the lower-case name, folded to 16 bits.
func privateNameFingerprint(name []byte) uint16 {
	h := privateFNVOffset
	for _, c := range name {
		h = privateFNVStep(h, c)
	}
	return privateFNVFold(h)
}

func privateFNVStep(h uint32, c byte) uint32 {
	return (h ^ uint32(c)) * privateFNVPrime
}

func privateFNVFold(h uint32) uint16 {
	return uint16(h ^ h>>16)
}

// A scanned text keeps one byte per rune: the rune when ASCII, or one of these.
const (
	privateRuneOther  = 0x80
	privateRuneKelvin = 0x81 // U+212A KELVIN SIGN, which (?i) matches with k
	privateRuneLongS  = 0x82 // U+017F LATIN SMALL LETTER LONG S, which (?i) matches with s
)

// privateRuneFold maps a scanned byte to the lower-case letter that (?i)
// matches it with, or to itself. privateRuneWord marks the bytes that \b
// treats as word characters.
var privateRuneFold, privateRuneWord = buildPrivateRuneTables()

func buildPrivateRuneTables() (fold [256]byte, word [256]bool) {
	for c := range fold {
		fold[c] = byte(c)
		word[c] = c < utf8.RuneSelf && syntax.IsWordChar(rune(c))
	}
	for c := 'A'; c <= 'Z'; c++ {
		fold[c] = byte(c - 'A' + 'a')
	}
	fold[privateRuneKelvin], fold[privateRuneLongS] = 'k', 's'
	return fold, word
}

func privateRuneByte(r rune) byte {
	switch {
	case r < utf8.RuneSelf:
		return byte(r)
	case r == '\u212a':
		return privateRuneKelvin
	case r == '\u017f':
		return privateRuneLongS
	}
	return privateRuneOther
}

// privateNameRunes returns text with each rune replaced by privateRuneByte.
func privateNameRunes(text string) string {
	for index := 0; index < len(text); index++ {
		if text[index] >= utf8.RuneSelf {
			runes := make([]byte, 0, len(text))
			for _, r := range text {
				runes = append(runes, privateRuneByte(r))
			}
			return string(runes)
		}
	}
	return text
}

func privateLetter(c byte) bool {
	return 'a' <= c && c <= 'z'
}

type privateNameScan struct {
	text      string // the scanned text
	runes     string // privateNameRunes(text): rune i is byte i
	patterns  []privatePackagePattern
	prefilter bool // false hashes every candidate span, ignoring fingerprints
	matched   []bool
	contexts  bool   // a letter run spells namespace or forname
	name      []byte // the folded candidate span
}

// matchPrivateNames reports, for each pattern, whether text contains its name
// in the syntax its kind allows. With prefilter set, the 16-bit fingerprint
// rejects most candidate spans before their SHA-256 is computed.
func matchPrivateNames(patterns []privatePackagePattern, text string, prefilter bool) []bool {
	scan := privateNameScan{
		text:      text,
		runes:     privateNameRunes(text),
		patterns:  patterns,
		prefilter: prefilter,
		matched:   make([]bool, len(patterns)),
	}
	namespace := privateNameOrder(patterns, privateNameNamespace)
	scan.scanLetterRuns(
		privateNameOrder(patterns, privateNameWord, privateNameWordPrefix, privateNamePackage, privateNameProduct, privateNameNamespace),
		privateNameOrder(patterns, privateNameProduct),
		namespace)
	scan.scanHyphenatedRuns(privateNameOrder(patterns, privateNameHyphenated))
	scan.scanPhraseSpans(privateNameOrder(patterns, privateNamePhrase))
	if scan.contexts {
		scan.scanNamespaceContexts(namespace)
	}
	return scan.matched
}

// privateNameOrder returns the indexes of the patterns of the given kinds,
// shortest name first.
func privateNameOrder(patterns []privatePackagePattern, kinds ...privateNameKind) []int {
	var order []int
	for index, pattern := range patterns {
		if slices.Contains(kinds, pattern.kind) {
			order = append(order, index)
		}
	}
	sort.SliceStable(order, func(left, right int) bool {
		return patterns[order[left]].length < patterns[order[right]].length
	})
	return order
}

func (scan *privateNameScan) fold(index int) byte {
	return privateRuneFold[scan.raw(index)]
}

// raw returns scanned byte index, or 0 outside the text.
func (scan *privateNameScan) raw(index int) byte {
	if index < 0 || index >= len(scan.runes) {
		return 0
	}
	return scan.runes[index]
}

// boundary reports whether \b holds before rune index.
func (scan *privateNameScan) boundary(index int) bool {
	return privateRuneWord[scan.raw(index-1)] != privateRuneWord[scan.raw(index)]
}

func (scan *privateNameScan) underscores(index int) bool {
	return scan.raw(index) == '_' && scan.raw(index+1) == '_'
}

func (scan *privateNameScan) upper(start, end int) bool {
	for index := start; index < end; index++ {
		if c := scan.raw(index); c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

func (scan *privateNameScan) spanFNV(start, end int) uint32 {
	h := privateFNVOffset
	for index := start; index < end; index++ {
		h = privateFNVStep(h, scan.fold(index))
	}
	return h
}

// spells reports whether the folded span [start, end) contains word.
func (scan *privateNameScan) spells(start, end int, word string) bool {
	for at := start; at+len(word) <= end; at++ {
		index := 0
		for index < len(word) && scan.fold(at+index) == word[index] {
			index++
		}
		if index == len(word) {
			return true
		}
	}
	return false
}

// nameAt reports whether the folded span of the pattern's length at start is
// its name; h is FNV-1a state over that span.
func (scan *privateNameScan) nameAt(pattern *privatePackagePattern, start int, h uint32) bool {
	if scan.prefilter && privateFNVFold(h) != pattern.fingerprint {
		return false
	}
	scan.name = scan.name[:0]
	for index := start; index < start+pattern.length; index++ {
		scan.name = append(scan.name, scan.fold(index))
	}
	return privateNameSum(scan.name) == pattern.digest
}

// scanLetterRuns visits each maximal run of folded letters. Names other than
// hyphenated names and phrases lie inside one run.
func (scan *privateNameScan) scanLetterRuns(wordStart, product, namespace []int) {
	n := len(scan.runes)
	for start := 0; start < n; start++ {
		if !privateLetter(scan.fold(start)) {
			continue
		}
		end := start + 1
		for end < n && privateLetter(scan.fold(end)) {
			end++
		}
		for at := start; at < end; at++ {
			if !scan.boundary(at) {
				continue
			}
			scan.tryNames(at, end, wordStart, true)
			if scan.fold(at) == 'z' {
				scan.afterZ(at+1, end, namespace)
			}
		}
		scan.atRunEnd(start, end, product)
		if len(namespace) > 0 && !scan.contexts {
			scan.contexts = scan.spells(start, end, "namespace") || scan.spells(start, end, "forname")
		}
		start = end
	}
}

// tryNames checks the names in order, shortest first, that start at start
// and end by runEnd. After a word boundary, completes checks the text that
// follows each name.
func (scan *privateNameScan) tryNames(start, runEnd int, order []int, afterBoundary bool) {
	h, end := privateFNVOffset, start
	for _, index := range order {
		pattern := &scan.patterns[index]
		if start+pattern.length > runEnd {
			return
		}
		for ; end < start+pattern.length; end++ {
			h = privateFNVStep(h, scan.fold(end))
		}
		if !scan.matched[index] && (!afterBoundary || scan.completes(pattern, start, end)) && scan.nameAt(pattern, start, h) {
			scan.matched[index] = true
		}
	}
}

// completes reports whether the text after a name that starts at a word
// boundary completes the pattern.
func (scan *privateNameScan) completes(pattern *privatePackagePattern, start, end int) bool {
	next := scan.fold(end)
	switch pattern.kind {
	case privateNameWord:
		return scan.boundary(end)
	case privateNameWordPrefix:
		for ; !scan.boundary(end); end++ {
			if c := scan.fold(end); !privateLetter(c) && (c < '0' || c > '9') && c != '_' {
				return false
			}
		}
		return true
	case privateNamePackage:
		return scan.underscores(end) || scan.boundary(end) || next == '.'
	case privateNameProduct:
		// \bNAME\b, \bNAME[A-Z_] (which covers NAME__), and NAME[:/-].
		return scan.boundary(end) || privateLetter(next) || next == '_' || next == ':' || next == '/' || next == '-'
	case privateNameNamespace:
		after := scan.raw(end + 1)
		return scan.underscores(end) ||
			scan.upper(start, end) && scan.raw(end) == '.' && ('A' <= after && after <= 'Z' || 'a' <= after && after <= 'z')
	}
	return false
}

// afterZ checks \bzNAME__ for namespace names that start at start.
func (scan *privateNameScan) afterZ(start, runEnd int, namespace []int) {
	for _, index := range namespace {
		pattern := &scan.patterns[index]
		end := start + pattern.length
		if !scan.matched[index] && end <= runEnd && scan.underscores(end) && scan.nameAt(pattern, start, scan.spanFNV(start, end)) {
			scan.matched[index] = true
		}
	}
}

// atRunEnd checks NAME__ and NAME[:/-] for product names that end the run,
// which need no word boundary before them.
func (scan *privateNameScan) atRunEnd(runStart, runEnd int, product []int) {
	if next := scan.fold(runEnd); !scan.underscores(runEnd) && next != ':' && next != '/' && next != '-' {
		return
	}
	for _, index := range product {
		pattern := &scan.patterns[index]
		start := runEnd - pattern.length
		if !scan.matched[index] && start >= runStart && scan.nameAt(pattern, start, scan.spanFNV(start, runEnd)) {
			scan.matched[index] = true
		}
	}
}

// scanHyphenatedRuns visits each maximal run of folded letters and hyphens
// that holds a hyphen, and checks each hyphenated name at each letter in it.
func (scan *privateNameScan) scanHyphenatedRuns(order []int) {
	if len(order) == 0 {
		return
	}
	n := len(scan.runes)
	for start := 0; start < n; start++ {
		if c := scan.fold(start); !privateLetter(c) && c != '-' {
			continue
		}
		end, hyphen := start, false
		for ; end < n; end++ {
			c := scan.fold(end)
			if c == '-' {
				hyphen = true
			} else if !privateLetter(c) {
				break
			}
		}
		if hyphen {
			for at := start; at < end; at++ {
				if privateLetter(scan.fold(at)) {
					scan.tryNames(at, end, order, false)
				}
			}
		}
		start = end
	}
}

// scanPhraseSpans checks fixed-length phrases between word boundaries.
// The digest also checks the spaces, so unrelated words cannot match.
func (scan *privateNameScan) scanPhraseSpans(order []int) {
	if len(order) == 0 {
		return
	}
	for start := 0; start < len(scan.runes); start++ {
		if !privateLetter(scan.fold(start)) || !scan.boundary(start) {
			continue
		}
		for _, index := range order {
			pattern := &scan.patterns[index]
			end := start + pattern.length
			if end > len(scan.runes) {
				break
			}
			if !scan.matched[index] && scan.boundary(end) && scan.nameAt(pattern, start, scan.spanFNV(start, end)) {
				scan.matched[index] = true
			}
		}
	}
}

// privateNamespaceOpening validates a candidate starting with one of the
// public context prefixes, without scanning the rest of the file on failure.
var privateNamespaceOpening = regexp.MustCompile(`(?i)^(?:(namespace"\s*:\s*"|Namespace:\s*"|Namespace\s*=\s*")|(SetCurrentNamespace\(")|(Type\.forName\('))`)

func (scan *privateNameScan) scanNamespaceContexts(namespace []int) {
	for offset, r := range scan.text {
		prefix := ""
		switch privateRuneFold[privateRuneByte(r)] {
		case 'n':
			prefix = "namespace"
		case 's':
			prefix = "setcurrentnamespace"
		case 't':
			prefix = "type.forname"
		default:
			continue
		}
		if !privateContextPrefix(scan.text[offset:], prefix) {
			continue
		}
		opening := privateNamespaceOpening.FindStringSubmatchIndex(scan.text[offset:])
		if opening == nil {
			continue
		}
		closing := `"`
		if opening[4] >= 0 {
			closing = `")`
		} else if opening[6] >= 0 {
			closing = `'`
		}
		for _, index := range namespace {
			pattern := &scan.patterns[index]
			if !scan.matched[index] && scan.quotedName(pattern, offset+opening[1], closing) {
				scan.matched[index] = true
			}
		}
	}
}

func privateContextPrefix(text, prefix string) bool {
	for _, want := range prefix {
		r, size := utf8.DecodeRuneInString(text)
		if size == 0 || privateRuneFold[privateRuneByte(r)] != byte(want) {
			return false
		}
		text = text[size:]
	}
	return true
}

// quotedName reports whether the text at byte offset is the pattern's name
// followed by closing.
func (scan *privateNameScan) quotedName(pattern *privatePackagePattern, offset int, closing string) bool {
	scan.name = scan.name[:0]
	h := privateFNVOffset
	for len(scan.name) < pattern.length {
		r, size := utf8.DecodeRuneInString(scan.text[offset:])
		c := privateRuneFold[privateRuneByte(r)]
		if size == 0 || !privateLetter(c) {
			return false
		}
		scan.name = append(scan.name, c)
		h = privateFNVStep(h, c)
		offset += size
	}
	if !strings.HasPrefix(scan.text[offset:], closing) {
		return false
	}
	if scan.prefilter && privateFNVFold(h) != pattern.fingerprint {
		return false
	}
	return privateNameSum(scan.name) == pattern.digest
}

func TestPrivateExamplePackagePatternsReuseDecodedSet(t *testing.T) {
	first := privateExamplePackagePatterns()
	second := privateExamplePackagePatterns()
	if len(first) != 24 {
		t.Fatalf("private example package pattern count = %d, want 24", len(first))
	}
	if !slices.Equal(first, second) || !slices.Equal(first, buildPrivateExamplePackagePatterns()) {
		t.Fatal("private example package patterns differ between calls")
	}

	first[0].label = "mutated"
	if got := privateExamplePackagePatterns()[0].label; got == "mutated" {
		t.Fatal("private example package patterns share the cached slice")
	}
}

func TestPrivateExamplePackageFindingUsesThePatternSet(t *testing.T) {
	if got := privateExamplePackageFinding("public example package reference"); got != "" {
		t.Fatalf("finding for public text = %q, want none", got)
	}
	patterns := privateStandInPatterns()
	if got, want := privateNameFinding(patterns, "see Desk-Kit docs"), patterns[0].label; got != want {
		t.Fatalf("stand-in finding = %q, want %q", got, want)
	}
	if got := privateNameFinding(patterns, "public example package reference"); got != "" {
		t.Fatalf("stand-in finding for public text = %q, want none", got)
	}
}

func TestPrivateExamplePackagePatternChecksAreParallelSafe(t *testing.T) {
	const workers = 32
	patterns := privateStandInPatterns()
	marker := `Object.kits__Thing desk-kit Namespace: "KS"`
	var failures atomic.Int32
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for iteration := 0; iteration < 100; iteration++ {
				matched := matchPrivateNames(patterns, marker, true)
				if !matched[0] || !matched[5] || !matched[7] || privateExamplePackageFinding(marker) != "" {
					failures.Add(1)
				}
			}
		}()
	}
	group.Wait()
	if got := failures.Load(); got != 0 {
		t.Fatalf("parallel private pattern checks failed %d times", got)
	}
}

func TestRepoScanCacheSharesOneSnapshotAndError(t *testing.T) {
	var builds atomic.Int32
	cache := repoScanCache[repoScanSnapshot]{build: func() (repoScanSnapshot, error) {
		builds.Add(1)
		return repoScanSnapshot{files: []repoScanFile{{rel: "one.txt", text: "one"}}}, nil
	}}

	const callers = 32
	var group sync.WaitGroup
	for caller := 0; caller < callers; caller++ {
		group.Add(1)
		go func() {
			defer group.Done()
			snapshot, err := cache.snapshot()
			if err != nil {
				t.Errorf("snapshot: %v", err)
				return
			}
			if len(snapshot.files) != 1 || snapshot.files[0].text != "one" {
				t.Errorf("snapshot = %#v, want one.txt", snapshot)
			}
		}()
	}
	group.Wait()
	if got := builds.Load(); got != 1 {
		t.Fatalf("snapshot builds = %d, want 1", got)
	}
}

func TestRepoScanCacheSharesBuildError(t *testing.T) {
	want := errors.New("inventory unavailable")
	var builds atomic.Int32
	cache := repoScanCache[repoScanSnapshot]{build: func() (repoScanSnapshot, error) {
		builds.Add(1)
		return repoScanSnapshot{}, want
	}}
	for call := 0; call < 2; call++ {
		if _, err := cache.snapshot(); !errors.Is(err, want) {
			t.Fatalf("snapshot error = %v, want %v", err, want)
		}
	}
	if got := builds.Load(); got != 1 {
		t.Fatalf("error snapshot builds = %d, want 1", got)
	}
}

func TestRepoScanCacheReadsEachTrackedBodyOnce(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"one.txt", "two.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var inventories atomic.Int32
	var reads atomic.Int32
	builder := repoScanBuilder{
		inventory: func(string) ([]string, error) {
			inventories.Add(1)
			return []string{"one.txt", "two.txt"}, nil
		},
		stat: os.Stat,
		readFile: func(path string) ([]byte, error) {
			reads.Add(1)
			return os.ReadFile(path)
		},
	}
	cache := repoScanCache[repoScanSnapshot]{build: func() (repoScanSnapshot, error) {
		return builder.scan(root)
	}}
	for call := 0; call < 4; call++ {
		if _, err := cache.snapshot(); err != nil {
			t.Fatal(err)
		}
	}
	if got := inventories.Load(); got != 1 {
		t.Fatalf("inventories = %d, want 1", got)
	}
	if got := reads.Load(); got != 2 {
		t.Fatalf("body reads = %d, want 2", got)
	}
}

func TestRepoScanPreservesTrackedInventoryWithoutReadingDirectories(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "directory"), 0o755); err != nil {
		t.Fatal(err)
	}
	snapshot, err := (repoScanBuilder{
		inventory: func(string) ([]string, error) { return []string{"directory"}, nil },
		stat:      os.Stat,
		readFile:  os.ReadFile,
	}).scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.paths) != 1 || snapshot.paths[0] != "directory" {
		t.Fatalf("tracked paths = %#v, want directory", snapshot.paths)
	}
	if len(snapshot.files) != 0 {
		t.Fatalf("regular files = %#v, want none", snapshot.files)
	}
}

func TestRepoScanDoesNotCacheTemporaryRepositoryRoots(t *testing.T) {
	root := t.TempDir()
	if output, err := exec.Command("git", "init", "--quiet", root).CombinedOutput(); err != nil {
		t.Fatalf("git init temporary repository: %v\n%s", err, output)
	}
	path := filepath.Join(root, "one.txt")
	if err := os.WriteFile(path, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("git", "-C", root, "add", "one.txt").CombinedOutput(); err != nil {
		t.Fatalf("git add temporary repository: %v\n%s", err, output)
	}

	first, err := repoScan(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	second, err := repoScan(root)
	if err != nil {
		t.Fatal(err)
	}
	if first.files[0].text != "first" || second.files[0].text != "second" {
		t.Fatalf("temporary repository scans = %q then %q, want fresh reads", first.files[0].text, second.files[0].text)
	}
}

func TestRepoExistingTrackedPathsSkipsDeletedIndexEntries(t *testing.T) {
	root := t.TempDir()
	if output, err := exec.Command("git", "init", "--quiet", root).CombinedOutput(); err != nil {
		t.Fatalf("git init temporary repository: %v\n%s", err, output)
	}
	path := filepath.Join(root, "deleted.txt")
	if err := os.WriteFile(path, []byte("tracked"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("git", "-C", root, "add", "deleted.txt").CombinedOutput(); err != nil {
		t.Fatalf("git add temporary repository: %v\n%s", err, output)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := repoExistingTrackedPaths(t, root); len(got) != 0 {
		t.Fatalf("existing tracked paths = %#v, want none", got)
	}
	if got := repoCachedFiles(t, root); len(got) != 1 || got[0] != "deleted.txt" {
		t.Fatalf("cached inventory = %#v, want deleted.txt", got)
	}
}
