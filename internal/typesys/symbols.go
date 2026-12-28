package typesys

import (
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/storage"
)

// Index is an immutable snapshot. Nested payloads may be structurally shared
// between snapshots; callers must not mutate an Index after publication.
type Index struct {
	Project               ProjectInfo                       `json:"project"`
	Types                 []TypeSymbol                      `json:"types"`
	Triggers              []TriggerSymbol                   `json:"triggers"`
	Objects               []schema.Object                   `json:"objects"`
	VisualforcePageNames  []string                          `json:"visualforcePageNames,omitempty"`
	VisualforcePagesKnown bool                              `json:"visualforcePagesKnown,omitempty"`
	CustomLabelNames      []string                          `json:"customLabelNames,omitempty"`
	CustomLabelsKnown     bool                              `json:"customLabelsKnown,omitempty"`
	OrgShapeFeatures      []string                          `json:"orgShapeFeatures,omitempty"`
	CustomMetadataRecords []schema.CustomMetadataRecord     `json:"customMetadataRecords,omitempty"`
	CodeIntelSymbols      []packageartifact.CodeIntelSymbol `json:"codeIntelSymbols,omitempty"`
	CodeIntelUses         []packageartifact.CodeIntelUse    `json:"codeIntelUses,omitempty"`
	Dependencies          []DependencyInfo                  `json:"dependencies,omitempty"`
	// SourceNamespaces are namespaces declared by sub-projects whose source
	// this project loads (project.Project.SourceNamespaces).
	SourceNamespaces []string                `json:"sourceNamespaces,omitempty"`
	Diagnostics      []diagnostic.Diagnostic `json:"diagnostics,omitempty"`
	// Subset marks an index a caller derived by dropping parts of the project
	// (for example the compile gate's dependency-scoped rerun). It is not the
	// complete compilation of the project and must not stand in for one.
	Subset bool `json:"-"`
	// CustomSchemaClosed says the target org has no custom object or field
	// but those in Objects, so any other custom name is a missing component.
	CustomSchemaClosed bool `json:"customSchemaClosed,omitempty"` // precheck:allow no gob-encoded cache entry holds an Index
	// RejectedComponents names the objects and fields the project declares and
	// the target org refuses. Objects no longer lists them.
	RejectedComponents []string `json:"rejectedComponents,omitempty"` // precheck:allow no gob-encoded cache entry holds an Index
	labelNamespaces    []string
	projectIdentity    string
	sourceDigests      *SourceDigestSet
	*SourceCapture     `json:"-"`
	apexMetadataInputs map[SourceOccurrenceKey]ApexMetadataInput
	slackCatalog       *slacklocal.Catalog
}

// DeclaredPackageNamespaces lists installed packages declared without source.
func (i Index) DeclaredPackageNamespaces() []string {
	var namespaces []string
	for _, dependency := range i.Dependencies {
		if dependency.Status == project.DependencyStatusDeclared {
			namespaces = append(namespaces, dependency.Namespace)
		}
	}
	return namespaces
}

// AllDeclaredPackages is ProjectInfo.DeclaredPackages as a list.
func (i Index) AllDeclaredPackages() []string {
	return strings.FieldsFunc(i.Project.DeclaredPackages, func(r rune) bool { return r == ',' })
}

type ProjectInfo struct {
	Root             string `json:"root"`
	Namespace        string `json:"namespace,omitempty"`
	SourceAPIVersion string `json:"sourceApiVersion,omitempty"`
	// Test inventory comes from the project that supplied this index generation.
	ProfilePermissionSetLabelsByName bool `json:"-"`
	// PackageFieldsNarrow and SourcelessPackageNamespaces carry the declared
	// package dependency binding (project.PackageNamespaceBinding).
	PackageFieldsNarrow         bool   `json:"packageFieldsNarrow,omitempty"`
	SourcelessPackageNamespaces string `json:"sourcelessPackageNamespaces,omitempty"` // comma-joined; keeps ProjectInfo comparable
	// DeclaredPackages is project.DeclaredPackageNamespaces, comma-joined.
	DeclaredPackages string `json:"declaredPackages,omitempty"`
}

// ApexMetadataForType returns the companion metadata identity retained in this
// index generation for a logical Apex occurrence.
func (i Index) ApexMetadataForType(typ TypeSymbol) (ApexMetadataInput, bool) {
	input, ok := i.apexMetadataInputs[sourceOccurrenceKeyForMetadata(SourceMetadata{RequestedPath: typ.File, Root: typ.SourceRoot, Namespace: typ.Namespace, Version: typ.Version, Dependency: typ.Dependency, NamespaceRemaps: typ.SourceNamespaceRemaps})]
	return input, ok
}

func (i Index) ApexMetadataForTrigger(trigger TriggerSymbol) (ApexMetadataInput, bool) {
	input, ok := i.apexMetadataInputs[sourceOccurrenceKeyForMetadata(SourceMetadata{RequestedPath: trigger.File, Root: trigger.SourceRoot, Namespace: trigger.Namespace, Version: trigger.Version, Dependency: trigger.Dependency, NamespaceRemaps: trigger.SourceNamespaceRemaps})]
	return input, ok
}

type TypeSymbol struct {
	Kind                  apexast.DeclarationKind `json:"kind"`
	Name                  string                  `json:"name"`
	LocalName             string                  `json:"localName,omitempty"`
	OwnerName             string                  `json:"ownerName,omitempty"`
	NestingDepth          int                     `json:"nestingDepth,omitempty"`
	File                  string                  `json:"file"`
	Namespace             string                  `json:"namespace,omitempty"`
	SourceNamespaceRemaps []namespaceremap.Rule   `json:"sourceNamespaceRemaps,omitempty"`
	SourceRoot            string                  `json:"sourceRoot,omitempty"`
	Version               string                  `json:"version,omitempty"`
	EffectiveAPIVersion   string                  `json:"effectiveApiVersion,omitempty"`
	RequestedAPIVersion   string                  `json:"requestedApiVersion,omitempty"`
	// DiagnosticAPIVersion is the project API used to check source with invalid metadata.
	DiagnosticAPIVersion *string `json:"diagnosticApiVersion,omitempty"`
	// SourceBacked marks a symbol parsed from an Apex source occurrence held by
	// BuildArtifacts. Generated metadata and serialized artifact types may have
	// a File for diagnostics without having a readable Apex source snapshot.
	SourceBacked   bool                 `json:"sourceBacked,omitempty"`
	Dependency     bool                 `json:"dependency,omitempty"`
	Artifact       bool                 `json:"artifact,omitempty"`
	Modifiers      []string             `json:"modifiers,omitempty"`
	Annotations    []apexast.Annotation `json:"annotations,omitempty"`
	TypeParameters []string             `json:"typeParameters,omitempty"`
	IsTest         bool                 `json:"isTest,omitempty"`
	// ConstructorsAuthoritative is internal standard-platform metadata. It
	// closes an intentionally empty or narrowed constructor set without
	// exposing a synthetic Apex modifier through symbol JSON.
	ConstructorsAuthoritative bool             `json:"-"`
	EnumHashBase              *int64           `json:"-"` // measured platform enum family identity seed
	SuperClass                string           `json:"superClass,omitempty"`
	Interfaces                []string         `json:"interfaces,omitempty"`
	Range                     diagnostic.Range `json:"range"`
	Members                   []MemberSymbol   `json:"members,omitempty"`
}

// HasSourceSnapshot reports whether this symbol requires an Apex source
// occurrence in BuildArtifacts. SourceBacked is authoritative for newly built
// indexes. The suffix fallback preserves safe incremental behavior for index
// snapshots serialized before SourceBacked was introduced.
func (s TypeSymbol) HasSourceSnapshot() bool {
	return s.SourceBacked || (!s.Artifact && strings.EqualFold(filepath.Ext(s.File), ".cls"))
}

type MemberSymbol struct {
	Kind        apexast.DeclarationKind `json:"kind"`
	Name        string                  `json:"name"`
	Type        string                  `json:"type,omitempty"`
	Modifiers   []string                `json:"modifiers,omitempty"`
	Annotations []apexast.Annotation    `json:"annotations,omitempty"`
	Parameters  []apexast.Parameter     `json:"parameters,omitempty"`
	Accessors   []apexast.Accessor      `json:"accessors,omitempty"`
	HasBody     bool                    `json:"hasBody,omitempty"`
	BodyRange   *diagnostic.Range       `json:"bodyRange,omitempty"`
	IsTest      bool                    `json:"isTest,omitempty"`
	Range       diagnostic.Range        `json:"range"`
}

type TriggerSymbol struct {
	parsed                *apexast.TriggerSource
	Name                  string                `json:"name"`
	Namespace             string                `json:"namespace,omitempty"`
	SourceNamespaceRemaps []namespaceremap.Rule `json:"sourceNamespaceRemaps,omitempty"`
	SourceRoot            string                `json:"sourceRoot,omitempty"`
	Version               string                `json:"version,omitempty"`
	EffectiveAPIVersion   string                `json:"effectiveApiVersion,omitempty"`
	RequestedAPIVersion   string                `json:"requestedApiVersion,omitempty"`
	// DiagnosticAPIVersion is the project API used to check source with invalid metadata.
	DiagnosticAPIVersion *string `json:"diagnosticApiVersion,omitempty"`
	// SourceBacked has the same source-arena contract as TypeSymbol.
	SourceBacked bool              `json:"sourceBacked,omitempty"`
	ObjectName   string            `json:"objectName"`
	Events       []string          `json:"events,omitempty"`
	File         string            `json:"file"`
	Dependency   bool              `json:"dependency,omitempty"`
	BodyRange    *diagnostic.Range `json:"bodyRange,omitempty"`
	Range        diagnostic.Range  `json:"range"`
}

// TriggerSource holds the parse for this source generation.
func (s TriggerSymbol) TriggerSource() *apexast.TriggerSource { return s.parsed }

// HasSourceSnapshot reports whether this trigger requires an Apex source
// occurrence in BuildArtifacts. The suffix fallback supports older index
// snapshots that predate SourceBacked.
func (s TriggerSymbol) HasSourceSnapshot() bool {
	return s.SourceBacked || strings.EqualFold(filepath.Ext(s.File), ".trigger")
}

type DependencyInfo struct {
	Namespace       string `json:"namespace"`
	SourceRoot      string `json:"sourceRoot"`
	Version         string `json:"version,omitempty"`
	Status          string `json:"status"`
	ApexTypes       int    `json:"apexTypes,omitempty"`
	Objects         int    `json:"objects,omitempty"`
	Labels          int    `json:"labels,omitempty"`
	StaticResources int    `json:"staticResources,omitempty"`
	// Triggers and Flows of a package artifact have no body to run.
	Triggers      []string                `json:"triggers,omitempty"`
	Flows         []string                `json:"flows,omitempty"`
	CaptureSource string                  `json:"captureSource,omitempty"`
	CaptureOrgID  string                  `json:"captureOrgId,omitempty"`
	Diagnostics   []diagnostic.Diagnostic `json:"diagnostics,omitempty"`
}

func Build(p project.Project, s schema.Schema) (idx Index) {
	idx, _ = BuildWithArtifacts(p, s)
	return idx
}

// BuildWithArtifacts builds the type index and returns the source artifacts
// produced during the build.
func BuildWithArtifacts(p project.Project, s schema.Schema) (idx Index, artifacts BuildArtifacts) {
	return buildWithWorkspaceSources(p, s, NewWorkspaceSources())
}

func buildWithWorkspaceSources(p project.Project, s schema.Schema, sources *WorkspaceSources) (idx Index, artifacts BuildArtifacts) {
	if sources == nil {
		sources = NewWorkspaceSources()
	}
	artifacts.Sources = sources
	features := capturedOrgShapeFeatures(p)
	labelNames, labelsKnown := projectCustomLabels(p)
	labelNamespaces := p.ManagedLabelNamespaces()
	flowShapes := project.FlowVersionShapes(p, nil)
	parser := apexast.NewParser()
	defer parser.Close()
	projectBinding := p.PackageNamespaceBinding()
	idx = Index{
		Project: ProjectInfo{
			Root:             p.Root,
			Namespace:        p.Namespace,
			SourceAPIVersion: p.SourceAPIVersion,

			ProfilePermissionSetLabelsByName: p.ProfilePermissionSetLabelsByName,

			PackageFieldsNarrow:         projectBinding.Narrow,
			SourcelessPackageNamespaces: strings.Join(projectBinding.Sourceless, ","),
			DeclaredPackages:            strings.Join(p.DeclaredPackageNamespaces(), ","),
		},
		Objects:               s.Objects,
		SourceNamespaces:      append([]string(nil), p.SourceNamespaces...),
		VisualforcePageNames:  projectVisualforcePageNames(p),
		VisualforcePagesKnown: projectVisualforcePagesKnown(p),
		CustomLabelNames:      labelNames,
		labelNamespaces:       labelNamespaces,
		CustomLabelsKnown:     labelsKnown,
		OrgShapeFeatures:      features,
		CustomMetadataRecords: s.CustomMetadataRecords,
		projectIdentity:       incrementalProjectIdentityWithFeatures(p, features, labelNames, labelNamespaces, labelsKnown, flowShapes),
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADETYPE000",
				Message:  fmt.Sprintf("internal type-index panic: %v", recovered),
			})
		}
	}()
	seenTypes := make(map[string][]seenTypeSymbol)
	for _, depDiag := range p.DependencyDiagnostics {
		idx.Dependencies = append(idx.Dependencies, DependencyInfo{
			Namespace:  depDiag.Namespace,
			SourceRoot: depDiag.SourceRoot,
			Version:    depDiag.Version,
			Status:     depDiag.Status,
			Diagnostics: []diagnostic.Diagnostic{{
				Severity: diagnostic.Error,
				Code:     depDiag.Code,
				Message:  depDiag.Message,
			}},
		})
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     depDiag.Code,
			Message:  depDiag.Message,
		})
	}
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status == project.DependencyStatusDeclared {
			// A namespace-only declaration (project.externalNamespaces) is an
			// installed package without source: open, with no diagnostic.
			idx.Dependencies = append(idx.Dependencies, DependencyInfo{Namespace: dep.Namespace, Status: dep.Status})
			continue
		}
		if dep.Status != "loaded" || dep.Project == nil {
			if dep.Status == "loaded" && dep.ArtifactPath != "" {
				appendArtifactDependency(&idx, p.ReadFile, dep)
			}
			continue
		}
		depSchema, err := schema.LoadProject(*dep.Project)
		if err != nil {
			diag := diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "dependency_load_error",
				Message:  fmt.Sprintf("managed package dependency %s schema load failed: %v", dep.Namespace, err),
			}
			idx.Diagnostics = append(idx.Diagnostics, diag)
			idx.Dependencies = append(idx.Dependencies, DependencyInfo{
				Namespace:   dep.Namespace,
				SourceRoot:  dep.SourceRoot,
				Version:     dep.Version,
				Status:      "load_error",
				Diagnostics: []diagnostic.Diagnostic{diag},
			})
			continue
		}
		depSchema = namespaceDependencySchema(depSchema, dep.Namespace)
		beforeTypes := len(idx.Types)
		appendFlowInterviewSymbols(&idx, *dep.Project, dep.Namespace, true)
		appendDataWeaveScriptResourceSymbols(&idx, *dep.Project, true, dep.Version)
		appendProjectSymbols(&idx, parser, *dep.Project, true, dep.Namespace, dep.Version, seenTypes, sources)
		idx.Objects = append(idx.Objects, depSchema.Objects...)
		idx.CustomMetadataRecords = append(idx.CustomMetadataRecords, depSchema.CustomMetadataRecords...)
		idx.Dependencies = append(idx.Dependencies, DependencyInfo{
			Namespace:       dep.Namespace,
			SourceRoot:      dep.SourceRoot,
			Version:         dep.Version,
			Status:          dep.Status,
			ApexTypes:       len(idx.Types) - beforeTypes,
			Objects:         len(depSchema.Objects),
			Labels:          len(dep.Project.LabelFiles),
			StaticResources: len(dep.Project.StaticResourceFiles) + len(dep.Project.StaticResourceMetas),
		})
	}
	for _, shim := range p.PackageShims {
		appendPackageShimSymbols(&idx, parser, shim, seenTypes, sources)
	}
	for _, rejection := range storage.EmailServiceRejections(p) {
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Warning,
			Code:     "GLADEEMAILSERVICE001",
			File:     rejection.File,
			Message:  rejection.Message,
		})
	}
	for _, rejection := range project.StandardSharingReasonRejections(p, nil) {
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity:      diagnostic.Error,
			Code:          standardSharingReasonDiagnosticCode,
			File:          rejection.File,
			Message:       rejection.Message,
			NativeMessage: rejection.Message,
		})
	}
	deployed := p
	for _, rejection := range project.FlowVersionRejectionsFromShapes(p, flowShapes) {
		// A refused flow has no Interview type (flow_api_version/deploy.tsv, EUse).
		deployed.FlowFiles = slices.DeleteFunc(slices.Clone(deployed.FlowFiles), func(file string) bool { return file == rejection.File })
		item := diagnostic.Diagnostic{
			Severity:      diagnostic.Error,
			Code:          rejection.Code,
			File:          rejection.File,
			Message:       rejection.Message,
			NativeMessage: rejection.Message,
		}
		if at := rejection.Position; at.Line != 0 {
			item.Range = &diagnostic.Range{Start: at, End: at}
		}
		idx.Diagnostics = append(idx.Diagnostics, item)
	}
	for _, rejection := range project.PermissionMutingRejections(p, nil) {
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     permissionMutingDiagnosticCode,
			File:     rejection.File,
			Message:  rejection.Message,
		})
	}
	appendFlowInterviewSymbols(&idx, deployed, "", false)
	if p.Namespace != "" {
		appendFlowInterviewSymbols(&idx, deployed, p.Namespace, false)
	}
	appendDataWeaveScriptResourceSymbols(&idx, p, false, "")
	appendSlackResourceSymbols(&idx, p)
	appendProjectSymbols(&idx, parser, p, false, p.Namespace, "", seenTypes, sources)
	artifacts.SourceDigests = sources.sourceDigestSet()
	artifacts.ApexMetadataInputs = capturedApexMetadataInputs(idx, sources)
	idx.sourceDigests = artifacts.SourceDigests
	idx.apexMetadataInputs = sources.apexMetadataInputSet()

	// Order by namespace and name; equal keys retain their append order.
	// Loaded projects sort source paths, while dependency and shim order comes
	// from the project input. This is a local determinism rule, not a claim
	// about Salesforce collision resolution.
	sort.SliceStable(idx.Types, func(i, j int) bool {
		if idx.Types[i].Namespace == idx.Types[j].Namespace {
			return idx.Types[i].Name < idx.Types[j].Name
		}
		return idx.Types[i].Namespace < idx.Types[j].Namespace
	})
	sort.Slice(idx.Triggers, func(i, j int) bool {
		if idx.Triggers[i].Namespace == idx.Triggers[j].Namespace {
			return idx.Triggers[i].Name < idx.Triggers[j].Name
		}
		return idx.Triggers[i].Namespace < idx.Triggers[j].Namespace
	})
	return idx, artifacts
}

func capturedApexMetadataInputs(idx Index, sources *WorkspaceSources) map[string]ApexMetadataInput {
	inputs := make(map[string]ApexMetadataInput)
	captureType := func(typ TypeSymbol) {
		file := typ.File
		if file == "" {
			return
		}
		if _, seen := inputs[file]; seen {
			return
		}
		if input, ok := sources.apexMetadataForMetadata(SourceMetadata{
			RequestedPath: file, Root: typ.SourceRoot, Namespace: typ.Namespace,
			Version: typ.Version, Dependency: typ.Dependency, NamespaceRemaps: typ.SourceNamespaceRemaps,
		}); ok {
			inputs[file] = input
		}
	}
	for _, typ := range idx.Types {
		if typ.HasSourceSnapshot() {
			captureType(typ)
		}
	}
	for _, trigger := range idx.Triggers {
		if trigger.HasSourceSnapshot() {
			captureType(TypeSymbol{File: trigger.File, SourceRoot: trigger.SourceRoot, Namespace: trigger.Namespace, Version: trigger.Version, Dependency: trigger.Dependency, SourceNamespaceRemaps: trigger.SourceNamespaceRemaps})
		}
	}
	return inputs
}

func appendPackageShimSymbols(idx *Index, parser *apexast.Parser, shim project.PackageShim, seenTypes map[string][]seenTypeSymbol, sources *WorkspaceSources) {
	if shim.Status != "loaded" || shim.Project == nil {
		return
	}
	beforeTypes := len(idx.Types)
	appendProjectSymbols(idx, parser, *shim.Project, true, shim.Namespace, "", seenTypes, sources)
	idx.Dependencies = append(idx.Dependencies, DependencyInfo{
		Namespace:  shim.Namespace,
		SourceRoot: shim.SourceRoot,
		Status:     "shim",
		ApexTypes:  len(idx.Types) - beforeTypes,
	})
}

func appendArtifactDependency(idx *Index, read func(string) ([]byte, error), dep project.ManagedPackageDependency) {
	artifact, err := packageartifact.ReadJSONWith(read, dep.ArtifactPath)
	if err != nil {
		diag := diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "dependency_load_error",
			Message:  fmt.Sprintf("managed package dependency %s artifact load failed: %v", dep.Namespace, err),
		}
		idx.Diagnostics = append(idx.Diagnostics, diag)
		idx.Dependencies = append(idx.Dependencies, DependencyInfo{
			Namespace:   dep.Namespace,
			SourceRoot:  dep.ArtifactPath,
			Version:     dep.Version,
			Status:      "load_error",
			Diagnostics: []diagnostic.Diagnostic{diag},
		})
		return
	}
	if issues := packageartifact.Validate(artifact); len(issues) > 0 {
		diag := diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "dependency_load_error",
			Message:  fmt.Sprintf("managed package dependency %s artifact invalid: %s", dep.Namespace, strings.Join(issues, "; ")),
		}
		idx.Diagnostics = append(idx.Diagnostics, diag)
		idx.Dependencies = append(idx.Dependencies, DependencyInfo{
			Namespace:   dep.Namespace,
			SourceRoot:  dep.ArtifactPath,
			Version:     dep.Version,
			Status:      "load_error",
			Diagnostics: []diagnostic.Diagnostic{diag},
		})
		return
	}
	namespace := dep.Namespace
	if namespace == "" {
		namespace = artifact.Namespace
	}
	version := dep.Version
	if version == "" {
		version = artifact.Version
	}
	for _, typ := range artifact.ApexTypes {
		idx.Types = append(idx.Types, typeSymbolFromArtifact(namespace, version, artifact.SourceAPIVersion, typ))
	}
	idx.Objects = append(idx.Objects, clearDependencyStandardSnapshotAuthority(artifact.Objects)...)
	idx.CustomMetadataRecords = append(idx.CustomMetadataRecords, artifact.CustomMetadataRecords...)
	idx.CodeIntelSymbols = append(idx.CodeIntelSymbols, artifact.CodeIntelSymbols...)
	idx.CodeIntelUses = append(idx.CodeIntelUses, artifact.CodeIntelUses...)
	idx.Dependencies = append(idx.Dependencies, DependencyInfo{
		Namespace:       namespace,
		SourceRoot:      dep.ArtifactPath,
		Version:         version,
		Status:          dep.Status,
		ApexTypes:       len(artifact.ApexTypes),
		Objects:         len(artifact.Objects),
		Labels:          artifact.Labels,
		StaticResources: artifact.StaticResources,
		Triggers:        artifact.Triggers,
		Flows:           artifact.Flows,
		CaptureSource:   artifact.Capture.Source,
		CaptureOrgID:    artifact.Capture.OrgID,
	})
}

func typeSymbolFromArtifact(namespace, version, sourceAPIVersion string, typ packageartifact.ApexType) TypeSymbol {
	if typ.Namespace == "" {
		typ.Namespace = namespace
	}
	if typ.Version == "" {
		typ.Version = version
	}
	if typ.SourceRoot == "" {
		typ.SourceRoot = namespace
	}
	typ.Dependency = true
	localName, ownerName := typ.Name, ""
	if dot := strings.LastIndexByte(typ.Name, '.'); dot >= 0 {
		localName, ownerName = typ.Name[dot+1:], typ.Name[:dot]
	}
	symbol := TypeSymbol{
		Kind:                typ.Kind,
		Name:                typ.Name,
		LocalName:           localName,
		OwnerName:           ownerName,
		NestingDepth:        strings.Count(typ.Name, "."),
		File:                typ.File,
		Namespace:           typ.Namespace,
		SourceRoot:          typ.SourceRoot,
		Version:             typ.Version,
		EffectiveAPIVersion: apexversion.Execution(sourceAPIVersion),
		Dependency:          typ.Dependency,
		Artifact:            true,
		Modifiers:           append([]string(nil), typ.Modifiers...),
		IsTest:              typ.IsTest,
		SuperClass:          typ.SuperClass,
		Interfaces:          append([]string(nil), typ.Interfaces...),
		Range:               typ.Range,
		Members:             memberSymbolsFromArtifact(typ.Members),
	}
	// Artifact types arrive without source; their signatures may still name
	// gated platform types the project reaches through them.
	noteTypeSymbolSignature(&symbol)
	return symbol
}

func memberSymbolsFromArtifact(members []packageartifact.ApexMember) []MemberSymbol {
	out := make([]MemberSymbol, 0, len(members))
	for _, member := range members {
		out = append(out, MemberSymbol{
			Kind:       member.Kind,
			Name:       member.Name,
			Type:       member.Type,
			Modifiers:  append([]string(nil), member.Modifiers...),
			Parameters: append([]apexast.Parameter(nil), member.Parameters...),
			Accessors:  append([]apexast.Accessor(nil), member.Accessors...),
			IsTest:     member.IsTest,
			Range:      member.Range,
		})
	}
	return out
}

func appendProjectSymbols(idx *Index, parser *apexast.Parser, p project.Project, dependency bool, namespace, version string, seenTypes map[string][]seenTypeSymbol, sources *WorkspaceSources) {
	var sourceRemaps []namespaceremap.Rule
	if dependency {
		sourceRemaps = p.NamespaceRemaps
	}
	for _, file := range projectSymbolFiles(parser, p, dependency, namespace, version, sourceRemaps, sources) {
		if file.Source != nil {
			sources.record(*file.Source)
			sources.recordApexMetadata(*file.Source, file.Metadata)
		}
		if !dependency {
			idx.Diagnostics = append(idx.Diagnostics, file.Diagnostics...)
		}
		for _, sym := range file.Types {
			key := namespaceTypeKey(sym.Namespace, sym.Name)
			currentPackage := p.PackagePathForFile(sym.File)
			if previous, ok := conflictingSeenType(seenTypes[key], currentPackage); ok {
				if !dependency {
					idx.Diagnostics = append(idx.Diagnostics, duplicateDiagnostic(sym, previous.Symbol))
				}
			} else {
				seenTypes[key] = append(seenTypes[key], seenTypeSymbol{Symbol: sym, PackagePath: currentPackage})
			}
			idx.Types = append(idx.Types, sym)
		}
		idx.Triggers = append(idx.Triggers, file.Triggers...)
	}
}

func appendFlowInterviewSymbols(idx *Index, p project.Project, namespace string, dependency bool) {
	for _, flow := range flowInterviewNames(p) {
		name := "Flow.Interview." + flow
		if namespace != "" {
			name = "Flow.Interview." + namespace + "." + flow
		}
		idx.Types = append(idx.Types, TypeSymbol{
			Kind:       apexast.DeclarationClass,
			Name:       name,
			File:       flowInterviewFile(p, flow),
			Dependency: dependency,
			SourceRoot: p.Root,
			SuperClass: "Flow.Interview",
			Members: []MemberSymbol{{
				Kind:      apexast.DeclarationConstructor,
				Name:      flow,
				Modifiers: []string{"public"},
				Parameters: []apexast.Parameter{{
					Name: "inputVariables",
					Type: "Map<String,Object>",
				}},
			}},
		})
	}
}

func flowInterviewNames(p project.Project) []string {
	seen := make(map[string]bool)
	for _, path := range p.FlowFiles {
		name := flowInterviewName(path)
		if name != "" {
			seen[strings.ToLower(name)] = true
		}
	}
	names := make([]string, 0, len(seen))
	for _, path := range p.FlowFiles {
		name := flowInterviewName(path)
		key := strings.ToLower(name)
		if name == "" || !seen[key] {
			continue
		}
		names = append(names, name)
		delete(seen, key)
	}
	sort.Strings(names)
	return names
}

func flowInterviewName(path string) string {
	base := filepath.Base(path)
	for _, suffix := range []string{".flow-meta.xml", ".flow"} {
		if strings.HasSuffix(strings.ToLower(base), suffix) {
			return base[:len(base)-len(suffix)]
		}
	}
	return ""
}

func flowInterviewFile(p project.Project, name string) string {
	for _, path := range p.FlowFiles {
		if strings.EqualFold(flowInterviewName(path), name) {
			return path
		}
	}
	return "<flow>"
}

type projectSymbolFile struct {
	Diagnostics []diagnostic.Diagnostic
	Types       []TypeSymbol
	Triggers    []TriggerSymbol
	Source      *WorkspaceSource
	Metadata    ApexMetadataInput
}

var (
	apexMetadataCaptureHookMu sync.RWMutex
	apexMetadataCaptureHook   func(string)
)

func setApexMetadataCaptureHookForTesting(hook func(string)) func() {
	apexMetadataCaptureHookMu.Lock()
	previous := apexMetadataCaptureHook
	apexMetadataCaptureHook = hook
	apexMetadataCaptureHookMu.Unlock()
	return func() {
		apexMetadataCaptureHookMu.Lock()
		apexMetadataCaptureHook = previous
		apexMetadataCaptureHookMu.Unlock()
	}
}

type apexSourceVersions struct {
	metadata                          []byte
	effective, requested, floorNotice string
	diagnostic                        *string
}

// captureApexMetadataInput reads a source file's companion metadata and
// resolves its effective API version. A version below the checked window
// floor runs at the floor; the returned notice identifies the requested version.
func captureApexMetadataInput(read func(string) ([]byte, error), path, fallback string) (ApexMetadataInput, apexSourceVersions) {
	data, err := read(path + "-meta.xml") // #nosec G304 -- fixed metadata companion for an indexed Apex source.
	input := ApexMetadataInput{}
	versions := apexSourceVersions{effective: fallback, metadata: data}
	if err == nil {
		input = CaptureApexMetadata(data)
		if input.SavedAPIVersion != "" {
			versions.effective = input.SavedAPIVersion
		}
	}
	versions.floorNotice = apexversion.SourceFloorNotice(versions.effective, "")
	versions.requested = versions.effective
	if versions.requested != "" {
		if normalized, err := apexversion.NormalizeSource(versions.requested); err == nil {
			versions.requested = normalized
			versions.effective = normalized
		} else if input.Present {
			versions.diagnostic = &fallback
		}
	}
	if versions.floorNotice != "" {
		versions.effective = apexversion.Execution(versions.effective)
	}
	apexMetadataCaptureHookMu.RLock()
	hook := apexMetadataCaptureHook
	apexMetadataCaptureHookMu.RUnlock()
	if hook != nil {
		hook(path)
	}
	return input, versions
}

func sourceStillMatches(path string, expected [sha256.Size]byte, readers ...func(string) ([]byte, error)) bool {
	read := os.ReadFile
	if len(readers) > 0 {
		read = readers[0]
	}
	data, err := read(path) // #nosec G304 -- source just captured for this index occurrence.
	return err == nil && sha256.Sum256(data) == expected
}

func metadataStillMatches(read func(string) ([]byte, error), path string, expected ApexMetadataInput) bool {
	data, err := read(path + "-meta.xml") // #nosec G304 -- fixed metadata companion for the indexed Apex source.
	if err != nil {
		return !expected.Present && os.IsNotExist(err)
	}
	return expected.Present && sha256.Sum256(data) == expected.Digest
}

func projectSymbolFiles(parser *apexast.Parser, p project.Project, dependency bool, namespace, version string, sourceRemaps []namespaceremap.Rule, sources *WorkspaceSources) []projectSymbolFile {
	p.ApexFiles = p.SelectedApexFiles()
	if len(p.ApexFiles) == 0 {
		return nil
	}
	resolveNamespace := p.SourceNamespaceResolver()
	if len(p.ApexFiles) == 1 {
		fileNamespace := namespace
		if !dependency {
			fileNamespace = resolveNamespace(p.ApexFiles[0], namespace)
		}
		return []projectSymbolFile{projectSymbolFileFromPath(p.ReadFile, p.Inputs() != nil, parser, p.ApexFiles[0], p.Root, p.RequestedSourceVersion(), dependency, fileNamespace, version, sourceRemaps, sources)}
	}
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	if workers > len(p.ApexFiles) {
		workers = len(p.ApexFiles)
	}
	if workers > 8 {
		workers = 8
	}

	type job struct {
		Index int
		Path  string
	}
	type result struct {
		Index int
		File  projectSymbolFile
	}
	jobs := make(chan job)
	results := make(chan result, len(p.ApexFiles))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localParser := apexast.NewParser()
			defer localParser.Close()
			for job := range jobs {
				fileNamespace := namespace
				if !dependency {
					fileNamespace = resolveNamespace(job.Path, namespace)
				}
				results <- result{
					Index: job.Index,
					File:  projectSymbolFileFromPath(p.ReadFile, p.Inputs() != nil, localParser, job.Path, p.Root, p.RequestedSourceVersion(), dependency, fileNamespace, version, sourceRemaps, sources),
				}
			}
		}()
	}
	go func() {
		for i, path := range p.ApexFiles {
			jobs <- job{Index: i, Path: path}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	out := make([]projectSymbolFile, len(p.ApexFiles))
	for result := range results {
		out[result.Index] = result.File
	}
	return out
}

func projectSymbolFileFromPath(read func(string) ([]byte, error), pinned bool, parser *apexast.Parser, path, root, fallbackAPIVersion string, dependency bool, namespace, version string, sourceRemaps []namespaceremap.Rule, sources *WorkspaceSources) projectSymbolFile {
	var out projectSymbolFile
	source, err := sources.load(SourceMetadata{
		RequestedPath:   path,
		Root:            root,
		Namespace:       namespace,
		Version:         version,
		Dependency:      dependency,
		NamespaceRemaps: sourceRemaps,
	})
	if err != nil {
		out.Diagnostics = append(out.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADETYPE000",
			Message:  err.Error(),
			File:     path,
		})
		return out
	}
	out.Source = &source
	metadata, versions := captureApexMetadataInput(read, path, fallbackAPIVersion)
	out.Metadata = metadata
	if versions.floorNotice != "" {
		out.Diagnostics = append(out.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: "GLADEVERSION001", Message: versions.floorNotice, File: path})
	}
	if !sourceStillMatches(path, source.Digest()) || (!pinned && !metadataStillMatches(read, path, out.Metadata)) {
		out.Diagnostics = append(out.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADETYPE001", Message: "Apex source changed while capturing companion metadata", File: path})
		return out
	}
	normalized := source.NormalizedString()
	file := parser.ParseSource(path, normalized)
	out.Diagnostics = append(out.Diagnostics, file.Diagnostics...)
	if hasBlockingParserDiagnostic(file.Diagnostics) {
		return out
	}
	// orchestration_start_observations/org.tsv:5-19 submitted statements
	// as saved classes. Only the ApexClass route rejected the first token.
	// Use the same sidecar snapshot as the version check.
	if len(file.Declarations) == 0 && len(file.Diagnostics) == 0 && !dependency && namespace == "" {
		api, _ := apexversion.Major(metadata.SavedAPIVersion)
		var class struct {
			XMLName xml.Name `xml:"ApexClass"`
		}
		if (api == 62 || api == 67 || api == 68) && xml.Unmarshal(versions.metadata, &class) == nil {
			if d := apexast.MissingDeclarationDiagnostic(path, normalized); d != nil {
				out.Diagnostics = append(out.Diagnostics, *d)
			}
		}
	}
	for _, decl := range file.Declarations {
		switch decl.Kind {
		case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
			for _, sym := range appendTypeSymbolsFromDeclaration(nil, path, decl, "", 0, false) {
				sym.Namespace = namespace
				sym.SourceNamespaceRemaps = append([]namespaceremap.Rule(nil), sourceRemaps...)
				sym.SourceRoot = root
				sym.Version = version
				sym.EffectiveAPIVersion = versions.effective
				sym.RequestedAPIVersion = versions.requested
				sym.DiagnosticAPIVersion = versions.diagnostic
				sym.SourceBacked = true
				sym.Dependency = dependency
				out.Types = append(out.Types, sym)
			}
		case apexast.DeclarationTrigger:
			out.Triggers = append(out.Triggers, TriggerSymbol{
				parsed:                file.TriggerSource(),
				Name:                  decl.Name,
				Namespace:             namespace,
				SourceNamespaceRemaps: append([]namespaceremap.Rule(nil), sourceRemaps...),
				SourceRoot:            root,
				Version:               version,
				EffectiveAPIVersion:   versions.effective,
				RequestedAPIVersion:   versions.requested,
				DiagnosticAPIVersion:  versions.diagnostic,
				SourceBacked:          true,
				ObjectName:            decl.ObjectName,
				Events:                decl.Events,
				File:                  path,
				Dependency:            dependency,
				BodyRange:             decl.BodyRange,
				Range:                 decl.Range,
			})
		}
	}
	return out
}

func hasBlockingParserDiagnostic(diagnostics []diagnostic.Diagnostic) bool {
	for _, diag := range diagnostics {
		switch diag.Code {
		case "APEXPARSE002", "APEXPARSE003":
			continue
		default:
			return true
		}
	}
	return false
}

func namespaceTypeKey(namespace, name string) string {
	if namespace == "" {
		return strings.ToLower(name)
	}
	return strings.ToLower(namespace + "." + name)
}

// A dependency snapshot describes its own org, not the host org. Keep its
// fields but never transfer standard-object completeness to the host index.
func clearDependencyStandardSnapshotAuthority(objects []schema.Object) []schema.Object {
	out := objects
	cloned := false
	for i, object := range objects {
		standardAuthority := storage.IsKnownStandardObject(object.Name) && (object.FieldsComplete || object.CompleteSnapshot)
		if !standardAuthority && !object.FieldSetsComplete {
			continue
		}
		if !cloned {
			out = append([]schema.Object(nil), objects...)
			cloned = true
		}
		if standardAuthority {
			out[i].FieldsComplete = false
			out[i].CompleteSnapshot = false
		}
		out[i].FieldSetsComplete = false
	}
	return out
}

func namespaceDependencySchema(in schema.Schema, namespace string) schema.Schema {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		in.Objects = clearDependencyStandardSnapshotAuthority(in.Objects)
		return in
	}
	out := in
	out.Objects = make([]schema.Object, len(in.Objects))
	for i, object := range in.Objects {
		object.Name = namespaceAPIName(namespace, object.Name)
		// A feed type follows its object into the namespace.
		if object.GeneratedFeedParent != "" && !hasNamespaceToken(object.Name) {
			object.Name = namespace + "__" + object.Name
			object.GeneratedFeedParent = namespaceAPIName(namespace, object.GeneratedFeedParent)
		}
		for j, field := range object.Fields {
			field.Name = namespaceAPIName(namespace, field.Name)
			for k, referenceTo := range field.ReferenceTo {
				field.ReferenceTo[k] = namespaceAPIName(namespace, referenceTo)
			}
			field.RelationshipName = namespaceAPIName(namespace, field.RelationshipName)
			field.ChildRelationshipName = namespaceAPIName(namespace, field.ChildRelationshipName)
			field.SummarizedField = namespaceAPIName(namespace, field.SummarizedField)
			field.SummaryForeignKey = namespaceAPIName(namespace, field.SummaryForeignKey)
			for k, filter := range field.SummaryFilterItems {
				filter.Field = namespaceAPIName(namespace, filter.Field)
				field.SummaryFilterItems[k] = filter
			}
			object.Fields[j] = field
		}
		for j, rule := range object.ValidationRules {
			rule.ErrorDisplayField = namespaceAPIName(namespace, rule.ErrorDisplayField)
			object.ValidationRules[j] = rule
		}
		out.Objects[i] = object
	}
	out.Objects = clearDependencyStandardSnapshotAuthority(out.Objects)
	out.CustomMetadataRecords = make([]schema.CustomMetadataRecord, len(in.CustomMetadataRecords))
	for i, record := range in.CustomMetadataRecords {
		record.ObjectName = namespaceAPIName(namespace, record.ObjectName)
		record.FullName = namespaceMetadataFullName(namespace, record.FullName)
		for j, value := range record.Values {
			value.Field = namespaceAPIName(namespace, value.Field)
			record.Values[j] = value
		}
		out.CustomMetadataRecords[i] = record
	}
	return out
}

func namespaceMetadataFullName(namespace, fullName string) string {
	objectName, developerName, ok := strings.Cut(fullName, ".")
	if !ok {
		return namespaceAPIName(namespace, fullName)
	}
	return namespaceAPIName(namespace, objectName) + "." + developerName
}

func namespaceAPIName(namespace, name string) string {
	if namespace == "" || name == "" || !customAPIName(name) || hasNamespaceToken(name) {
		return name
	}
	return namespace + "__" + name
}

func customAPIName(name string) bool {
	lower := strings.ToLower(name)
	for _, suffix := range []string{"__c", "__r", "__e", "__mdt", "__b"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func hasNamespaceToken(name string) bool {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	return first > 0 && first < last
}

type seenTypeSymbol struct {
	Symbol      TypeSymbol
	PackagePath string
}

func conflictingSeenType(previous []seenTypeSymbol, currentPackage string) (seenTypeSymbol, bool) {
	for _, candidate := range previous {
		if duplicateSymbolsConflict(currentPackage, candidate.PackagePath) {
			return candidate, true
		}
	}
	return seenTypeSymbol{}, false
}

func duplicateSymbolsConflict(currentPackage, previousPackage string) bool {
	if currentPackage != "" && previousPackage != "" && currentPackage != previousPackage {
		return false
	}
	return true
}

func UpdateApexFiles(previous Index, changedPaths, deletedPaths []string) Index {
	idx, err := UpdateApexFilesChecked(previous, changedPaths, deletedPaths)
	if err != nil {
		return incrementalFallbackFailure(previous, err)
	}
	return idx
}

// UpdateApexFilesChecked updates Apex sources and reports an error when the
// authoritative fallback index cannot be loaded.
func UpdateApexFilesChecked(previous Index, changedPaths, deletedPaths []string) (Index, error) {
	return updateApexFilesCheckedWithIdentityOps(previous, changedPaths, deletedPaths, incrementalFileIdentityOps{})
}

// TryUpdateApexFilesChecked applies only an exact incremental update. The
// boolean is false when the caller must reload one authoritative project and
// rebuild from it; no fallback index is returned in that case.
func TryUpdateApexFilesChecked(previous Index, changedPaths, deletedPaths []string) (Index, bool, error) {
	return tryUpdateApexFilesCheckedWithIdentityOps(previous, changedPaths, deletedPaths, incrementalFileIdentityOps{})
}

// TryUpdateApexFilesCheckedWithLoadedProject applies only an exact
// incremental update while reusing an authoritative project already loaded by
// the caller. The boolean is false when the caller must rebuild the complete
// index from p.
func TryUpdateApexFilesCheckedWithLoadedProject(previous Index, changedPaths, deletedPaths []string, p project.Project) (Index, bool, error) {
	identityOps := incrementalIdentityOpsWithDefaults(incrementalFileIdentityOps{})
	if idx, ok := updateApexFilesIncrementalWithLoadedProject(previous, changedPaths, deletedPaths, identityOps, p); ok {
		return idx, true, nil
	}
	return Index{}, false, nil
}

// MatchesProjectIdentity reports whether p has the same configuration and
// dependency identity as the authoritative project used to build idx.
func MatchesProjectIdentity(idx Index, p project.Project) bool {
	return idx.projectIdentity != "" && idx.projectIdentity == incrementalProjectIdentity(p) &&
		p.Root == idx.Project.Root && p.Namespace == idx.Project.Namespace &&
		p.SourceAPIVersion == idx.Project.SourceAPIVersion
}

// MatchesProjectSources reports whether idx is still the exact compilation of
// p's Apex files: p's Apex file set is covered by the index's captured source
// digests and every captured source and Apex metadata sidecar still has its
// captured bytes on disk. MatchesProjectIdentity covers configuration only;
// object and field metadata are not covered here, so a caller reusing idx
// accepts the objects idx carries. Subset indexes and indexes without a
// digest snapshot never match.
func MatchesProjectSources(idx Index, p project.Project) bool {
	if idx.Volatile() || idx.Subset || idx.sourceDigests == nil || !MatchesProjectIdentity(idx, p) {
		return false
	}
	for _, path := range p.ApexFiles {
		if _, ok := idx.sourceDigests.Digest(path); !ok {
			return false
		}
	}
	return ValidateSourceGeneration(idx, idx.sourceDigests) == nil
}

// SameProjectIdentity reports whether two immutable indexes were built from
// the same project configuration and dependency identity.
func SameProjectIdentity(left, right Index) bool {
	return left.projectIdentity != "" && left.projectIdentity == right.projectIdentity
}

// ProjectIdentityDigest returns the immutable private project and dependency
// identity captured by the build that produced idx. The digest deliberately
// does not expose the private identity payload to callers.
func ProjectIdentityDigest(idx Index) ([sha256.Size]byte, bool) {
	if idx.projectIdentity == "" {
		return [sha256.Size]byte{}, false
	}
	return sha256.Sum256([]byte(idx.projectIdentity)), true
}

// SourceCapture identifies one immutable Apex source reader.
type SourceCapture struct{ read func(string) (string, bool) }

// WithCapturedSource binds this copy of the index to immutable Apex source.
func (idx Index) WithCapturedSource(read func(string) (string, bool)) Index {
	idx.SourceCapture = nil
	if read != nil {
		idx.SourceCapture = &SourceCapture{read}
	}
	return idx
}

// CapturedSource returns the index's authoritative Apex source reader, if bound.
func (c *SourceCapture) CapturedSource() func(string) (string, bool) {
	if c == nil {
		return nil
	}
	return c.read
}

// WithBuildSources binds analysis to the Apex bytes used to build this index.
func (idx Index) WithBuildSources(artifacts BuildArtifacts) Index {
	raw := make(map[string]string)
	for _, source := range artifacts.Sources.All() {
		raw[source.metadata.RequestedPath] = source.RawString()
	}
	return idx.WithCapturedSource(func(file string) (string, bool) {
		source, ok := raw[file]
		return source, ok
	})
}

// SourceDigests returns the immutable Apex source digests retained by the build.
func (idx Index) SourceDigests() *SourceDigestSet { return idx.sourceDigests }

// ValidateCapturedApexMetadata compares runtime companions to the index generation.
func (idx Index) ValidateCapturedApexMetadata(inputs map[string]ApexMetadataInput) error {
	for occurrence, expected := range idx.apexMetadataInputs {
		path := occurrence.RequestedPath() + "-meta.xml"
		if actual, ok := inputs[path]; ok && actual != expected {
			return sourceSnapshotMismatch(path, expected.Digest, &actual.Digest, nil)
		}
	}
	return nil
}

// SourceDigest returns the raw source digest retained by the build that
// produced idx. It never reads the filesystem.
func (idx Index) SourceDigest(path string) ([32]byte, bool) {
	return idx.sourceDigests.Digest(path)
}

// RequiresAuthoritativeApexRebuild reports whether the change shape cannot use
// the exact incremental updater without first loading project identity.
func RequiresAuthoritativeApexRebuild(previous Index, changedPaths, deletedPaths []string) bool {
	return !incrementalUpdateShapeSupported(previous, changedPaths, deletedPaths)
}

func updateApexFilesCheckedWithIdentityOps(previous Index, changedPaths, deletedPaths []string, identityOps incrementalFileIdentityOps) (Index, error) {
	idx, exact, p, err := tryUpdateApexFilesCheckedWithLoadedProject(previous, changedPaths, deletedPaths, identityOps)
	if err != nil {
		return Index{}, err
	}
	if exact {
		return idx, nil
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		return Index{}, err
	}
	return Build(p, s), nil
}

func tryUpdateApexFilesCheckedWithIdentityOps(previous Index, changedPaths, deletedPaths []string, identityOps incrementalFileIdentityOps) (Index, bool, error) {
	idx, exact, _, err := tryUpdateApexFilesCheckedWithLoadedProject(previous, changedPaths, deletedPaths, identityOps)
	return idx, exact, err
}

func tryUpdateApexFilesCheckedWithLoadedProject(previous Index, changedPaths, deletedPaths []string, identityOps incrementalFileIdentityOps) (Index, bool, project.Project, error) {
	identityOps = incrementalIdentityOpsWithDefaults(identityOps)
	p, err := identityOps.loadProject(previous.Project.Root)
	if err != nil {
		return Index{}, false, project.Project{}, err
	}
	if idx, ok := updateApexFilesIncrementalWithLoadedProject(previous, changedPaths, deletedPaths, identityOps, p); ok {
		return idx, true, p, nil
	}
	return Index{}, false, p, nil
}

func incrementalFallbackFailure(previous Index, err error) Index {
	idx := previous
	idx.Diagnostics = append(append([]diagnostic.Diagnostic(nil), previous.Diagnostics...), diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADETYPE000",
		Message:  fmt.Sprintf("incremental fallback build failed: %v", err),
	})
	return idx
}

type incrementalFileIdentityOps struct {
	readSource  func(string) ([]byte, error)
	stat        func(string) (os.FileInfo, error)
	lstat       func(string) (os.FileInfo, error)
	sameFile    func(os.FileInfo, os.FileInfo) bool
	loadProject func(string) (project.Project, error)
}

func incrementalIdentityOpsWithDefaults(identityOps incrementalFileIdentityOps) incrementalFileIdentityOps {
	if identityOps.readSource == nil {
		identityOps.readSource = os.ReadFile
	}
	if identityOps.stat == nil {
		identityOps.stat = os.Stat
	}
	if identityOps.lstat == nil {
		identityOps.lstat = os.Lstat
	}
	if identityOps.sameFile == nil {
		identityOps.sameFile = os.SameFile
	}
	if identityOps.loadProject == nil {
		identityOps.loadProject = project.Load
	}
	return identityOps
}

type incrementalSourceMetadata struct {
	namespace       string
	namespaceRemaps []namespaceremap.Rule
	root            string
	version         string
	apiVersion      string
	dependency      bool
}

type incrementalSourceOwner struct {
	project         project.Project
	metadata        incrementalSourceMetadata
	dependencyIndex int
	supported       bool
}

type incrementalResolvedSource struct {
	owner       incrementalSourceOwner
	path        string
	packagePath string
}

type incrementalProjectConfigIdentity struct {
	DataWeaveSymbolInputs     map[string]string `json:",omitempty"`
	Root                      string
	Namespace                 string
	SourceNamespaces          []string
	SourceNamespaceRoots      map[string]string
	SourceAPIVersion          string
	RequestedSourceAPIVersion string
	PackageDirectories        []project.PackageDirectory
	NamespaceRemaps           []namespaceremap.Rule
	ApexSourceSelection       []string
}

type incrementalManagedDependencyIdentity struct {
	Namespace    string
	SourceRoot   string
	ArtifactPath string
	Version      string
	Status       string
	Project      *incrementalProjectConfigIdentity
}

type incrementalPackageShimIdentity struct {
	Namespace  string
	SourceRoot string
	Status     string
	Project    *incrementalProjectConfigIdentity
}

type incrementalProjectIdentityLedger struct {
	SlackMetadataDigests  map[string]string `json:"slackMetadataDigests,omitempty"`
	OrgShapeFeatures      []string
	VisualforcePageNames  []string
	VisualforcePagesKnown bool
	CustomLabelNames      []string
	LabelNamespaces       []string `json:",omitempty"`
	CustomLabelsKnown     bool
	Project               incrementalProjectConfigIdentity
	ManagedDependencies   []incrementalManagedDependencyIdentity
	PackageShims          []incrementalPackageShimIdentity
	DependencyDiagnostics []project.DependencyDiagnostic
	// EmailServiceDigests binds the index warnings to the setup file contents.
	EmailServiceDigests map[string]string
	// PermissionMutingDigests binds the muting deploy rejections to the
	// muting permission set and group file contents.
	PermissionMutingDigests map[string]string `json:",omitempty"`
	// FlowVersionShapes binds the cached index to version-dependent Flow properties.
	FlowVersionShapes map[string]project.FlowVersionShape `json:",omitempty"`
	// AccountSharingReasonShapes binds the Account sharing reason deploy
	// rejections to the declared reason names.
	AccountSharingReasonShapes map[string]string `json:",omitempty"`
}

// standardSharingReasonDiagnosticCode marks an Account sharing reason that
// native deployment rejects (project.StandardSharingReasonRejections).
const standardSharingReasonDiagnosticCode = "GLADESHAREREASON001"

// permissionMutingDiagnosticCode marks a muting permission set or group that
// native deployment rejects.
const permissionMutingDiagnosticCode = "GLADEPERMMUTE001"

func permissionMutingDigests(p project.Project) map[string]string {
	files := project.PermissionMutingMetadataFiles(p)
	if len(files) == 0 {
		return nil
	}
	digests := make(map[string]string, len(files))
	for _, path := range files {
		data, err := p.ReadFile(path)
		if err != nil {
			digests[path] = "unreadable"
			continue
		}
		digests[path] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	return digests
}

func emailServiceDigests(p project.Project) map[string]string {
	files := project.EmailServiceMetadataFiles(p)
	if len(files) == 0 {
		return nil
	}
	// Handler resolution depends on which Apex files exist, so key each
	// digest on the referenced handler name and whether it is declared.
	handlers := map[string]string{}
	services, _ := project.LoadEmailServicesTolerant(p, nil)
	for _, service := range services {
		handlers[service.SourceFile] = fmt.Sprintf("|handler=%s:%t", service.ApexClass, service.HandlerDeclared)
	}
	digests := make(map[string]string, len(files))
	for _, path := range files {
		data, err := p.ReadFile(path)
		if err != nil {
			digests[path] = "unreadable"
			continue
		}
		sum := sha256.Sum256(data)
		digests[path] = fmt.Sprintf("%x%s", sum, handlers[path])
	}
	return digests
}

func incrementalProjectConfigForIdentity(p project.Project) incrementalProjectConfigIdentity {
	var selection []string
	if selected := p.SelectedApexFiles(); len(selected) != len(p.ApexFiles) {
		selection = selected
	}
	return incrementalProjectConfigIdentity{
		DataWeaveSymbolInputs:     dataWeaveSymbolInputs(p),
		Root:                      p.Root,
		Namespace:                 p.Namespace,
		SourceNamespaces:          p.SourceNamespaces,
		SourceNamespaceRoots:      p.SourceNamespaceRoots,
		SourceAPIVersion:          p.SourceAPIVersion,
		RequestedSourceAPIVersion: p.RequestedSourceVersion(),
		PackageDirectories:        p.PackageDirectories,
		NamespaceRemaps:           p.NamespaceRemaps,
		ApexSourceSelection:       selection,
	}
}

// The org shape belongs to the effective project, so dependency views that
// deploy into the same org contribute their declared and evidenced features.
func capturedOrgShapeFeatures(p project.Project) []string {
	if p.Root == "" {
		return nil
	}
	features := append([]string(nil), project.StandardFieldPolicyFeatures(p)...)
	features = append(features, project.StaticOnlyShapeFeatures(p)...)
	sort.Strings(features)
	return features
}

func incrementalProjectIdentity(p project.Project) string {
	labelNames, labelsKnown := projectCustomLabels(p)
	labelNamespaces := p.ManagedLabelNamespaces()
	return incrementalProjectIdentityWithFeatures(p, capturedOrgShapeFeatures(p), labelNames, labelNamespaces, labelsKnown, project.FlowVersionShapes(p, nil))
}

func incrementalProjectIdentityWithFeatures(p project.Project, features, labelNames, labelNamespaces []string, labelsKnown bool, flowShapes map[string]project.FlowVersionShape) string {
	ledger := incrementalProjectIdentityLedger{
		SlackMetadataDigests:       slackMetadataDigests(p),
		OrgShapeFeatures:           features,
		VisualforcePageNames:       projectVisualforcePageNames(p),
		VisualforcePagesKnown:      projectVisualforcePagesKnown(p),
		CustomLabelNames:           labelNames,
		LabelNamespaces:            labelNamespaces,
		CustomLabelsKnown:          labelsKnown,
		Project:                    incrementalProjectConfigForIdentity(p),
		DependencyDiagnostics:      p.DependencyDiagnostics,
		EmailServiceDigests:        emailServiceDigests(p),
		PermissionMutingDigests:    permissionMutingDigests(p),
		FlowVersionShapes:          flowShapes,
		AccountSharingReasonShapes: project.AccountSharingReasonShapes(p, nil),
	}
	for _, dep := range p.ManagedPackageDependencies {
		identity := incrementalManagedDependencyIdentity{
			Namespace:    dep.Namespace,
			SourceRoot:   dep.SourceRoot,
			ArtifactPath: dep.ArtifactPath,
			Version:      dep.Version,
			Status:       dep.Status,
		}
		if dep.Project != nil {
			projectIdentity := incrementalProjectConfigForIdentity(*dep.Project)
			identity.Project = &projectIdentity
		}
		ledger.ManagedDependencies = append(ledger.ManagedDependencies, identity)
	}
	for _, shim := range p.PackageShims {
		identity := incrementalPackageShimIdentity{
			Namespace:  shim.Namespace,
			SourceRoot: shim.SourceRoot,
			Status:     shim.Status,
		}
		if shim.Project != nil {
			projectIdentity := incrementalProjectConfigForIdentity(*shim.Project)
			identity.Project = &projectIdentity
		}
		ledger.PackageShims = append(ledger.PackageShims, identity)
	}
	data, err := json.Marshal(ledger)
	if err != nil {
		return ""
	}
	return string(data)
}

func cloneIncrementalNamespaceRemaps(in []namespaceremap.Rule) []namespaceremap.Rule {
	if in == nil {
		return nil
	}
	out := make([]namespaceremap.Rule, len(in))
	copy(out, in)
	return out
}

func sameIncrementalSourceMetadata(left, right incrementalSourceMetadata) bool {
	if left.namespace != right.namespace || left.root != right.root || left.version != right.version || left.apiVersion != right.apiVersion || left.dependency != right.dependency || len(left.namespaceRemaps) != len(right.namespaceRemaps) {
		return false
	}
	for i := range left.namespaceRemaps {
		if left.namespaceRemaps[i] != right.namespaceRemaps[i] {
			return false
		}
	}
	return true
}

func incrementalSourceOwners(previous Index, p project.Project) ([]incrementalSourceOwner, bool) {
	if previous.projectIdentity == "" || previous.projectIdentity != incrementalProjectIdentity(p) || p.Root != previous.Project.Root || p.Namespace != previous.Project.Namespace || p.SourceAPIVersion != previous.Project.SourceAPIVersion {
		return nil, false
	}
	owners := []incrementalSourceOwner{{
		project: p,
		metadata: incrementalSourceMetadata{
			namespace:  p.Namespace,
			root:       p.Root,
			apiVersion: p.RequestedSourceVersion(),
		},
		dependencyIndex: -1,
		supported:       true,
	}}
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		dependencyIndex := -1
		for i, info := range previous.Dependencies {
			if info.Namespace != dep.Namespace || info.SourceRoot != dep.SourceRoot || info.Version != dep.Version || info.Status != dep.Status {
				continue
			}
			if dependencyIndex != -1 {
				return nil, false
			}
			dependencyIndex = i
		}
		owners = append(owners, incrementalSourceOwner{
			project: *dep.Project,
			metadata: incrementalSourceMetadata{
				namespace:       dep.Namespace,
				namespaceRemaps: cloneIncrementalNamespaceRemaps(dep.Project.NamespaceRemaps),
				root:            dep.Project.Root,
				version:         dep.Version,
				apiVersion:      dep.Project.RequestedSourceVersion(),
				dependency:      true,
			},
			dependencyIndex: dependencyIndex,
			supported:       dependencyIndex != -1,
		})
	}
	for _, shim := range p.PackageShims {
		if shim.Status != "loaded" || shim.Project == nil {
			continue
		}
		owners = append(owners, incrementalSourceOwner{
			project: *shim.Project,
			metadata: incrementalSourceMetadata{
				namespace:  shim.Namespace,
				root:       shim.Project.Root,
				apiVersion: shim.Project.RequestedSourceVersion(),
				dependency: true,
			},
			dependencyIndex: -1,
			supported:       false,
		})
	}
	return owners, true
}

func resolveIncrementalSource(owners []incrementalSourceOwner, path string, requireListed bool) (incrementalResolvedSource, bool) {
	key := cleanFilePath(path)
	var matches []incrementalResolvedSource
	for _, owner := range owners {
		listedPath := ""
		for _, apexPath := range owner.project.SelectedApexFiles() {
			if cleanFilePath(apexPath) == key {
				if listedPath != "" && listedPath != apexPath {
					return incrementalResolvedSource{}, false
				}
				listedPath = apexPath
			}
		}
		if requireListed && listedPath == "" {
			continue
		}
		if !requireListed && listedPath != "" {
			return incrementalResolvedSource{}, false
		}
		packagePath := ""
		deepestRoot := ""
		deepestMatches := 0
		for _, pkg := range owner.project.PackageDirectories {
			if pkg.Path == "" {
				continue
			}
			root := cleanFilePath(filepath.Join(owner.project.Root, filepath.FromSlash(pkg.Path)))
			if key != root && !strings.HasPrefix(key, root+string(os.PathSeparator)) {
				continue
			}
			switch {
			case len(root) > len(deepestRoot):
				deepestRoot = root
				deepestMatches = 1
				packagePath = filepath.ToSlash(filepath.Clean(pkg.Path))
			case len(root) == len(deepestRoot):
				deepestMatches++
			}
		}
		if deepestMatches == 0 {
			continue
		}
		if deepestMatches != 1 {
			return incrementalResolvedSource{}, false
		}
		if listedPath == "" {
			listedPath = path
		}
		if !owner.metadata.dependency {
			owner.metadata.namespace = owner.project.SourceNamespaceForFile(listedPath, owner.metadata.namespace)
		}
		matches = append(matches, incrementalResolvedSource{owner: owner, path: listedPath, packagePath: packagePath})
	}
	if len(matches) != 1 || !matches[0].owner.supported {
		return incrementalResolvedSource{}, false
	}
	return matches[0], true
}

func updateApexFilesIncremental(previous Index, changedPaths, deletedPaths []string) (Index, bool) {
	return updateApexFilesIncrementalWithIdentityOps(previous, changedPaths, deletedPaths, incrementalFileIdentityOps{})
}

func updateApexFilesIncrementalWithIdentityOps(previous Index, changedPaths, deletedPaths []string, identityOps incrementalFileIdentityOps) (idx Index, ok bool) {
	if !incrementalUpdateShapeSupported(previous, changedPaths, deletedPaths) {
		return Index{}, false
	}
	identityOps = incrementalIdentityOpsWithDefaults(identityOps)
	p, err := identityOps.loadProject(previous.Project.Root)
	if err != nil {
		return Index{}, false
	}
	return updateApexFilesIncrementalWithLoadedProject(previous, changedPaths, deletedPaths, identityOps, p)
}

func incrementalUpdateShapeSupported(previous Index, changedPaths, deletedPaths []string) bool {
	if len(previous.Diagnostics) != 0 {
		return false
	}
	deleted := pathSet(deletedPaths)
	changed := pathSet(changedPaths)
	if len(changed) > 1 || len(deleted) > 1 || len(changed)+len(deleted) == 0 {
		return false
	}
	for key := range changed {
		if deleted[key] {
			return false
		}
	}
	return true
}

func updateApexFilesIncrementalWithLoadedProject(previous Index, changedPaths, deletedPaths []string, identityOps incrementalFileIdentityOps, p project.Project) (idx Index, ok bool) {
	if !incrementalUpdateShapeSupported(previous, changedPaths, deletedPaths) {
		return Index{}, false
	}
	deleted := pathSet(deletedPaths)
	changed := pathSet(changedPaths)
	owners, ownersOK := incrementalSourceOwners(previous, p)
	if !ownersOK {
		return Index{}, false
	}
	var changedSource incrementalResolvedSource
	var deletedSource incrementalResolvedSource
	if len(changed) == 1 {
		for path := range changed {
			var resolved bool
			changedSource, resolved = resolveIncrementalSource(owners, path, true)
			if !resolved {
				return Index{}, false
			}
		}
	}
	if len(deleted) == 1 {
		for path := range deleted {
			if _, err := identityOps.lstat(path); !os.IsNotExist(err) {
				return Index{}, false
			}
			var resolved bool
			deletedSource, resolved = resolveIncrementalSource(owners, path, false)
			if !resolved {
				return Index{}, false
			}
		}
	}
	if len(changed) == 1 && len(deleted) == 1 {
		if !sameIncrementalSourceMetadata(changedSource.owner.metadata, deletedSource.owner.metadata) || changedSource.packagePath != deletedSource.packagePath || !strings.EqualFold(filepath.Ext(changedSource.path), filepath.Ext(deletedSource.path)) {
			return Index{}, false
		}
	}

	idx = Index{
		Project:               previous.Project,
		Objects:               previous.Objects,
		VisualforcePageNames:  previous.VisualforcePageNames,
		VisualforcePagesKnown: previous.VisualforcePagesKnown,
		CustomLabelNames:      previous.CustomLabelNames,
		labelNamespaces:       previous.labelNamespaces,
		SourceNamespaces:      previous.SourceNamespaces,
		CustomLabelsKnown:     previous.CustomLabelsKnown,
		OrgShapeFeatures:      previous.OrgShapeFeatures,
		CustomMetadataRecords: previous.CustomMetadataRecords,
		CodeIntelSymbols:      previous.CodeIntelSymbols,
		CodeIntelUses:         previous.CodeIntelUses,
		Dependencies:          previous.Dependencies,
		projectIdentity:       previous.projectIdentity,
		sourceDigests:         previous.sourceDigests,
		apexMetadataInputs:    cloneApexMetadataInputs(previous.apexMetadataInputs),
		slackCatalog:          previous.slackCatalog,
	}
	idx.Project.ProfilePermissionSetLabelsByName = p.ProfilePermissionSetLabelsByName
	for path := range deleted {
		idx.sourceDigests = idx.sourceDigests.withoutSource(path)
		idx.apexMetadataInputs = cloneApexMetadataInputsWithoutSource(idx.apexMetadataInputs, path)
	}
	identityPathByRequestedKey := make(map[string]string)
	ambiguousIdentity := false
	recordFileIdentity := func(key, path string) {
		if len(changed) == 0 {
			return
		}
		if existing, exists := identityPathByRequestedKey[key]; exists {
			if existing != path {
				ambiguousIdentity = true
			}
			return
		}
		identityPathByRequestedKey[key] = path
	}
	sameTypeMetadata := func(typ TypeSymbol, metadata incrementalSourceMetadata) bool {
		return typ.Namespace == metadata.namespace && typ.SourceRoot == metadata.root && typ.Version == metadata.version && typ.Dependency == metadata.dependency && reflect.DeepEqual(typ.SourceNamespaceRemaps, metadata.namespaceRemaps)
	}
	sameTriggerMetadata := func(trigger TriggerSymbol, metadata incrementalSourceMetadata) bool {
		return trigger.Namespace == metadata.namespace && trigger.SourceRoot == metadata.root && trigger.Version == metadata.version && trigger.Dependency == metadata.dependency && reflect.DeepEqual(trigger.SourceNamespaceRemaps, metadata.namespaceRemaps)
	}
	knownChanged := false
	knownDeleted := false
	oldChangedTypes := 0
	oldDeletedTypes := 0
	oldChangedTriggers := 0
	oldDeletedTriggers := 0
	previousTriggerKeys := make(map[string]bool, len(previous.Triggers))
	for _, trigger := range previous.Triggers {
		key := namespaceTypeKey(trigger.Namespace, trigger.Name)
		if previousTriggerKeys[key] {
			return Index{}, false
		}
		previousTriggerKeys[key] = true
	}
	for _, typ := range previous.Types {
		key := cleanFilePath(typ.File)
		isSource := typ.HasSourceSnapshot()
		if !deleted[key] && isSource {
			recordFileIdentity(key, typ.File)
		}
		if changed[key] {
			if !isSource || !sameTypeMetadata(typ, changedSource.owner.metadata) {
				return Index{}, false
			}
			knownChanged = true
			oldChangedTypes++
		}
		if deleted[key] {
			if !isSource || !sameTypeMetadata(typ, deletedSource.owner.metadata) {
				return Index{}, false
			}
			knownDeleted = true
			oldDeletedTypes++
		}
	}
	for _, trigger := range previous.Triggers {
		key := cleanFilePath(trigger.File)
		isSource := trigger.HasSourceSnapshot()
		if !deleted[key] && isSource {
			recordFileIdentity(key, trigger.File)
		}
		if changed[key] {
			if !isSource || !sameTriggerMetadata(trigger, changedSource.owner.metadata) {
				return Index{}, false
			}
			knownChanged = true
			oldChangedTriggers++
		}
		if deleted[key] {
			if !isSource || !sameTriggerMetadata(trigger, deletedSource.owner.metadata) {
				return Index{}, false
			}
			knownDeleted = true
			oldDeletedTriggers++
		}
	}
	if len(deleted) == 1 && !knownDeleted {
		return Index{}, false
	}
	if len(changed) == 1 && len(deleted) == 1 && knownChanged {
		return Index{}, false
	}
	if len(changed) == 1 {
		key := cleanFilePath(changedSource.path)
		recordFileIdentity(key, changedSource.path)
		if ambiguousIdentity {
			return Index{}, false
		}
		identityByRequestedKey := make(map[string]os.FileInfo, len(identityPathByRequestedKey))
		for requestedKey, path := range identityPathByRequestedKey {
			info, err := identityOps.stat(path)
			if err != nil {
				return Index{}, false
			}
			identityByRequestedKey[requestedKey] = info
		}
		identity, exists := identityByRequestedKey[key]
		if !exists {
			return Index{}, false
		}
		for requestedKey, candidateIdentity := range identityByRequestedKey {
			if requestedKey != key && identityOps.sameFile(identity, candidateIdentity) {
				return Index{}, false
			}
		}
	}

	seenTriggers := make(map[string]bool, len(previous.Triggers)+1)
	for _, trigger := range previous.Triggers {
		if deleted[cleanFilePath(trigger.File)] || changed[cleanFilePath(trigger.File)] {
			continue
		}
		seenTriggers[namespaceTypeKey(trigger.Namespace, trigger.Name)] = true
		idx.Triggers = append(idx.Triggers, trigger)
	}
	var replacementTypes []TypeSymbol
	newTriggers := 0
	if len(changed) == 1 {
		path := changedSource.path
		data, err := identityOps.readSource(path)
		if err != nil {
			return Index{}, false
		}
		idx.sourceDigests = idx.sourceDigests.withSourceDigest(path, data)
		metadata := changedSource.owner.metadata
		capturedMetadata, versions := captureApexMetadataInput(os.ReadFile, path, metadata.apiVersion)
		if versions.floorNotice != "" {
			idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: "GLADEVERSION001", Message: versions.floorNotice, File: path})
		}
		if !sourceStillMatches(path, sha256.Sum256(data), identityOps.readSource) {
			return Index{}, false
		}
		if !metadataStillMatches(os.ReadFile, path, capturedMetadata) {
			return Index{}, false
		}
		if idx.apexMetadataInputs == nil {
			idx.apexMetadataInputs = make(map[SourceOccurrenceKey]ApexMetadataInput)
		}
		idx.apexMetadataInputs[sourceOccurrenceKeyForMetadata(SourceMetadata{RequestedPath: path, Root: metadata.root, Namespace: metadata.namespace, Version: metadata.version, Dependency: metadata.dependency, NamespaceRemaps: metadata.namespaceRemaps})] = capturedMetadata
		source := project.NormalizeApexNamespaceTokens(string(data), metadata.namespace)
		source = namespaceremap.ApplySource(metadata.namespaceRemaps, source)
		parser := apexast.NewParser()
		file := parser.ParseSource(path, source)
		parser.Close()
		if len(file.Diagnostics) > 0 {
			return Index{}, false
		}
		for _, decl := range file.Declarations {
			switch decl.Kind {
			case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
				replacementTypes = appendTypeSymbolsFromDeclaration(replacementTypes, path, decl, "", 0, false)
			case apexast.DeclarationTrigger:
				trigger := TriggerSymbol{
					parsed:                file.TriggerSource(),
					Name:                  decl.Name,
					Namespace:             metadata.namespace,
					SourceNamespaceRemaps: cloneIncrementalNamespaceRemaps(metadata.namespaceRemaps),
					SourceRoot:            metadata.root,
					Version:               metadata.version,
					EffectiveAPIVersion:   versions.effective,
					RequestedAPIVersion:   versions.requested,
					DiagnosticAPIVersion:  versions.diagnostic,
					SourceBacked:          true,
					ObjectName:            decl.ObjectName,
					Events:                decl.Events,
					File:                  path,
					Dependency:            metadata.dependency,
					BodyRange:             decl.BodyRange,
					Range:                 decl.Range,
				}
				triggerKey := namespaceTypeKey(trigger.Namespace, trigger.Name)
				if seenTriggers[triggerKey] {
					return Index{}, false
				}
				seenTriggers[triggerKey] = true
				idx.Triggers = append(idx.Triggers, trigger)
				newTriggers++
			}
		}
		for i := range replacementTypes {
			sym := &replacementTypes[i]
			sym.Namespace = metadata.namespace
			sym.SourceNamespaceRemaps = cloneIncrementalNamespaceRemaps(metadata.namespaceRemaps)
			sym.SourceRoot = metadata.root
			sym.Version = metadata.version
			sym.EffectiveAPIVersion = versions.effective
			sym.RequestedAPIVersion = versions.requested
			sym.DiagnosticAPIVersion = versions.diagnostic
			sym.SourceBacked = true
			sym.Dependency = metadata.dependency
		}
		extension := strings.ToLower(filepath.Ext(path))
		if extension == ".cls" {
			if len(replacementTypes) == 0 || newTriggers != 0 {
				return Index{}, false
			}
		} else if extension == ".trigger" {
			if len(replacementTypes) != 0 || newTriggers != 1 {
				return Index{}, false
			}
		} else {
			return Index{}, false
		}
	}
	newTypes := len(replacementTypes)
	if len(changed) == 1 && len(deleted) == 0 && knownChanged && changedSource.owner.metadata.dependency && oldChangedTypes != newTypes {
		return Index{}, false
	}
	if len(changed) == 1 && len(deleted) == 0 && knownChanged && oldChangedTriggers != newTriggers {
		return Index{}, false
	}
	if len(changed) == 1 && len(deleted) == 1 && (oldDeletedTypes != newTypes || oldDeletedTriggers != newTriggers) {
		return Index{}, false
	}
	dependencyIndex := -1
	dependencyTypeDelta := 0
	if len(changed) == 1 && changedSource.owner.metadata.dependency {
		dependencyIndex = changedSource.owner.dependencyIndex
		dependencyTypeDelta += newTypes - oldChangedTypes
	}
	if len(deleted) == 1 && deletedSource.owner.metadata.dependency {
		if dependencyIndex != -1 && dependencyIndex != deletedSource.owner.dependencyIndex {
			return Index{}, false
		}
		dependencyIndex = deletedSource.owner.dependencyIndex
		dependencyTypeDelta -= oldDeletedTypes
	}
	if dependencyTypeDelta != 0 {
		if dependencyIndex < 0 || dependencyIndex >= len(previous.Dependencies) || previous.Dependencies[dependencyIndex].ApexTypes+dependencyTypeDelta < 0 {
			return Index{}, false
		}
		idx.Dependencies = append([]DependencyInfo(nil), previous.Dependencies...)
		idx.Dependencies[dependencyIndex].ApexTypes += dependencyTypeDelta
	}
	retainedTypes := len(previous.Types) - oldChangedTypes - oldDeletedTypes
	idx.Types = replacementTypes
	if retainedTypes > 0 {
		// The parsed replacement can have a different number of types.
		idx.Types = append(make([]TypeSymbol, 0, retainedTypes+newTypes), replacementTypes...)
	}
	seenTypes := make(map[string]struct{}, retainedTypes+newTypes)
	for _, typ := range replacementTypes {
		key := namespaceTypeKey(typ.Namespace, typ.Name)
		if _, exists := seenTypes[key]; exists {
			return Index{}, false
		}
		seenTypes[key] = struct{}{}
	}
	for _, typ := range previous.Types {
		key := cleanFilePath(typ.File)
		if deleted[key] || changed[key] {
			continue
		}
		typeKey := namespaceTypeKey(typ.Namespace, typ.Name)
		if _, exists := seenTypes[typeKey]; exists {
			return Index{}, false
		}
		seenTypes[typeKey] = struct{}{}
		idx.Types = append(idx.Types, typ)
	}
	// Equal keys retain their existing order; duplicate incremental inputs
	// fall back to a full build before reaching this sort.
	sort.SliceStable(idx.Types, func(i, j int) bool {
		if idx.Types[i].Namespace != idx.Types[j].Namespace {
			return idx.Types[i].Namespace < idx.Types[j].Namespace
		}
		return idx.Types[i].Name < idx.Types[j].Name
	})
	sort.Slice(idx.Triggers, func(i, j int) bool {
		if idx.Triggers[i].Namespace != idx.Triggers[j].Namespace {
			return idx.Triggers[i].Namespace < idx.Triggers[j].Namespace
		}
		return idx.Triggers[i].Name < idx.Triggers[j].Name
	})
	return idx, true
}

func cloneApexMetadataInputs(in map[SourceOccurrenceKey]ApexMetadataInput) map[SourceOccurrenceKey]ApexMetadataInput {
	out := make(map[SourceOccurrenceKey]ApexMetadataInput, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func cloneApexMetadataInputsWithoutSource(in map[SourceOccurrenceKey]ApexMetadataInput, path string) map[SourceOccurrenceKey]ApexMetadataInput {
	cleaned := cleanFilePath(path)
	out := make(map[SourceOccurrenceKey]ApexMetadataInput, len(in))
	for key, value := range in {
		if cleanFilePath(key.requestedPath) == cleaned {
			continue
		}
		out[key] = value
	}
	return out
}

func (idx Index) HasErrors() bool {
	for _, diag := range idx.Diagnostics {
		if diag.Severity == diagnostic.Error {
			return true
		}
	}
	return false
}

func pathSet(paths []string) map[string]bool {
	out := make(map[string]bool, len(paths))
	for _, path := range paths {
		out[cleanFilePath(path)] = true
	}
	return out
}

func cleanFilePath(path string) string {
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	return filepath.Clean(path)
}

func appendTypeSymbolsFromDeclaration(out []TypeSymbol, path string, decl apexast.Declaration, parent string, parentDepth int, parentIsTest bool) []TypeSymbol {
	sym := typeSymbolFromDeclaration(path, decl, parent, parentDepth, parentIsTest)
	sym.SuperClass = decl.SuperClass
	sym.Interfaces = append([]string(nil), decl.Interfaces...)
	out = append(out, sym)
	for _, member := range decl.Members {
		switch member.Kind {
		case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
			out = appendTypeSymbolsFromDeclaration(out, path, member, sym.Name, sym.NestingDepth, sym.IsTest)
		}
	}
	return out
}

func typeSymbolFromDeclaration(path string, decl apexast.Declaration, parent string, parentDepth int, parentIsTest bool) TypeSymbol {
	localName := decl.Name
	name := localName
	ownerName := ""
	nestingDepth := 0
	if parent != "" {
		name = parent + "." + localName
		ownerName = parent
		nestingDepth = parentDepth + 1
	}
	sym := TypeSymbol{
		Kind:           decl.Kind,
		Name:           name,
		LocalName:      localName,
		OwnerName:      ownerName,
		NestingDepth:   nestingDepth,
		File:           path,
		SourceBacked:   true,
		Modifiers:      decl.Modifiers,
		Annotations:    decl.Annotations,
		TypeParameters: append([]string(nil), decl.TypeParameters...),
		IsTest:         parentIsTest || hasTestModifier(decl.Modifiers),
		Range:          decl.Range,
	}
	for _, member := range decl.Members {
		if member.Name == "" {
			continue
		}
		if member.Kind == apexast.DeclarationMethod && hasModifier(member.Modifiers, "testmethod") {
			sym.IsTest = true
		}
		sym.Members = append(sym.Members, MemberSymbol{
			Kind:        member.Kind,
			Name:        member.Name,
			Type:        member.Type,
			Modifiers:   member.Modifiers,
			Annotations: member.Annotations,
			Parameters:  member.Parameters,
			Accessors:   member.Accessors,
			HasBody:     member.HasBody,
			BodyRange:   member.BodyRange,
			IsTest:      hasTestModifier(member.Modifiers) || (member.Kind == apexast.DeclarationMethod && hasModifier(member.Modifiers, "testmethod")),
			Range:       member.Range,
		})
	}
	return sym
}

func hasTestModifier(modifiers []string) bool {
	for _, modifier := range modifiers {
		normalized := strings.ToLower(strings.TrimPrefix(modifier, "@"))
		if i := strings.IndexByte(normalized, '('); i >= 0 {
			normalized = normalized[:i]
		}
		if normalized == "istest" {
			return true
		}
	}
	return false
}

func hasModifier(modifiers []string, expected string) bool {
	for _, modifier := range modifiers {
		if strings.EqualFold(modifier, expected) {
			return true
		}
	}
	return false
}

func duplicateDiagnostic(current, previous TypeSymbol) diagnostic.Diagnostic {
	severity := diagnostic.Warning
	if sameOwnerDuplicate(current, previous) {
		severity = diagnostic.Error
	}
	return diagnostic.Diagnostic{
		Severity: severity,
		Code:     "GLADETYPE001",
		Message:  fmt.Sprintf("duplicate top-level symbol %q; first seen in %s", current.Name, previous.File),
		File:     current.File,
		Range:    &current.Range,
	}
}

func sameOwnerDuplicate(current, previous TypeSymbol) bool {
	if cleanFilePath(current.File) != cleanFilePath(previous.File) {
		return false
	}
	return strings.EqualFold(current.OwnerName, previous.OwnerName)
}

const triggerIdentity = "@trigger:"

// TriggerOwner is a lexical owner that no Apex class can declare.
func TriggerOwner(namespace, name string) string {
	return triggerIdentity + namespace + ":" + name
}

// TriggerTypeOwner returns the key even when the registry qualified the class.
func TriggerTypeOwner(key string) (string, bool) {
	start := strings.Index(key, triggerIdentity)
	if start < 0 {
		return "", false
	}
	owner, _, nested := strings.Cut(key[start:], ".")
	return owner, nested
}

// TriggerDisplayName keeps the registry key out of Apex names and frames.
func TriggerDisplayName(key string) string {
	// A signature or diagnostic can contain several lexical owners.
	for {
		before, rest, ok := strings.Cut(key, triggerIdentity)
		if !ok {
			return key
		}
		_, name, found := strings.Cut(rest, ":")
		if !found {
			return key
		}
		key = before + name
	}
}

// TriggerMemberTypes returns a temporary outer symbol and its nested types.
// They belong to the trigger's lexical scope, never the project index.
func TriggerMemberTypes(trigger TriggerSymbol, owner string, members []apexast.Declaration) []TypeSymbol {
	if len(members) == 0 {
		return nil
	}
	outer := apexast.Declaration{Kind: apexast.DeclarationClass, Name: owner, Range: trigger.Range, Members: members}
	types := appendTypeSymbolsFromDeclaration(nil, trigger.File, outer, "", 0, false)
	for i := range types {
		t := &types[i]
		t.Namespace, t.SourceRoot, t.Dependency = trigger.Namespace, trigger.SourceRoot, trigger.Dependency
		t.EffectiveAPIVersion, t.RequestedAPIVersion = trigger.EffectiveAPIVersion, trigger.RequestedAPIVersion
		t.DiagnosticAPIVersion = trigger.DiagnosticAPIVersion
		t.SourceNamespaceRemaps, t.Version = trigger.SourceNamespaceRemaps, trigger.Version
	}
	return types
}
