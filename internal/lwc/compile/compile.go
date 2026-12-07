package compile

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/lwc"
	"github.com/glade-sh/glade/internal/project"
)

type Options struct {
	OutDir    string
	Namespace string
	RepoRoot  string
	// LightningModules is the host module registry. Nil leaves external module
	// resolution to callers that do not supply a browser host.
	LightningModules map[string]string
	// CompleteLocalModuleInventory declares that the project source includes all
	// local modules in the target org. Without it, external resolution is deferred.
	CompleteLocalModuleInventory bool
}

type ModuleEntry struct {
	ModuleKey string `json:"moduleKey"`
	Tag       string `json:"tag"`
	File      string `json:"file"`
}

type Manifest struct {
	Modules map[string]ModuleEntry `json:"modules"`
	OutDir  string
}

// Diagnostic is the compiler's original code and message, before stack formatting.
type Diagnostic struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// BundleResult contains one isolated bundle compilation. Err does not prevent
// other bundles from compiling. Diagnostics retain the compiler's exact text.
type BundleResult struct {
	Manifest    Manifest
	Err         error
	Diagnostics []Diagnostic
	// DeploymentDiagnostics include source positions and deployment envelopes.
	// Diagnostics above retain the underlying compiler's original messages.
	DeploymentDiagnostics []string
	ReportedDiagnostics   []string // Deployment messages, including original source positions.
}

type compileConfig struct {
	CompleteLocalModuleInventory bool                         `json:"completeLocalModuleInventory,omitempty"`
	Batch                        bool                         `json:"batch,omitempty"`
	BundleOutDirs                map[string]string            `json:"bundleOutDirs,omitempty"`
	ProjectRoot                  string                       `json:"projectRoot"`
	OutDir                       string                       `json:"outDir"`
	Namespace                    string                       `json:"namespace"`
	LWCFiles                     []string                     `json:"lwcFiles"`
	LWCHTMLFiles                 []string                     `json:"lwcHtmlFiles"`
	LWCMetaFiles                 []string                     `json:"lwcMetaFiles"`
	LWCAPIVersions               map[string]int               `json:"lwcApiVersions"`
	LWCConsumerOwned             map[string]bool              `json:"lwcConsumerOwned"`
	LWCModuleAvailability        map[string]apexversion.Range `json:"lwcModuleAvailability"`
	LWCConfiguredProperties      map[string][]string          `json:"lwcConfiguredProperties"`
	LWCCapabilities              map[string][]string          `json:"lwcCapabilities"`
	LWCCapabilityErrors          map[string]string            `json:"lwcCapabilityErrors"`
	LightningModules             map[string]string            `json:"lightningModules"`
	SalesforceImports            *salesforceImportConfig      `json:"salesforceImports,omitempty"`
}

type bundleCompileResult struct {
	Modules               map[string]ModuleEntry `json:"modules"`
	Error                 string                 `json:"error"`
	Diagnostics           []Diagnostic           `json:"diagnostics"`
	DeploymentDiagnostics []string               `json:"deploymentDiagnostics"`
	ReportedDiagnostics   []string               `json:"reportedDiagnostics"`
}

type compileResult struct {
	Bundles      map[string]bundleCompileResult `json:"bundles"`
	Modules      map[string]ModuleEntry         `json:"modules"`
	ManifestPath string                         `json:"manifestPath"`
}

type compileRoots struct {
	ScriptRoot     string
	DependencyRoot string
	dependencyDir  string
}

// lwcDependencyDir uses the path selected and leased by the compile entry
// points. Direct compiler helpers can also be used with caller-provided roots.
func (roots compileRoots) lwcDependencyDir() string {
	if roots.dependencyDir != "" {
		return roots.dependencyDir
	}
	if shared := strings.TrimSpace(os.Getenv("GLADE_LWC_DEPS_DIR")); shared != "" {
		return shared
	}
	return filepath.Join(roots.DependencyRoot, "third_party", "lwc")
}

const (
	// Native deploys admit the captured 49.0 bundles. Older compiler
	// semantics are mapped separately to the 58.0 compiler floor.
	minimumLWCSourceAPIVersion = 49
	// Unversioned bundles use the highest version covered by native controls.
	maximumLWCSourceAPIVersion = 68
)

func Compile(p project.Project, opts Options) (Manifest, error) {
	return CompileContext(context.Background(), p, opts)
}

// CompileContext compiles a project and cancels its Node process when ctx ends.
func CompileContext(ctx context.Context, p project.Project, opts Options) (Manifest, error) {
	if err := ctx.Err(); err != nil {
		return Manifest{}, err
	}
	if strings.TrimSpace(opts.OutDir) == "" {
		return Manifest{}, fmt.Errorf("compile: OutDir is required")
	}
	// As in CompileBatch, project configuration errors take precedence over
	// an explicit dependency override, which only the compiler consumes.
	override := strings.TrimSpace(os.Getenv("GLADE_LWC_DEPS_DIR"))
	var roots compileRoots
	if override == "" {
		var release func()
		var err error
		roots, release, err = leaseDefaultCompileRoots(ctx, strings.TrimSpace(opts.RepoRoot))
		if err != nil {
			return Manifest{}, err
		}
		defer release()
	}
	namespace := strings.TrimSpace(opts.Namespace)
	if namespace == "" {
		namespace = strings.TrimSpace(p.Namespace)
	}
	if namespace == "" {
		namespace = "c"
	}
	outDir, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return Manifest{}, err
	}
	projectRoot, err := filepath.Abs(p.Root)
	if err != nil {
		return Manifest{}, err
	}
	cfg, err := buildCompileConfig(p, projectRoot, outDir, namespace)
	if err != nil {
		return Manifest{}, err
	}
	cfg.LightningModules = opts.LightningModules
	cfg.CompleteLocalModuleInventory = opts.CompleteLocalModuleInventory
	if override != "" {
		var release func()
		roots, release, err = leaseCompileOverride(ctx, strings.TrimSpace(opts.RepoRoot), override)
		if err != nil {
			return Manifest{}, err
		}
		defer release()
	}
	result, handled, err := compileWithoutBundles(p, cfg, roots)
	if !handled && err == nil {
		result, err = runCompilerContext(ctx, p, cfg, roots)
	}
	if err := ctx.Err(); err != nil {
		return Manifest{}, err
	}
	if err != nil {
		return Manifest{}, err
	}
	if result.Modules == nil {
		result.Modules = map[string]ModuleEntry{}
	}
	return Manifest{Modules: result.Modules, OutDir: outDir}, nil
}

// CompileBatch compiles independent bundles from one project in one Node run.
// Results are keyed by the slash-separated bundle path relative to p.Root.
// Bundle names and namespace stay unchanged, even when different paths have
// the same name. Each bundle gets its own output directory under opts.OutDir.
// Only setup/process failures are returned as the outer error.
func CompileBatch(p project.Project, opts Options) (map[string]BundleResult, error) {
	if strings.TrimSpace(opts.OutDir) == "" {
		return nil, fmt.Errorf("compile: OutDir is required")
	}
	// Preserve setup errors from the selected default toolchain. An explicit
	// dependency override is consumed only by bundles that reach Node.
	override := strings.TrimSpace(os.Getenv("GLADE_LWC_DEPS_DIR"))
	var roots compileRoots
	if override == "" {
		var release func()
		var err error
		roots, release, err = leaseDefaultCompileRoots(context.Background(), strings.TrimSpace(opts.RepoRoot))
		if err != nil {
			return nil, err
		}
		defer release()
	}
	projectRoot, err := filepath.Abs(p.Root)
	if err != nil {
		return nil, err
	}
	outDir, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return nil, err
	}
	namespace := strings.TrimSpace(opts.Namespace)
	if namespace == "" {
		namespace = strings.TrimSpace(p.Namespace)
	}
	if namespace == "" {
		namespace = "c"
	}
	cfg := compileConfig{CompleteLocalModuleInventory: opts.CompleteLocalModuleInventory, Batch: true, ProjectRoot: projectRoot, OutDir: outDir, Namespace: namespace,
		BundleOutDirs: map[string]string{}, LWCAPIVersions: map[string]int{}, LWCConsumerOwned: map[string]bool{},
		LWCCapabilities: map[string][]string{}, LWCCapabilityErrors: map[string]string{},
		LWCConfiguredProperties: map[string][]string{}, LWCModuleAvailability: generatedLWCModuleAvailability, LightningModules: opts.LightningModules}
	results := map[string]BundleResult{}
	// Group metadata first so duplicate declarations still receive the same
	// validation error as Compile, rather than overwriting a previous result.
	bundles := map[string][]string{}
	var order []string
	for _, meta := range p.LWCMetaFiles {
		dir := filepath.Clean(filepath.Dir(meta))
		key, err := filepath.Rel(projectRoot, dir)
		if err != nil || key == ".." || strings.HasPrefix(key, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("LWC metadata escapes project root: %s", meta)
		}
		key = filepath.ToSlash(key)
		if _, exists := bundles[key]; !exists {
			order = append(order, key)
		}
		bundles[key] = append(bundles[key], meta)
	}
	// Preserve the original missing/ambiguous-owner errors while partitioning
	// each source once for the subsequent per-bundle configuration.
	javascript, templates, err := partitionBundleSources(projectRoot, order, p.LWCFiles, p.LWCHTMLFiles)
	if err != nil {
		return nil, err
	}
	for _, key := range order {
		bundleProject := p
		bundleProject.LWCMetaFiles = bundles[key]
		bundleProject.LWCFiles = javascript[key]
		bundleProject.LWCHTMLFiles = templates[key]
		bundleOut := filepath.Join(outDir, filepath.FromSlash(key))
		result := BundleResult{Manifest: Manifest{Modules: map[string]ModuleEntry{}, OutDir: bundleOut}, Diagnostics: []Diagnostic{}, ReportedDiagnostics: []string{}}
		bundleConfig, err := buildCompileConfig(bundleProject, projectRoot, bundleOut, namespace)
		if err != nil {
			result.Err = err
			var metadataError *lwc.MetadataValidationError
			if errors.As(err, &metadataError) {
				for _, message := range metadataError.Messages {
					result.Diagnostics = append(result.Diagnostics, Diagnostic{Message: message})
					result.ReportedDiagnostics = append(result.ReportedDiagnostics, message)
					result.DeploymentDiagnostics = append(result.DeploymentDiagnostics, message)
				}
			} else {
				diagnosticErr := err
				if cause := errors.Unwrap(err); cause != nil {
					diagnosticErr = cause
				}
				result.ReportedDiagnostics = []string{diagnosticErr.Error()}
			}
		} else {
			cfg.LWCMetaFiles = append(cfg.LWCMetaFiles, bundleConfig.LWCMetaFiles...)
			cfg.LWCFiles = append(cfg.LWCFiles, bundleConfig.LWCFiles...)
			cfg.LWCHTMLFiles = append(cfg.LWCHTMLFiles, bundleConfig.LWCHTMLFiles...)
			cfg.LWCAPIVersions[key] = bundleConfig.LWCAPIVersions[key]
			cfg.LWCConsumerOwned[key] = bundleConfig.LWCConsumerOwned[key]
			cfg.LWCConfiguredProperties[key] = bundleConfig.LWCConfiguredProperties[key]
			cfg.LWCCapabilities[key] = bundleConfig.LWCCapabilities[key]
			cfg.LWCCapabilityErrors[key] = bundleConfig.LWCCapabilityErrors[key]
			cfg.BundleOutDirs[key] = bundleOut
		}
		results[key] = result
	}
	if len(cfg.LWCMetaFiles) == 0 {
		return results, nil
	}
	if override != "" {
		var release func()
		roots, release, err = leaseCompileOverride(context.Background(), strings.TrimSpace(opts.RepoRoot), override)
		if err != nil {
			return nil, err
		}
		defer release()
	}
	compiled, err := runCompiler(p, cfg, roots)
	if err != nil {
		return nil, err
	}
	for key := range cfg.BundleOutDirs {
		bundle, ok := compiled.Bundles[key]
		if !ok {
			return nil, fmt.Errorf("decode compile result: missing bundle %s", key)
		}
		result := results[key]
		if bundle.Modules != nil {
			result.Manifest.Modules = bundle.Modules
		}
		if bundle.Diagnostics != nil {
			result.Diagnostics = bundle.Diagnostics
		}
		result.DeploymentDiagnostics = bundle.DeploymentDiagnostics
		if bundle.ReportedDiagnostics != nil {
			result.ReportedDiagnostics = bundle.ReportedDiagnostics
		}
		if bundle.Error != "" {
			result.Err = fmt.Errorf("lwc compile: exit status 1\n%s\n", bundle.Error)
		}
		results[key] = result
	}
	return results, nil
}

// partitionBundleSources preserves filesInBundle's lexical ownership rules,
// including all ancestor matches and duplicate roots. On Windows retain the
// original filepath.Rel path so volume and case-folding semantics stay exact.
func partitionBundleSources(projectRoot string, order, javascript, templates []string) (map[string][]string, map[string][]string, error) {
	jsByKey := make(map[string][]string, len(order))
	htmlByKey := make(map[string][]string, len(order))
	roots := make(map[string][]string, len(order))
	for _, key := range order {
		jsByKey[key] = nil
		htmlByKey[key] = nil
		dir := filepath.Clean(filepath.Join(projectRoot, filepath.FromSlash(key)))
		roots[dir] = append(roots[dir], key)
	}
	assign := func(paths []string, out map[string][]string) error {
		for _, source := range paths {
			matches := 0
			var owner string
			if filepath.Separator == '\\' {
				for _, key := range order {
					if len(filesInBundle(filepath.Join(projectRoot, filepath.FromSlash(key)), []string{source})) != 0 {
						matches++
						owner = key
					}
				}
			} else {
				for ancestor := filepath.Clean(source); ; {
					for _, key := range roots[ancestor] {
						matches++
						owner = key
					}
					parent := filepath.Dir(ancestor)
					if parent == ancestor {
						break
					}
					ancestor = parent
				}
			}
			if matches != 1 {
				return fmt.Errorf("LWC source %s belongs to %d metadata bundles", filepath.ToSlash(source), matches)
			}
			out[owner] = append(out[owner], source)
		}
		return nil
	}
	if err := assign(javascript, jsByKey); err != nil {
		return nil, nil, err
	}
	if err := assign(templates, htmlByKey); err != nil {
		return nil, nil, err
	}
	return jsByKey, htmlByKey, nil
}

func filesInBundle(root string, paths []string) []string {
	var files []string
	for _, file := range paths {
		rel, err := filepath.Rel(root, file)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			files = append(files, file)
		}
	}
	return files
}

// compileWithoutBundles answers a project with no LWC sources without starting
// Node. It writes the same empty manifest the compiler writes. When Node or the
// installed toolchain is absent it declines, so the compiler reports its usual
// failure.
func compileWithoutBundles(p project.Project, cfg compileConfig, roots compileRoots) (compileResult, bool, error) {
	if len(cfg.LWCFiles) > 0 || len(cfg.LWCHTMLFiles) > 0 || len(cfg.LWCMetaFiles) > 0 {
		return compileResult{}, false, nil
	}
	if _, err := gladehome.NodeExecutable(); err != nil {
		return compileResult{}, false, nil
	}
	toolchainDir := roots.lwcDependencyDir()
	for _, name := range []string{"@babel/parser", "@babel/traverse", "@lwc/compiler", "@lwc/template-compiler", "@lwc/shared"} {
		if _, err := os.Stat(filepath.Join(toolchainDir, "node_modules", filepath.FromSlash(name), "package.json")); err != nil {
			return compileResult{}, false, nil
		}
	}
	if _, err := loadSalesforceImports(p, nil); err != nil {
		return compileResult{}, true, err
	}
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return compileResult{}, true, err
	}
	manifestPath := filepath.Join(cfg.OutDir, "manifest.json")
	if err := os.WriteFile(manifestPath, []byte("{\n  \"modules\": {}\n}"), 0o644); err != nil {
		return compileResult{}, true, err
	}
	return compileResult{Modules: map[string]ModuleEntry{}}, true, nil
}

func runCompiler(p project.Project, cfg compileConfig, roots compileRoots) (compileResult, error) {
	return runCompilerContext(context.Background(), p, cfg, roots)
}

func runCompilerContext(ctx context.Context, p project.Project, cfg compileConfig, roots compileRoots) (compileResult, error) {
	node, err := gladehome.NodeExecutable()
	if err != nil {
		return compileResult{}, fmt.Errorf("lwc compile: %w", err)
	}
	// Managed installations can contain the previous compiler script. Only use
	// the streaming protocol when that exact script advertises support for it.
	script, err := os.ReadFile(filepath.Join(roots.ScriptRoot, "third_party", "lwc", "compile.mjs"))
	if err != nil || !bytes.Contains(script, []byte("// glade-compiler-protocol: two-phase-v1")) {
		return runLegacyCompiler(ctx, p, cfg, roots, node)
	}
	payload, err := json.Marshal(cfg)
	if err != nil {
		return compileResult{}, err
	}
	cmd := lwcCompilerCommand(ctx, roots, node)
	cmd.Args = append(cmd.Args, "--two-phase")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return compileResult{}, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return compileResult{}, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return compileResult{}, fmt.Errorf("lwc compile: %w", err)
	}
	reader := bufio.NewReader(stdout)
	finish := func() ([]byte, error) {
		_ = stdin.Close()
		out, readErr := io.ReadAll(reader)
		waitErr := cmd.Wait()
		out = append(out, stderr.Bytes()...)
		if waitErr != nil {
			return out, waitErr
		}
		return out, readErr
	}
	if _, err = stdin.Write(append(payload, '\n')); err != nil {
		out, waitErr := finish()
		if waitErr != nil {
			err = waitErr
		}
		return compileResult{}, fmt.Errorf("lwc compile: %w\n%s", err, out)
	}
	line, err := reader.ReadBytes('\n')
	if err != nil {
		out, waitErr := finish()
		if waitErr != nil {
			return compileResult{}, fmt.Errorf("lwc compile: %w\n%s%s", waitErr, line, out)
		}
		return compileResult{}, fmt.Errorf("decode Salesforce import references: %w\n%s%s", err, line, out)
	}
	var references []string
	if err = json.Unmarshal(line, &references); err != nil {
		_, _ = finish()
		return compileResult{}, fmt.Errorf("decode Salesforce import references: %w\n%s", err, line)
	}
	imports, err := loadSalesforceImports(p, references)
	if err != nil {
		_, _ = finish()
		return compileResult{}, err
	}
	payload, err = json.Marshal(imports)
	if err != nil {
		_, _ = finish()
		return compileResult{}, err
	}
	if _, err = stdin.Write(append(payload, '\n')); err != nil {
		out, waitErr := finish()
		if waitErr != nil {
			err = waitErr
		}
		return compileResult{}, fmt.Errorf("lwc compile: %w\n%s", err, out)
	}
	out, err := finish()
	if err != nil {
		return compileResult{}, fmt.Errorf("lwc compile: %w\n%s", err, out)
	}
	var result compileResult
	if err := json.Unmarshal(out, &result); err != nil {
		return compileResult{}, fmt.Errorf("decode compile result: %w\n%s", err, out)
	}
	return result, nil
}

// runLegacyCompiler preserves compatibility with installed scripts predating
// the streaming protocol. New scripts advertise their protocol in the source.
func runLegacyCompiler(ctx context.Context, p project.Project, cfg compileConfig, roots compileRoots, node string) (compileResult, error) {
	payload, err := json.Marshal(cfg)
	if err != nil {
		return compileResult{}, err
	}
	out, err := runLegacyCompilerPass(ctx, roots, node, payload, "--salesforce-import-references")
	if err != nil {
		return compileResult{}, fmt.Errorf("lwc compile: %w\n%s", err, out)
	}
	var references []string
	if err := json.Unmarshal(out, &references); err != nil {
		return compileResult{}, fmt.Errorf("decode Salesforce import references: %w\n%s", err, out)
	}
	cfg.SalesforceImports, err = loadSalesforceImports(p, references)
	if err != nil {
		return compileResult{}, err
	}
	payload, err = json.Marshal(cfg)
	if err != nil {
		return compileResult{}, err
	}
	out, err = runLegacyCompilerPass(ctx, roots, node, payload)
	if err != nil {
		return compileResult{}, fmt.Errorf("lwc compile: %w\n%s", err, out)
	}
	var result compileResult
	if err := json.Unmarshal(out, &result); err != nil {
		return compileResult{}, fmt.Errorf("decode compile result: %w\n%s", err, out)
	}
	return result, nil
}

func runLegacyCompilerPass(ctx context.Context, roots compileRoots, node string, payload []byte, args ...string) ([]byte, error) {
	cmd := lwcCompilerCommand(ctx, roots, node)
	cmd.Args = append(cmd.Args, args...)
	cmd.Stdin = bytes.NewReader(payload)
	output, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// Wait stops watching the context once it reaps the launcher. Drain
	// output first so cancellation can still kill descendants holding the pipe.
	out, readErr := io.ReadAll(output)
	if err := cmd.Wait(); err != nil {
		return out, err
	}
	return out, readErr
}

// Legacy bundles are compiled with the pinned compiler's API 58 semantics.
// This avoids changing the compiler's version table based on deploy-only rows.
func lwcCompilerCommand(ctx context.Context, roots compileRoots, node string) *exec.Cmd {
	script := filepath.Join(roots.ScriptRoot, "third_party", "lwc", "compile.mjs")
	args := []string{script}
	cmd := exec.CommandContext(ctx, node, args...)
	if ctx.Done() != nil {
		configureCompilerCancellation(cmd)
	}
	toolchainDir := roots.lwcDependencyDir()
	cmd.Dir = toolchainDir
	cmd.Env = append(os.Environ(), "GLADE_LWC_TOOLCHAIN_DIR="+toolchainDir)
	return cmd
}

func buildCompileConfig(p project.Project, projectRoot, outDir, namespace string) (compileConfig, error) {
	versions := make(map[string]int, len(p.LWCMetaFiles))
	consumerOwned := make(map[string]bool, len(p.LWCMetaFiles))
	properties := make(map[string][]string, len(p.LWCMetaFiles))
	capabilities := make(map[string][]string, len(p.LWCMetaFiles))
	capabilityErrors := make(map[string]string, len(p.LWCMetaFiles))
	roots := make([]string, 0, len(p.LWCMetaFiles))
	var keys []string
	if len(p.LWCMetaFiles) > 1 {
		keys = make([]string, 0, len(p.LWCMetaFiles))
	}
	resolveNamespace := p.SourceNamespaceResolver()
	for _, metaPath := range p.LWCMetaFiles {
		root := filepath.Clean(filepath.Dir(metaPath))
		relative, err := filepath.Rel(projectRoot, root)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return compileConfig{}, fmt.Errorf("LWC metadata escapes project root: %s", metaPath)
		}
		key := filepath.ToSlash(relative)
		consumerOwned[key] = resolveNamespace(metaPath, p.Namespace) == p.Namespace
		if _, exists := versions[key]; exists {
			return compileConfig{}, fmt.Errorf("multiple LWC metadata files for bundle %s", key)
		}
		meta, err := lwc.ParseComponentMeta(metaPath)
		if err != nil {
			var unknown *lwc.UnknownMetadataElementError
			if errors.As(err, &unknown) {
				componentPath := strings.TrimSuffix(metaPath, "-meta.xml")
				return compileConfig{}, fmt.Errorf("%s: %w", filepath.ToSlash(componentPath), errors.New("XML parse error: Unhandled XML element: "+unknown.Element))
			}
			return compileConfig{}, fmt.Errorf("%s: %w", filepath.ToSlash(metaPath), err)
		}
		if err := meta.ValidateCompilerConfiguration(); err != nil {
			return compileConfig{}, fmt.Errorf("%s: %w", filepath.ToSlash(metaPath), err)
		}
		capabilities[key] = meta.Capabilities
		if err := meta.ValidateCapabilities(); err != nil {
			capabilityErrors[key] = err.Error()
		}
		version := meta.APIVersion
		if version == "" {
			// Unversioned bundles use the compiler default, independently of
			// the project's deployment API. Legacy versions use 58 compiler semantics.
			version = fmt.Sprintf("%d.0", maximumLWCSourceAPIVersion)
		}
		major, err := resolveLWCSourceAPIVersion(version)
		if err != nil {
			return compileConfig{}, fmt.Errorf("%s: %w", filepath.ToSlash(metaPath), err)
		}
		// Native captures establish admission of older bundles, not their full
		// compiler semantics. Use the pinned compiler's oldest supported version.
		if major < 58 {
			major = 58
		}
		versions[key] = major
		for _, cfg := range meta.TargetConfigs {
			for _, prop := range cfg.Properties {
				properties[key] = append(properties[key], prop.Name)
			}
		}
		roots = append(roots, root)
		if keys != nil {
			keys = append(keys, key)
		}
	}
	if len(roots) > 1 {
		if _, _, err := partitionBundleSources(projectRoot, keys, p.LWCFiles, p.LWCHTMLFiles); err != nil {
			return compileConfig{}, err
		}
	} else {
		for _, sourcePath := range append(append([]string{}, p.LWCFiles...), p.LWCHTMLFiles...) {
			matches := 0
			for _, root := range roots {
				relative, err := filepath.Rel(root, sourcePath)
				if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
					matches++
				}
			}
			if matches != 1 {
				return compileConfig{}, fmt.Errorf("LWC source %s belongs to %d metadata bundles", filepath.ToSlash(sourcePath), matches)
			}
		}
	}
	return compileConfig{
		ProjectRoot:             projectRoot,
		OutDir:                  outDir,
		Namespace:               namespace,
		LWCFiles:                relativize(projectRoot, p.LWCFiles),
		LWCHTMLFiles:            relativize(projectRoot, p.LWCHTMLFiles),
		LWCMetaFiles:            relativize(projectRoot, p.LWCMetaFiles),
		LWCAPIVersions:          versions,
		LWCConsumerOwned:        consumerOwned,
		LWCModuleAvailability:   generatedLWCModuleAvailability,
		LWCConfiguredProperties: properties,
		LWCCapabilities:         capabilities,
		LWCCapabilityErrors:     capabilityErrors,
	}, nil
}

func resolveLWCSourceAPIVersion(raw string) (int, error) {
	// Check admission before PreserveSource clamps historical versions to its floor.
	requested := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if major, ok := apexversion.Major(requested); ok && major < minimumLWCSourceAPIVersion {
		return 0, fmt.Errorf("unsupported LWC source API version %q; supported versions: %d.0 through %d.0", raw, minimumLWCSourceAPIVersion, maximumLWCSourceAPIVersion)
	}
	resolved, err := apexversion.PreserveSource(raw)
	if err != nil {
		return 0, fmt.Errorf("unsupported LWC source API version %q; supported versions: %d.0 through %d.0", raw, minimumLWCSourceAPIVersion, maximumLWCSourceAPIVersion)
	}
	major, ok := apexversion.Major(resolved)
	if !ok || major < minimumLWCSourceAPIVersion || major > maximumLWCSourceAPIVersion {
		return 0, fmt.Errorf("unsupported LWC source API version %q; supported versions: %d.0 through %d.0", raw, minimumLWCSourceAPIVersion, maximumLWCSourceAPIVersion)
	}
	return major, nil
}

// FindRepoRoot returns the glade source checkout (for testdata and development files).
func FindRepoRoot() (string, error) {
	if strings.TrimSpace(os.Getenv("GLADE_LWC_DEPS_DIR")) != "" {
		if root := compilerSourceRoot(); root != "" {
			return root, nil
		}
	}
	return gladehome.RepoRoot()
}

func leaseDefaultCompileRoots(ctx context.Context, root string) (compileRoots, func(), error) {
	roots := compileRoots{ScriptRoot: root, DependencyRoot: root}
	var release func()
	var err error
	if root == "" {
		root, release, err = gladehome.LeaseEnsuredRootContext(ctx)
		if err != nil {
			return compileRoots{}, nil, err
		}
		roots, err = compileToolchainRootsFor(root)
		if err != nil {
			release()
			return compileRoots{}, nil, err
		}
	} else {
		release, err = gladehome.LeaseManagedRootContext(ctx, root)
		if err != nil {
			return compileRoots{}, nil, err
		}
	}
	roots.dependencyDir = filepath.Join(roots.DependencyRoot, "third_party", "lwc")
	return roots, release, nil
}

func leaseCompileOverride(ctx context.Context, root, override string) (compileRoots, func(), error) {
	dir, err := filepath.Abs(override)
	if err != nil {
		return compileRoots{}, nil, err
	}
	if root == "" {
		root = compilerSourceRoot()
		if root == "" {
			root, err = gladehome.EnsureRootContext(ctx)
			if err != nil {
				return compileRoots{}, nil, err
			}
		}
	}
	release, err := gladehome.LeaseLWCCompilerOverrideContext(ctx, root, dir)
	if err != nil {
		return compileRoots{}, nil, err
	}
	return compileRoots{ScriptRoot: root, DependencyRoot: root, dependencyDir: dir}, release, nil
}

func compilerSourceRoot() string {
	if root, err := gladehome.CompilerSourceRoot(); err == nil {
		if _, err := os.Stat(filepath.Join(root, "third_party", "lwc", "compile.mjs")); err == nil {
			return root
		}
	}
	return ""
}

func compileToolchainRoots() (compileRoots, error) {
	dependencyRoot, err := gladehome.EnsureRoot()
	if err != nil {
		return compileRoots{}, err
	}
	return compileToolchainRootsFor(dependencyRoot)
}

func compileToolchainRootsFor(dependencyRoot string) (compileRoots, error) {
	roots := compileRoots{
		ScriptRoot:     dependencyRoot,
		DependencyRoot: dependencyRoot,
	}
	if sourceRoot := compilerSourceRoot(); sourceRoot != "" {
		if err := gladehome.CheckLWCSourceCompatibility(sourceRoot, dependencyRoot); err != nil {
			return compileRoots{}, err
		}
		roots.ScriptRoot = sourceRoot
	}
	return roots, nil
}

func relativize(root string, paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}
