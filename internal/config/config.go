package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/namespaceremap"
)

var ErrNotFound = errors.New("glade config not found")

type Config struct {
	Project ProjectConfig `json:"project"`
	Org     OrgConfig     `json:"org"`
	Test    TestConfig    `json:"test"`
	// DuplicateRules holds the duplicate-rule settings.
	DuplicateRules DuplicateRulesConfig `json:"duplicateRules"`
}

// DuplicateRulesConfig configures duplicate rules. Standard turns on the
// standard Account, Contact and Lead rules that no project metadata defines.
// StandardSet distinguishes an explicit override from the target scratch org's default.
type DuplicateRulesConfig struct {
	Standard    bool `json:"standard"`
	StandardSet bool `json:"-"`
}

type ProjectConfig struct {
	Root                       string                     `json:"root"`
	PackageDirs                []string                   `json:"packageDirs"`
	ExtraMetadataDirs          []string                   `json:"extraMetadataDirs,omitempty"`
	DefaultNamespace           string                     `json:"defaultNamespace"`
	NamespaceRemaps            []namespaceremap.Rule      `json:"namespaceRemaps,omitempty"`
	Dependencies               []LocalPackageDependency   `json:"dependencies,omitempty"`
	ManagedPackageDependencies []ManagedPackageDependency `json:"managedPackageDependencies,omitempty"`
	DependencyPaths            []string                   `json:"dependencyPaths,omitempty"`
	// SiblingDependencyScan opts in to resolving declared SFDX package
	// dependencies from sibling project directories that sit beside the
	// project. Off by default so a project compiles the same standalone and
	// inside a larger checkout.
	SiblingDependencyScan bool `json:"siblingDependencyScan,omitempty"`
	// ExternalNamespaces declares installed packages whose source Glade does
	// not have. Each namespace stays open: its types compile in every position
	// and no dependency_missing diagnostic is reported (ruling 49(1)).
	ExternalNamespaces   []string      `json:"externalNamespaces,omitempty"`
	PackageShims         []PackageShim `json:"packageShims,omitempty"`
	SchemaSnapshot       string        `json:"schemaSnapshot,omitempty"`
	SchemaSnapshotSHA256 string        `json:"schemaSnapshotSHA256,omitempty"`
}

type ManagedPackageDependency struct {
	Namespace    string `json:"namespace"`
	SourceRoot   string `json:"sourceRoot,omitempty"`
	ArtifactPath string `json:"artifactPath,omitempty"`
	Version      string `json:"version,omitempty"`
}

type PackageShim struct {
	Namespace  string `json:"namespace"`
	SourceRoot string `json:"sourceRoot"`
}

// TestConfig supplies the default test user's environment and permissions.
type TestConfig struct {
	HeapBaselineBytes int `json:"heapBaselineBytes,omitempty"`
	// EventSubscribers retains the ordered catalog for captured Flow/Apex pairs.
	EventSubscribers    []string        `json:"eventSubscribers,omitempty"`
	PermissionSets      []string        `json:"permissionSets,omitempty"`
	PermissionSetGroups []string        `json:"permissionSetGroups,omitempty"`
	User                TestUserConfig  `json:"user,omitzero"`
	Clock               TestClockConfig `json:"clock,omitzero"`
}

type OrgConfig struct {
	Features               []string `json:"features"`
	DomainURL              string   `json:"domainUrl,omitempty"`
	HierarchyAccessObjects []string `json:"hierarchyAccessObjects,omitempty"`

	ProfilePermissionSetLabelsByName bool `json:"profilePermissionSetLabelsByName,omitempty"`
}

// NormalizeOrgDomainURL validates an optional canonical HTTP origin and removes
// its optional trailing slash. Unset remains unset until the VM uses its default.
func NormalizeOrgDomainURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	origin, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid org domain URL %q: %w", raw, err)
	}
	scheme := strings.ToLower(origin.Scheme)
	if (scheme != "http" && scheme != "https") || origin.Hostname() == "" || origin.Opaque != "" || origin.User != nil || origin.RawQuery != "" || origin.ForceQuery || strings.Contains(raw, "#") || (origin.EscapedPath() != "" && origin.EscapedPath() != "/") {
		return "", fmt.Errorf("invalid org domain URL %q: expected an absolute http(s) origin without userinfo, path, query or fragment", raw)
	}
	if strings.HasSuffix(origin.Host, ":") {
		return "", fmt.Errorf("invalid org domain URL %q: empty port", raw)
	}
	if port := origin.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 0 || value > 65535 {
			return "", fmt.Errorf("invalid org domain URL %q: invalid port", raw)
		}
	}
	return scheme + "://" + origin.Host, nil
}

func LoadNearest(start string) (Config, string, error) { return LoadNearestWithInputs(start, nil) }

func LoadNearestWithInputs(start string, v *inputview.View) (Config, string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return Config{}, "", err
	}

	for {
		path := filepath.Join(dir, "glade.yml")
		if _, err := v.Stat(path); err == nil {
			cfg, err := LoadFileWithInputs(path, v)
			return cfg, path, err
		} else if !errors.Is(err, os.ErrNotExist) {
			return Config{}, "", err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return Config{}, "", ErrNotFound
		}
		dir = parent
	}
}

func LoadFile(path string) (Config, error) { return LoadFileWithInputs(path, nil) }

func LoadFileWithInputs(path string, v *inputview.View) (Config, error) {
	data, err := v.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg, err := parseYAMLSubset(string(data))
	if err != nil {
		return Config{}, err
	}
	resolveProjectPaths(&cfg, filepath.Dir(path))
	return cfg, nil
}

func parseYAMLSubset(src string) (Config, error) {
	var cfg Config
	var section string
	var testSection string
	var testSectionIndent int

	lines := strings.Split(src, "\n")
	for lineNo := 0; lineNo < len(lines); lineNo++ {
		raw := lines[lineNo]
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if !strings.HasPrefix(raw, " ") && strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			testSection = ""
			continue
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return Config{}, fmt.Errorf("glade.yml:%d: expected key: value", lineNo+1)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if section == "test" {
			if testSection != "" && leadingSpaces(raw) <= testSectionIndent {
				testSection = ""
			}
			if (key == "user" || key == "clock") && value == "" && testSection == "" {
				testSection, testSectionIndent = key, leadingSpaces(raw)
				continue
			}
		}
		configKey := section + "." + key
		if section == "test" && testSection != "" {
			configKey = "test." + testSection + "." + key
		}

		switch configKey {
		case "test.heapBaselineBytes":
			n, err := strconv.ParseInt(trimScalar(value), 10, 32)
			if err != nil || n < 0 {
				return Config{}, fmt.Errorf("glade.yml:%d: %s: expected a nonnegative byte count", lineNo+1, configKey)
			}
			cfg.Test.HeapBaselineBytes = int(n)
		case "pdf.command":
			if trimScalar(value) != "" {
				return Config{}, fmt.Errorf("glade.yml:%d: pdf.command cannot select an executable from project configuration; set GLADE_PDF_COMMAND in the user environment", lineNo+1)
			}
		case "test.user.timeZone", "test.user.locale", "test.user.language", "test.user.defaultCurrencyIsoCode", "test.clock.start":
			scalar := trimScalar(value)
			if scalar == "" {
				return Config{}, fmt.Errorf("glade.yml:%d: %s: expected a nonempty string", lineNo+1, configKey)
			}
			switch configKey {
			case "test.user.timeZone":
				cfg.Test.User.TimeZone = scalar
			case "test.user.locale":
				cfg.Test.User.Locale = scalar
			case "test.user.language":
				cfg.Test.User.Language = scalar
			case "test.user.defaultCurrencyIsoCode":
				cfg.Test.User.DefaultCurrencyISOCode = scalar
			case "test.clock.start":
				cfg.Test.Clock.Start = scalar
			}
		case "project.root":
			cfg.Project.Root = trimScalar(value)
		case "project.defaultNamespace":
			cfg.Project.DefaultNamespace = trimScalar(value)
		case "project.namespaceRemaps":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			remaps, err := parseNamespaceRemaps(values)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			cfg.Project.NamespaceRemaps = remaps
		case "project.packageDirs", "project.extraMetadataDirs":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			if key == "extraMetadataDirs" {
				for _, path := range values {
					if strings.TrimSpace(path) == "" {
						return Config{}, fmt.Errorf("glade.yml:%d: project.extraMetadataDirs: expected a nonempty directory", lineNo+1)
					}
				}
				cfg.Project.ExtraMetadataDirs = values
			} else {
				cfg.Project.PackageDirs = values
			}
		case "project.dependencyPaths":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			cfg.Project.DependencyPaths = values
		case "project.siblingDependencyScan":
			switch strings.ToLower(trimScalar(value)) {
			case "true":
				cfg.Project.SiblingDependencyScan = true
			case "false":
				cfg.Project.SiblingDependencyScan = false
			default:
				return Config{}, fmt.Errorf("glade.yml:%d: project.siblingDependencyScan: expected true or false", lineNo+1)
			}
		case "project.externalNamespaces":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: project.externalNamespaces: %w", lineNo+1, err)
			}
			namespaces, err := parseExternalNamespaces(values)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: project.externalNamespaces: %w", lineNo+1, err)
			}
			cfg.Project.ExternalNamespaces = namespaces
		case "project.dependencies":
			if value != "" && value != "[]" {
				return Config{}, fmt.Errorf("glade.yml:%d: project.dependencies must be a block list", lineNo+1)
			}
			if value == "[]" {
				cfg.Project.Dependencies = nil
				continue
			}
			entries, nextLine, err := parseLocalPackageDependencyBlock(lines, lineNo+1, leadingSpaces(raw))
			if err != nil {
				return Config{}, err
			}
			deps, err := validateLocalPackageDependencies(entries)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			cfg.Project.Dependencies = deps
			lineNo = nextLine - 1
		case "project.managedPackageDependencies":
			if value == "" {
				entries, nextLine, err := parseManagedPackageDependencyBlock(lines, lineNo+1, leadingSpaces(raw))
				if err != nil {
					return Config{}, err
				}
				deps, err := parseManagedPackageDependencyEntries(entries)
				if err != nil {
					return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
				}
				cfg.Project.ManagedPackageDependencies = deps
				lineNo = nextLine - 1
			} else {
				values, err := parseInlineList(value)
				if err != nil {
					return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
				}
				deps, err := parseManagedPackageDependencies(values)
				if err != nil {
					return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
				}
				cfg.Project.ManagedPackageDependencies = deps
			}
		case "project.packageShims":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			shims, err := parsePackageShims(values)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			cfg.Project.PackageShims = shims
		case "project.schemaSnapshot":
			cfg.Project.SchemaSnapshot = trimScalar(value)
		case "project.schemaSnapshotSHA256":
			cfg.Project.SchemaSnapshotSHA256 = strings.ToLower(trimScalar(value))
		case "org.profilePermissionSetLabels":
			switch trimScalar(value) {
			case "legacy":
				cfg.Org.ProfilePermissionSetLabelsByName = false
			case "name-suffix":
				cfg.Org.ProfilePermissionSetLabelsByName = true
			default:
				return Config{}, fmt.Errorf("glade.yml:%d: org.profilePermissionSetLabels: expected legacy or name-suffix", lineNo+1)
			}
		case "org.domainUrl":
			_, rawValue, _ := strings.Cut(raw, ":")
			domainURL, err := NormalizeOrgDomainURL(trimScalar(stripDomainURLComment(rawValue)))
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: org.domainUrl: %w", lineNo+1, err)
			}
			cfg.Org.DomainURL = domainURL
		case "test.permissionSets", "test.permissionSetGroups", "test.eventSubscribers":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: test.%s: %w", lineNo+1, key, err)
			}
			for _, name := range values {
				if strings.TrimSpace(name) == "" {
					return Config{}, fmt.Errorf("glade.yml:%d: test.%s: expected a nonempty API name", lineNo+1, key)
				}
			}
			switch key {
			case "permissionSets":
				cfg.Test.PermissionSets = values
			case "permissionSetGroups":
				cfg.Test.PermissionSetGroups = values
			case "eventSubscribers":
				cfg.Test.EventSubscribers = values
			}
		case "duplicateRules.standard":
			cfg.DuplicateRules.StandardSet = true
			switch strings.ToLower(trimScalar(value)) {
			case "on", "true":
				cfg.DuplicateRules.Standard = true
			case "off", "false":
				cfg.DuplicateRules.Standard = false
			default:
				return Config{}, fmt.Errorf("glade.yml:%d: duplicateRules.standard: expected on or off", lineNo+1)
			}
		case "org.features":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: %w", lineNo+1, err)
			}
			// Preserve an explicitly empty list: it declares a bare org shape.
			cfg.Org.Features = append([]string{}, values...)
		case "org.hierarchyAccessObjects":
			values, err := parseInlineList(value)
			if err != nil {
				return Config{}, fmt.Errorf("glade.yml:%d: org.hierarchyAccessObjects: %w", lineNo+1, err)
			}
			for _, name := range values {
				if !(len(name) >= 3 && strings.EqualFold(name[len(name)-3:], "__c")) || strings.TrimSpace(name) != name || len(name) <= 3 {
					return Config{}, fmt.Errorf("glade.yml:%d: org.hierarchyAccessObjects: expected custom object API names", lineNo+1)
				}
			}
			cfg.Org.HierarchyAccessObjects = values
		default:
			if section == "test" {
				return Config{}, fmt.Errorf("glade.yml:%d: unsupported config key %q", lineNo+1, configKey)
			}
			return Config{}, fmt.Errorf("glade.yml:%d: unsupported config key %q", lineNo+1, key)
		}
	}
	if (cfg.Project.SchemaSnapshot == "") != (cfg.Project.SchemaSnapshotSHA256 == "") {
		return Config{}, errors.New("project.schemaSnapshot and project.schemaSnapshotSHA256 must be configured together")
	}
	if digest := cfg.Project.SchemaSnapshotSHA256; digest != "" {
		decoded, err := hex.DecodeString(digest)
		if err != nil || len(decoded) != sha256.Size {
			return Config{}, errors.New("project.schemaSnapshotSHA256 must be a 64-character hexadecimal SHA-256 digest")
		}
	}
	if err := ValidateTestEnvironment(cfg.Test); err != nil {
		return Config{}, fmt.Errorf("glade.yml: %w", err)
	}
	return cfg, nil
}

func parseManagedPackageDependencyBlock(lines []string, start, parentIndent int) ([]ManagedPackageDependency, int, error) {
	var entries []ManagedPackageDependency
	current := -1
	for lineNo := start; lineNo < len(lines); lineNo++ {
		raw := lines[lineNo]
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if leadingSpaces(raw) <= parentIndent {
			return entries, lineNo, nil
		}
		if strings.HasPrefix(line, "- ") {
			entries = append(entries, ManagedPackageDependency{})
			current = len(entries) - 1
			line = strings.TrimSpace(strings.TrimPrefix(line, "- "))
			if line == "" {
				continue
			}
		} else if current < 0 {
			return nil, lineNo, fmt.Errorf("glade.yml:%d: expected managed package dependency list item", lineNo+1)
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, lineNo, fmt.Errorf("glade.yml:%d: expected key: value", lineNo+1)
		}
		key = strings.TrimSpace(key)
		value = trimScalar(value)
		switch key {
		case "namespace":
			entries[current].Namespace = value
		case "sourceRoot":
			entries[current].SourceRoot = value
		case "artifactPath":
			entries[current].ArtifactPath = value
		case "version":
			entries[current].Version = value
		default:
			return nil, lineNo, fmt.Errorf("glade.yml:%d: unsupported managed package dependency key %q", lineNo+1, key)
		}
	}
	return entries, len(lines), nil
}

func leadingSpaces(s string) int {
	return len(s) - len(strings.TrimLeft(s, " "))
}

func parseNamespaceRemaps(values []string) ([]namespaceremap.Rule, error) {
	seen := make(map[string]bool)
	rules := make([]namespaceremap.Rule, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if strings.Count(value, ":") != 1 {
			return nil, fmt.Errorf("invalid namespace remap %q: expected source:runtime", value)
		}
		from, to, _ := strings.Cut(value, ":")
		from = strings.TrimSpace(from)
		to = strings.TrimSpace(to)
		if from == "" || to == "" {
			return nil, fmt.Errorf("invalid namespace remap %q: source and runtime namespaces are required", value)
		}
		if strings.EqualFold(from, to) {
			return nil, fmt.Errorf("invalid namespace remap %q: source and runtime namespaces must differ", value)
		}
		fromKey := strings.ToLower(from)
		if seen[fromKey] {
			return nil, fmt.Errorf("duplicate namespace remap source %q", from)
		}
		for _, rule := range rules {
			if strings.EqualFold(rule.From, to) && strings.EqualFold(rule.To, from) {
				return nil, fmt.Errorf("namespace remap cycle between %q and %q", from, to)
			}
		}
		seen[fromKey] = true
		rules = append(rules, namespaceremap.Rule{From: from, To: to})
	}
	return rules, nil
}

func parsePackageShims(values []string) ([]PackageShim, error) {
	seen := make(map[string]bool)
	shims := make([]PackageShim, 0, len(values))
	for _, value := range values {
		namespace, sourceRoot, ok := strings.Cut(strings.TrimSpace(value), ":")
		namespace = strings.TrimSpace(namespace)
		sourceRoot = strings.TrimSpace(sourceRoot)
		if !ok || namespace == "" || sourceRoot == "" {
			return nil, fmt.Errorf("invalid package shim %q: expected namespace:path", value)
		}
		key := strings.ToLower(namespace)
		if seen[key] {
			return nil, fmt.Errorf("duplicate package shim namespace %q", namespace)
		}
		seen[key] = true
		shims = append(shims, PackageShim{Namespace: namespace, SourceRoot: sourceRoot})
	}
	return shims, nil
}

func stripComment(s string) string {
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		return s[:idx]
	}
	return s
}

// Preserve fragment delimiters in this origin scalar so validation can reject
// them; only an unquoted, whitespace-separated # starts a YAML comment.
func stripDomainURLComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		switch {
		case quote != 0:
			if s[i] == quote {
				quote = 0
			}
		case s[i] == '\'' || s[i] == '"':
			quote = s[i]
		case s[i] == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i]
		}
	}
	return s
}

func trimScalar(s string) string {
	return strings.Trim(strings.TrimSpace(s), `"'`)
}

func parseInlineList(s string) ([]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return nil, fmt.Errorf("expected inline list")
	}
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "["), "]"))
	if s == "" {
		return nil, nil
	}

	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, trimScalar(part))
	}
	return out, nil
}

// parseExternalNamespaces validates namespace-only package declarations.
// A namespace is an Apex identifier; duplicates differ only by case.
func parseExternalNamespaces(values []string) ([]string, error) {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		namespace := strings.TrimSpace(value)
		if !validExternalNamespace(namespace) {
			return nil, fmt.Errorf("invalid namespace %q: expected an Apex identifier", value)
		}
		key := strings.ToLower(namespace)
		if seen[key] {
			return nil, fmt.Errorf("duplicate namespace %q", namespace)
		}
		seen[key] = true
		out = append(out, namespace)
	}
	return out, nil
}

func validExternalNamespace(namespace string) bool {
	if namespace == "" || strings.Contains(namespace, "__") || strings.HasSuffix(namespace, "_") {
		return false
	}
	for i, r := range namespace {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case i > 0 && (r >= '0' && r <= '9' || r == '_'):
		default:
			return false
		}
	}
	return true
}

func parseManagedPackageDependencies(values []string) ([]ManagedPackageDependency, error) {
	deps := make([]ManagedPackageDependency, 0, len(values))
	for _, value := range values {
		namespace, spec, ok := strings.Cut(strings.TrimSpace(value), ":")
		if !ok {
			return nil, fmt.Errorf("invalid managed package dependency %q: expected namespace:path[:version]", value)
		}
		namespace = strings.TrimSpace(namespace)
		spec = strings.TrimSpace(spec)
		sourceRoot := spec
		artifactPath := ""
		version := ""
		if strings.HasPrefix(spec, "artifact:") && managedPackageArtifactSpecLooksLikePath(strings.TrimSpace(strings.TrimPrefix(spec, "artifact:"))) {
			artifactSpec := strings.TrimSpace(strings.TrimPrefix(spec, "artifact:"))
			if artifactSpec == "" {
				return nil, fmt.Errorf("invalid managed package dependency %q: expected namespace:artifact:path[:version]", value)
			}
			artifactPath = artifactSpec
			if path, requiredVersion, ok := strings.Cut(artifactSpec, ":"); ok {
				artifactPath = strings.TrimSpace(path)
				version = strings.TrimSpace(requiredVersion)
			}
			sourceRoot = ""
		} else if path, requiredVersion, ok := strings.Cut(spec, ":"); ok {
			sourceRoot = strings.TrimSpace(path)
			version = strings.TrimSpace(requiredVersion)
		}
		deps = append(deps, ManagedPackageDependency{
			Namespace:    namespace,
			SourceRoot:   sourceRoot,
			ArtifactPath: artifactPath,
			Version:      version,
		})
	}
	return parseManagedPackageDependencyEntries(deps)
}

func parseManagedPackageDependencyEntries(entries []ManagedPackageDependency) ([]ManagedPackageDependency, error) {
	seen := make(map[string]bool)
	deps := make([]ManagedPackageDependency, 0, len(entries))
	for _, dep := range entries {
		dep.Namespace = strings.TrimSpace(dep.Namespace)
		dep.SourceRoot = strings.TrimSpace(dep.SourceRoot)
		dep.ArtifactPath = strings.TrimSpace(dep.ArtifactPath)
		dep.Version = strings.TrimSpace(dep.Version)
		if dep.Namespace == "" || (dep.SourceRoot == "" && dep.ArtifactPath == "") {
			return nil, fmt.Errorf("invalid managed package dependency %q: namespace and path are required", dep.Namespace)
		}
		if dep.SourceRoot != "" && dep.ArtifactPath != "" {
			return nil, fmt.Errorf("invalid managed package dependency %q: sourceRoot and artifactPath are mutually exclusive", dep.Namespace)
		}
		key := strings.ToLower(dep.Namespace)
		if seen[key] {
			return nil, fmt.Errorf("duplicate managed package dependency namespace %q", dep.Namespace)
		}
		seen[key] = true
		deps = append(deps, dep)
	}
	return deps, nil
}

func managedPackageArtifactSpecLooksLikePath(spec string) bool {
	if spec == "" {
		return true
	}
	return strings.ContainsAny(spec, `/\`) || strings.HasSuffix(strings.ToLower(spec), ".json")
}

func resolveProjectPaths(cfg *Config, baseDir string) {
	for i, path := range cfg.Project.ExtraMetadataDirs {
		if !filepath.IsAbs(path) {
			path = filepath.Join(baseDir, filepath.FromSlash(path))
		}
		cfg.Project.ExtraMetadataDirs[i] = filepath.Clean(path)
	}
	if path := cfg.Project.SchemaSnapshot; path != "" && !filepath.IsAbs(path) {
		cfg.Project.SchemaSnapshot = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(path)))
	}
	for i, path := range cfg.Project.DependencyPaths {
		if path != "" && !filepath.IsAbs(path) {
			cfg.Project.DependencyPaths[i] = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(path)))
		}
	}
	for i := range cfg.Project.ManagedPackageDependencies {
		path := cfg.Project.ManagedPackageDependencies[i].SourceRoot
		if path != "" && !filepath.IsAbs(path) {
			cfg.Project.ManagedPackageDependencies[i].SourceRoot = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(path)))
		}
		artifactPath := cfg.Project.ManagedPackageDependencies[i].ArtifactPath
		if artifactPath != "" && !filepath.IsAbs(artifactPath) {
			cfg.Project.ManagedPackageDependencies[i].ArtifactPath = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(artifactPath)))
		}
	}
	for i := range cfg.Project.Dependencies {
		path := cfg.Project.Dependencies[i].Path
		if path != "" && !filepath.IsAbs(path) {
			cfg.Project.Dependencies[i].Path = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(path)))
		}
	}
	for i := range cfg.Project.PackageShims {
		path := cfg.Project.PackageShims[i].SourceRoot
		if path != "" && !filepath.IsAbs(path) {
			cfg.Project.PackageShims[i].SourceRoot = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(path)))
		}
	}
}
