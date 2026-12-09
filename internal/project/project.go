package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/namespaceremap"
)

// EffectiveSourceAPIVersion returns an Apex source file's companion metadata
// apiVersion when present, otherwise the project's configured API version.
func EffectiveSourceAPIVersion(path, fallback string) string {
	data, err := os.ReadFile(path + "-meta.xml") // #nosec G304 -- path is an indexed Apex source path; this reads its fixed companion metadata file.
	if err != nil {
		return fallback
	}
	return EffectiveSourceAPIVersionFromMetadata(data, fallback)
}

// EffectiveSourceAPIVersionFromMetadata derives the effective API version
// from already-captured companion metadata bytes. Callers building an
// immutable source generation use this to avoid rereading a sidecar after its
// identity has been recorded.
func EffectiveSourceAPIVersionFromMetadata(data []byte, fallback string) string {
	var metadata struct {
		APIVersion string `xml:"apiVersion"`
	}
	if err := xml.Unmarshal(data, &metadata); err != nil || strings.TrimSpace(metadata.APIVersion) == "" {
		return fallback
	}
	return strings.TrimSpace(metadata.APIVersion)
}

// RequestedSourceVersion returns the manifest version before floor clamping.
func (p Project) RequestedSourceVersion() string {
	if p.RequestedSourceAPIVersion != "" {
		return p.RequestedSourceAPIVersion
	}
	return p.SourceAPIVersion
}

// SFDXManifestDigest returns the digest and presence of sfdx-project.json
// at load time. Manually constructed projects have no manifest observation.
func (p Project) SFDXManifestDigest() (digest [sha256.Size]byte, exists, captured bool) {
	return p.sfdxManifestDigest, p.sfdxManifestExists, p.sfdxManifestCaptured
}

type Project struct {
	sfdxManifestDigest   [sha256.Size]byte
	sfdxManifestExists   bool
	sfdxManifestCaptured bool
	missingPackageDir    error

	inputs                          *inputview.View
	PlatformEventChannelMemberFiles []string `json:"platformEventChannelMemberFiles,omitempty"`

	Test      config.TestConfig `json:"test,omitempty"`
	Root      string            `json:"root"`
	Namespace string            `json:"namespace,omitempty"`
	// A source dependency is indexed under one supplied namespace, including
	// files below nested project manifests.
	DependencyView bool `json:"dependencyView,omitempty"`
	// SourceNamespaces lists namespaces declared by sfdx-project.json files
	// of sub-projects inside the loaded package directories. Their source is
	// part of this project, so a qualifier naming one names project source.
	SourceNamespaces []string `json:"sourceNamespaces,omitempty"`
	// SourceNamespaceRoots maps nested project directories to their declared namespaces.
	SourceNamespaceRoots      map[string]string `json:"sourceNamespaceRoots,omitempty"`
	SourceAPIVersion          string            `json:"sourceApiVersion,omitempty"`
	RequestedSourceAPIVersion string            `json:"requestedSourceApiVersion,omitempty"`
	OrgDomainURL              string            `json:"orgDomainUrl,omitempty"`

	ProfilePermissionSetLabelsByName bool `json:"profilePermissionSetLabelsByName,omitempty"`

	StandardDuplicateRules      bool                       `json:"standardDuplicateRules,omitempty"`
	HierarchyAccessObjects      []string                   `json:"hierarchyAccessObjects,omitempty"`
	SchemaSnapshot              string                     `json:"schemaSnapshot,omitempty"`
	SchemaSnapshotSHA256        string                     `json:"schemaSnapshotSHA256,omitempty"`
	PackageDirectories          []PackageDirectory         `json:"packageDirectories"`
	ExtraMetadataDirs           []string                   `json:"extraMetadataDirs,omitempty"`
	ApexFiles                   []string                   `json:"apexFiles"`
	ObjectFiles                 []string                   `json:"objectFiles"`
	FieldFiles                  []string                   `json:"fieldFiles"`
	FieldSetFiles               []string                   `json:"fieldSetFiles"`
	RecordTypeFiles             []string                   `json:"recordTypeFiles"`
	ValidationRuleFiles         []string                   `json:"validationRuleFiles"`
	LabelFiles                  []string                   `json:"labelFiles"`
	TranslationFiles            []string                   `json:"translationFiles,omitempty"`
	StaticResourceFiles         []string                   `json:"staticResourceFiles"`
	StaticResourceMetas         []string                   `json:"staticResourceMetas"`
	DataCategoryGroupFiles      []string                   `json:"dataCategoryGroupFiles,omitempty"`
	CachePartitionFiles         []string                   `json:"cachePartitionFiles,omitempty"`
	DataWeaveFiles              []string                   `json:"dataWeaveFiles,omitempty"`
	DataWeaveMetas              []string                   `json:"dataWeaveMetas,omitempty"`
	ContentAssetFiles           []string                   `json:"contentAssetFiles,omitempty"`
	ContentAssetMetas           []string                   `json:"contentAssetMetas,omitempty"`
	EmailTemplateFiles          []string                   `json:"emailTemplateFiles,omitempty"`
	EmailServiceFiles           []string                   `json:"emailServiceFiles,omitempty"`
	FolderFiles                 []string                   `json:"folderFiles,omitempty"`
	ReportFiles                 []string                   `json:"reportFiles,omitempty"`
	DashboardFiles              []string                   `json:"dashboardFiles,omitempty"`
	PaymentGatewayProviderFiles []string                   `json:"paymentGatewayProviderFiles,omitempty"`
	NamedCredentialFiles        []string                   `json:"namedCredentialFiles"`
	RemoteSiteFiles             []string                   `json:"remoteSiteFiles"`
	CustomPermissionFiles       []string                   `json:"customPermissionFiles"`
	CustomMetadataFiles         []string                   `json:"customMetadataFiles"`
	FeatureParameterFiles       []string                   `json:"featureParameterFiles,omitempty"`
	AutoResponseRuleFiles       []string                   `json:"autoResponseRuleFiles,omitempty"`
	ApprovalProcessFiles        []string                   `json:"approvalProcessFiles,omitempty"`
	AssignmentRuleFiles         []string                   `json:"assignmentRuleFiles,omitempty"`
	WorkflowFiles               []string                   `json:"workflowFiles"`
	FlowFiles                   []string                   `json:"flowFiles"`
	OwnerSharingRuleFiles       []string                   `json:"ownerSharingRuleFiles,omitempty"`
	GroupFiles                  []string                   `json:"groupFiles,omitempty"`
	QueueFiles                  []string                   `json:"queueFiles,omitempty"`
	RoleFiles                   []string                   `json:"roleFiles,omitempty"`
	ProfileFiles                []string                   `json:"profileFiles"`
	NetworkFiles                []string                   `json:"networkFiles,omitempty"`
	SiteFiles                   []string                   `json:"siteFiles,omitempty"`
	ExperienceBundleMetaFiles   []string                   `json:"experienceBundleMetaFiles,omitempty"`
	PermissionSetFiles          []string                   `json:"permissionSetFiles"`
	PermissionSetGroupFiles     []string                   `json:"permissionSetGroupFiles,omitempty"`
	MutingPermissionSetFiles    []string                   `json:"mutingPermissionSetFiles,omitempty"`
	BusinessHoursSettingsFiles  []string                   `json:"businessHoursSettingsFiles,omitempty"`
	SharingSettingsFiles        []string                   `json:"sharingSettingsFiles,omitempty"`
	MatchingRuleFiles           []string                   `json:"matchingRuleFiles,omitempty"`
	DuplicateRuleFiles          []string                   `json:"duplicateRuleFiles,omitempty"`
	PermissionAssignmentFiles   []string                   `json:"permissionAssignmentFiles"`
	ListViewFiles               []string                   `json:"listViewFiles"`
	LayoutFiles                 []string                   `json:"layoutFiles"`
	CompactLayoutFiles          []string                   `json:"compactLayoutFiles"`
	TabFiles                    []string                   `json:"tabFiles"`
	WebLinkFiles                []string                   `json:"webLinkFiles"`
	QuickActionFiles            []string                   `json:"quickActionFiles"`
	GlobalValueSetFiles         []string                   `json:"globalValueSetFiles"`
	StandardValueSetFiles       []string                   `json:"standardValueSetFiles"`
	ValueSetTranslationFiles    []string                   `json:"standardValueSetTranslationFiles,omitempty"`
	FlexiPageFiles              []string                   `json:"flexiPageFiles"`
	ApplicationFiles            []string                   `json:"applicationFiles"`
	VisualforcePageFiles        []string                   `json:"visualforcePageFiles"`
	VisualforceComponentFiles   []string                   `json:"visualforceComponentFiles"`
	AuraFiles                   []string                   `json:"auraFiles"`
	LWCFiles                    []string                   `json:"lwcFiles"`
	LWCHTMLFiles                []string                   `json:"lwcHtmlFiles"`
	LWCCSSFiles                 []string                   `json:"lwcCssFiles"`
	LWCMetaFiles                []string                   `json:"lwcMetaFiles"`
	MessageChannelFiles         []string                   `json:"messageChannelFiles,omitempty"`
	NamespaceRemaps             []namespaceremap.Rule      `json:"namespaceRemaps,omitempty"`
	ManagedPackageDependencies  []ManagedPackageDependency `json:"managedPackageDependencies,omitempty"`
	PackageShims                []PackageShim              `json:"packageShims,omitempty"`
	DependencyDiagnostics       []DependencyDiagnostic     `json:"dependencyDiagnostics,omitempty"`
	SourceWarnings              []string                   `json:"-"`
	// ForceIgnored lists package source paths a deploy skips because a
	// .forceignore matches them; ForceIgnoreConfigs lists the governing files.
	ForceIgnored       []string `json:"-"`
	ForceIgnoreConfigs []string `json:"-"`
	// ConfigCandidates records paths consulted by the loader, including missing files.
	ConfigCandidates   []string `json:"-"`
	packageIgnoreRules []forceIgnoreFile
}

type ManagedPackageDependency struct {
	Namespace    string   `json:"namespace"`
	SourceRoot   string   `json:"sourceRoot,omitempty"`
	ArtifactPath string   `json:"artifactPath,omitempty"`
	Version      string   `json:"version,omitempty"`
	Project      *Project `json:"project,omitempty"`
	Status       string   `json:"status"`
}

type PackageShim struct {
	Namespace  string   `json:"namespace"`
	SourceRoot string   `json:"sourceRoot"`
	Project    *Project `json:"project,omitempty"`
	Status     string   `json:"status"`
}

type DependencyDiagnostic struct {
	Namespace  string `json:"namespace,omitempty"`
	SourceRoot string `json:"sourceRoot,omitempty"`
	Version    string `json:"version,omitempty"`
	Status     string `json:"status"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func NormalizeApexNamespaceTokens(source, namespace string) string {
	namespace = strings.TrimSpace(namespace)
	apiPrefix := ""
	dotPrefix := ""
	if namespace != "" {
		apiPrefix = namespace + "__"
		dotPrefix = namespace + "."
	}
	source = strings.ReplaceAll(source, "%%%NAMESPACE_DOT%%%", dotPrefix)
	source = strings.ReplaceAll(source, "%%%NAMESPACE%%%", apiPrefix)
	return source
}

type PackageDirectory struct {
	Path    string `json:"path"`
	Default bool   `json:"default,omitempty"`
	Package string `json:"package,omitempty"`
	// DefinitionFile is the scratch definition Salesforce uses when creating a
	// scratch org for this package directory.
	DefinitionFile string              `json:"definitionFile,omitempty"`
	Dependencies   []PackageDependency `json:"dependencies,omitempty"`
}

type PackageDependency struct {
	Package       string `json:"package"`
	VersionNumber string `json:"versionNumber,omitempty"`
}

type scratchOrgDefinition struct {
	Features       scratchFeatureNames                  `json:"features"`
	Settings       map[string]any                       `json:"settings"`
	ObjectSettings map[string]scratchObjectSettingsInfo `json:"objectSettings"`
}

type scratchObjectSettingsInfo struct {
	DefaultRecordType string `json:"defaultRecordType"`
}

// ObjectDefaultRecordTypeFeature marks an object whose scratch definition sets
// objectSettings.<object>.defaultRecordType. Scratch creation makes that record
// type, so the object has RecordTypeId (record_type_shape object_settings rows).
const ObjectDefaultRecordTypeFeature = "ObjectDefaultRecordType"

// ObjectDefaultRecordTypeFeatureFor names the per-object feature token.
func ObjectDefaultRecordTypeFeatureFor(object string) string {
	return ObjectDefaultRecordTypeFeature + strings.ToLower(strings.TrimSpace(object))
}

// ScratchObjectDefaultRecordTypes maps each object whose scratch definition
// sets objectSettings.<object>.defaultRecordType to that developer name.
// Scratch creation makes the record type; the running administrator does not
// see it (record_type_visibility Opportunity rows).
func scratchObjectDefaultRecordTypes(v *inputview.View, root string) map[string]string {
	out := map[string]string{}
	if strings.TrimSpace(root) == "" {
		return out
	}
	for _, path := range scratchOrgConfigFiles(v, root) {
		data, err := v.ReadFile(path)
		if err != nil {
			continue
		}
		var def scratchOrgDefinition
		if json.Unmarshal(data, &def) != nil {
			continue
		}
		for object, settings := range def.ObjectSettings {
			object, developerName := strings.TrimSpace(object), strings.TrimSpace(settings.DefaultRecordType)
			if object == "" || developerName == "" {
				continue
			}
			if _, seen := out[strings.ToLower(object)]; !seen {
				out[strings.ToLower(object)] = developerName
			}
		}
	}
	return out
}

// Scratch definitions may express one feature as a string or use an array.
type scratchFeatureNames []string

func (features *scratchFeatureNames) UnmarshalJSON(data []byte) error {
	var many []string
	if err := json.Unmarshal(data, &many); err == nil {
		*features = many
		return nil
	}
	var one string
	if err := json.Unmarshal(data, &one); err != nil {
		return err
	}
	*features = []string{one}
	return nil
}

// OrgDomainURL returns the optional canonical org-origin seed from the nearest
// glade.yml. The VM resolves the local default when this seed and saved state are unset.
func orgDomainURL(v *inputview.View, root string) (string, error) {
	domain, _, err := orgRuntimeSettings(v, root)
	return domain, err
}

// OrgRuntimeSettings returns the org settings included in a runtime seed.
func orgRuntimeSettings(v *inputview.View, root string) (string, []string, error) {
	if strings.TrimSpace(root) == "" {
		return "", nil, nil
	}
	cfg, _, err := config.LoadNearestWithInputs(root, v)
	if errors.Is(err, config.ErrNotFound) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	return cfg.Org.DomainURL, cfg.Org.HierarchyAccessObjects, nil
}

func orgShapeFeatures(v *inputview.View, root string) []string {
	features := make([]string, 0)
	if cfg, _, err := config.LoadNearestWithInputs(root, v); err == nil {
		features = append(features, cfg.Org.Features...)
	}
	for _, path := range scratchOrgConfigFiles(v, root) {
		data, err := v.ReadFile(path)
		if err != nil {
			continue
		}
		var def scratchOrgDefinition
		if err := json.Unmarshal(data, &def); err == nil {
			features = append(features, scratchDefinitionFeatures(def)...)
		}
	}
	// Deployed settings files reach the same trigger table as scratch settings.
	settingsFiles, personAccounts := orgShapeEvidenceScan(v, root)
	if def, ok := sourceSettingsDefinitionFromFiles(v, settingsFiles); ok {
		features = append(features, scratchDefinitionFeatures(def)...)
	}
	if len(personAccounts) > 0 {
		features = append(features, "PersonAccounts")
	}
	return dedupeStrings(features)
}

// scratchDefinitionFeatures lists the features a definition's feature list and
// settings establish.
func scratchDefinitionFeatures(def scratchOrgDefinition) []string {
	configured := append([]string(nil), def.Features...)
	configured = append(configured, scratchSettingsFeatures(def.Settings)...)
	objects := make([]string, 0, len(def.ObjectSettings))
	for object, settings := range def.ObjectSettings {
		if strings.TrimSpace(settings.DefaultRecordType) != "" && strings.TrimSpace(object) != "" {
			objects = append(objects, ObjectDefaultRecordTypeFeatureFor(object))
		}
	}
	sort.Strings(objects)
	configured = append(configured, objects...)
	communities, _ := def.Settings["communitiesSettings"].(map[string]any)
	enabled, specified := communities["enableNetworksEnabled"].(bool)
	var features []string
	for _, feature := range configured {
		// Knowledge availability follows the scratch setting; its license
		// feature alone does not enable the API.
		if strings.EqualFold(strings.TrimSpace(feature), "Knowledge") && !nestedBool(def.Settings, "knowledgeSettings", "enableKnowledge") {
			continue
		}
		// The capability can exist while Networks is explicitly disabled.
		if specified && !enabled && strings.EqualFold(strings.TrimSpace(feature), "Communities") {
			continue
		}
		features = append(features, feature)
	}
	return features
}

func cumulusCIOrgConfigFiles(v *inputview.View, root string) []string {
	seen := make(map[string]bool)
	var paths []string
	for _, name := range []string{"cumulusci.yml", "cumulusci.template.yml"} {
		data, err := v.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "config_file:") {
				continue
			}
			path := strings.TrimSpace(strings.TrimPrefix(line, "config_file:"))
			path = strings.Trim(path, `"'`)
			if path == "" || filepath.IsAbs(path) || !strings.HasSuffix(strings.ToLower(path), ".json") {
				continue
			}
			full := filepath.Clean(filepath.Join(root, path))
			if !strings.HasPrefix(full, filepath.Clean(root)+string(os.PathSeparator)) || !pathInsideRoot(v, root, full) {
				continue
			}
			if !seen[full] {
				seen[full] = true
				paths = append(paths, full)
			}
		}
	}
	sort.Strings(paths)
	return paths
}

// foldCase marks a setting whose block spelling was captured as case
// insensitive: native accepts OrderSettings as orderSettings with identical
// results (standard_enhanced_commerce_orders, capitalized-settings).
var scratchSettingTriggers = []struct {
	block, key string
	foldCase   bool
	feature    string
}{
	{"apexSettings", "enableApexApprovalLockUnlock", false, "ApexApprovalLockUnlock"},
	{"knowledgeSettings", "enableKnowledge", false, "Knowledge"},
	{"communitiesSettings", "enableNetworksEnabled", false, "Communities"},
	{"communitiesSettings", "enableNetworksEnabled", false, "NetworksEnabled"},
	{"communitiesSettings", "enableOotbProfExtUserOpsEnable", false, "Communities"},
	{"chatterSettings", "enableChatter", false, "Chatter"},
	{"lightningExperienceSettings", "enableS1DesktopEnabled", false, "LightningExperience"},
	{"currencySettings", "enableMultiCurrency", false, "MultiCurrency"},
	{"quoteSettings", "enableQuote", false, "Quotes"},
	{"commerceSettings", "commerceEnabled", false, "CommerceEnabled"},
	{"commerceSettings", "commerceContractPricing", false, "CommerceContractPricing"},
	{"industriesSettings", "enableFundraising", false, "FundraisingEnabled"},
	{"nameSettings", "enableMiddleName", false, "MiddleNameEnabled"},
	{"nameSettings", "enableNameSuffix", false, "NameSuffixEnabled"},
	{"orderSettings", "enableEnhancedCommerceOrders", true, "EnhancedCommerceOrders"},
	{"orderSettings", "enableReductionOrders", false, "ReductionOrders"},
	{"territory2Settings", "enableTerritoryManagement2", false, "Territory2"},
	{"accountSettings", "enableAccountTeams", false, "AccountTeams"},
	{"forecastingSettings", "enableForecasts", false, "Forecasts"},
	{"opportunitySettings", "enableOpportunityTeam", false, "OpportunityTeam"},
	{"omniChannelSettings", "enableOmniChannel", false, "OmniChannel"},
	{"surveySettings", "enableSurvey", false, "Surveys"},
	{"campaignSettings", "enableCampaignInfluence2", false, "CampaignInfluence2Enabled"},
	{"knowledgeSettings", "enableKnowledge", false, "KnowledgeEnabled"},
	{"orderManagementSettings", "enableOrderManagement", false, "OrderManagementEnabled"},
	{"liveAgentSettings", "enableLiveAgent", false, "LiveAgentEnabled"},
	{"liveMessageSettings", "enableLiveMessage", false, "LiveMessageEnabled"},
}

func scratchSettingsFeatures(settings map[string]any) []string {
	var features []string
	for _, trigger := range scratchSettingTriggers {
		if trigger.foldCase && nestedBoolBlockFold(settings, trigger.block, trigger.key) || nestedBool(settings, trigger.block, trigger.key) {
			features = append(features, trigger.feature)
		}
	}
	return dedupeStrings(features)
}

// nestedBoolBlockFold folds only the captured block name; setting keys remain exact.
func nestedBoolBlockFold(root map[string]any, block, key string) bool {
	for name, value := range root {
		if strings.EqualFold(name, block) {
			if settings, ok := value.(map[string]any); ok && nestedBool(settings, key) {
				return true
			}
		}
	}
	return false
}

func nestedBool(root map[string]any, path ...string) bool {
	var current any = root
	for _, key := range path {
		next, ok := current.(map[string]any)
		if !ok {
			return false
		}
		current, ok = next[key]
		if !ok {
			return false
		}
	}
	value, ok := current.(bool)
	return ok && value
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func normalizeVisualforcePageFiles(paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	markup := make(map[string]string, len(paths))
	metadata := make(map[string]string)
	for _, path := range paths {
		key := visualforcePageKey(path)
		if key == "" {
			continue
		}
		if strings.HasSuffix(strings.ToLower(path), ".page-meta.xml") {
			metadata[key] = path
			continue
		}
		markup[key] = path
	}
	out := make([]string, 0, len(markup)+len(metadata))
	for _, path := range markup {
		out = append(out, path)
	}
	for key, path := range metadata {
		if _, ok := markup[key]; !ok {
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

func visualforcePageKey(path string) string {
	base := strings.ToLower(filepath.Base(path))
	switch {
	case strings.HasSuffix(base, ".page-meta.xml"):
		return strings.TrimSuffix(base, ".page-meta.xml")
	case strings.HasSuffix(base, ".page"):
		return strings.TrimSuffix(base, ".page")
	default:
		return ""
	}
}

// SelectedApexFiles returns the sources used for indexing and execution.
// Cross-package class copies select the later lexical path within their source
// group. ApexFiles retains the complete inventory for warnings and cache inputs.
// Copies within one package remain visible so duplicate declarations still fail.
func (p Project) SelectedApexFiles() []string {
	if len(p.ApexFiles) == 0 {
		return []string{}
	}
	classKey := p.apexClassSourceKeyer()
	winners := make(map[string]string)
	for _, path := range p.ApexFiles {
		if strings.EqualFold(filepath.Ext(path), ".cls") {
			key := classKey(path)
			if path > winners[key] {
				winners[key] = path
			}
		}
	}
	selected := make([]string, 0, len(p.ApexFiles))
	for _, path := range p.ApexFiles {
		if winner := winners[classKey(path)]; winner != "" && winner != path {
			currentPackage, winningPackage := p.PackagePathForFile(path), p.PackagePathForFile(winner)
			if currentPackage != "" && winningPackage != "" && currentPackage != winningPackage {
				continue
			}
		}
		selected = append(selected, path)
	}
	return selected
}

// Keep the unpackaged declaration available alongside a packaged declaration
// of the same name. Package source copies retain their existing precedence.
func (p Project) apexClassSourceKeyer() func(string) string {
	if p.DependencyView || len(p.SourceNamespaceRoots) == 0 {
		return func(path string) string { return strings.ToLower(filepath.Base(path)) }
	}
	resolveNamespace := p.apexClassNamespaceResolver()
	namespace := p.Namespace
	return func(path string) string {
		name := strings.ToLower(filepath.Base(path))
		if resolveNamespace(path, namespace) != "" {
			return "packaged/" + name
		}
		return name
	}
}

func (p *Project) apexClassNamespaceResolver() func(string, string) string {
	// Selection historically chose among tied spellings separately for each file.
	return p.indexSourceNamespaces(runtime.GOOS == "windows", true)
}

func (p Project) PackagePathForFile(file string) string {
	absFile, err := filepath.Abs(file)
	if err != nil {
		absFile = file
	}
	absFile = filepath.Clean(absFile)

	bestRoot := ""
	bestPath := ""
	for _, pkg := range p.PackageDirectories {
		if pkg.Path == "" {
			continue
		}
		root := filepath.Clean(filepath.Join(p.Root, filepath.FromSlash(pkg.Path)))
		if absFile != root && !strings.HasPrefix(absFile, root+string(filepath.Separator)) {
			continue
		}
		if len(root) > len(bestRoot) {
			bestRoot = root
			bestPath = filepath.ToSlash(filepath.Clean(pkg.Path))
		}
	}
	return bestPath
}

type sfdxProject struct {
	PackageDirectories []PackageDirectory `json:"packageDirectories"`
	PackageAliases     map[string]string  `json:"packageAliases"`
	Namespace          string             `json:"namespace"`
	SourceAPIVersion   string             `json:"sourceApiVersion"`
	HasManifest        bool               `json:"-"`
	manifestDigest     [sha256.Size]byte
}

// Descriptor describes the project configuration without loading its sources.
type Descriptor struct {
	Root               string
	Namespace          string
	SourceAPIVersion   string
	PackageDirectories []PackageDirectory
	ExtraMetadataDirs  []string
	Config             config.Config
	ConfigPath         string
}

const maxDescriptorRootRedirects = 16

// LoadDescriptor reads project manifests and the effective Glade configuration.
// It does not validate or walk source, dependency, or extra metadata directories.
func LoadDescriptor(root string) (Descriptor, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Descriptor{}, err
	}
	visited := make(map[string]bool)
	for redirects := 0; redirects <= maxDescriptorRootRedirects; redirects++ {
		if visited[root] {
			return Descriptor{}, fmt.Errorf("project.root redirect cycle at %s", root)
		}
		visited[root] = true
		files, err := readProjectDescriptorFiles(root, nil)
		if err != nil {
			return Descriptor{}, err
		}
		if files.redirectRoot != "" {
			root = files.redirectRoot
			continue
		}

		descriptor := Descriptor{
			Root:               root,
			Namespace:          files.sfdx.Namespace,
			SourceAPIVersion:   files.sfdx.SourceAPIVersion,
			PackageDirectories: files.sfdx.PackageDirectories,
			ExtraMetadataDirs:  files.local.Project.ExtraMetadataDirs,
			Config:             files.local,
			ConfigPath:         files.localPath,
		}
		if descriptor.ConfigPath == "" {
			cfg, cfgPath, err := config.LoadNearestWithInputs(root, nil)
			if err == nil {
				descriptor.Config = cfg
				descriptor.ConfigPath = cfgPath
			} else if !errors.Is(err, config.ErrNotFound) {
				return Descriptor{}, err
			}
		}
		descriptor.Config.DuplicateRules.Standard = effectiveStandardDuplicateRules(nil, root, descriptor.Config)
		return descriptor, nil
	}
	return Descriptor{}, fmt.Errorf("project.root redirects exceed %d", maxDescriptorRootRedirects)
}

func effectiveStandardDuplicateRules(v *inputview.View, root string, cfg config.Config) bool {
	if cfg.DuplicateRules.StandardSet || len(cfg.Org.Features) != 0 {
		return cfg.DuplicateRules.Standard
	}
	return standardFieldRootEdition(v, root) == StandardFieldEditionDeveloper &&
		hasDefaultScratchSettings(v, root, false)
}

type projectDescriptorFiles struct {
	sfdx         sfdxProject
	local        config.Config
	localPath    string
	redirectRoot string
	// requestedSourceAPIVersion is the manifest value before the source floor.
	requestedSourceAPIVersion string
	// manifestExists records whether sfdx-project.json existed, before glade.yml
	// package directories mark the manifest as present.
	manifestExists bool
}

func readProjectDescriptorFiles(root string, v *inputview.View) (projectDescriptorFiles, error) {
	sfdx, err := loadSFDXProjectWithInputs(root, v)
	if err != nil {
		return projectDescriptorFiles{}, err
	}
	requestedSourceAPIVersion := sfdx.SourceAPIVersion
	manifestExists := sfdx.HasManifest
	sfdx.SourceAPIVersion, err = apexversion.PreserveSource(sfdx.SourceAPIVersion)
	if err != nil {
		return projectDescriptorFiles{}, err
	}

	localPath := filepath.Join(root, "glade.yml")
	local, err := config.LoadFileWithInputs(localPath, v)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return projectDescriptorFiles{}, err
	}
	files := projectDescriptorFiles{sfdx: sfdx, requestedSourceAPIVersion: requestedSourceAPIVersion, manifestExists: manifestExists}
	if err == nil {
		files.local = local
		files.localPath = localPath
		if configuredRoot := local.Project.Root; configuredRoot != "" {
			if !filepath.IsAbs(configuredRoot) {
				configuredRoot = filepath.Join(root, filepath.FromSlash(configuredRoot))
			}
			if configuredRoot = filepath.Clean(configuredRoot); configuredRoot != root {
				files.redirectRoot = configuredRoot
				return files, nil
			}
		}
		if len(local.Project.PackageDirs) > 0 {
			files.sfdx.PackageDirectories = packageDirectoriesFromConfig(local.Project.PackageDirs, sfdx.PackageDirectories)
			files.sfdx.HasManifest = true
		}
		if local.Project.DefaultNamespace != "" {
			files.sfdx.Namespace = local.Project.DefaultNamespace
		}
	}
	if len(files.sfdx.PackageDirectories) == 0 {
		files.sfdx.PackageDirectories = []PackageDirectory{{Path: "."}}
	}
	return files, nil
}

func Load(root string) (Project, error) {
	return load(root, nil, nil, false)
}

func LoadWithInputs(root string, v *inputview.View) (Project, error) {
	return load(root, v, nil, false)
}

// LoadForBuild requires declared source packages to exist. Load and
// LoadWithInputs also support inspecting metadata in an unpopulated project.
func LoadForBuild(root string, v *inputview.View) (Project, error) {
	p, err := LoadWithInputs(root, v)
	if err == nil {
		err = p.missingPackageDir
	}
	return p, err
}

func (p Project) Inputs() *inputview.View { return p.inputs }

// WithInputs binds a derived project to the same input view as its source.
func (p Project) WithInputs(v *inputview.View) Project { p.inputs = v; return p }

func (p Project) ReadFile(path string) ([]byte, error)         { return p.inputs.ReadFile(path) }
func (p Project) ReadDir(path string) ([]os.DirEntry, error)   { return p.inputs.ReadDir(path) }
func (p Project) Stat(path string) (os.FileInfo, error)        { return p.inputs.Stat(path) }
func (p Project) WalkDir(root string, fn fs.WalkDirFunc) error { return p.inputs.WalkDir(root, fn) }

func load(root string, v *inputview.View, stack map[string]bool, dependency bool, requestedPackages ...string) (Project, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Project{}, err
	}
	absRoot = filepath.Clean(absRoot)
	if stack == nil {
		stack = make(map[string]bool)
	}
	files, err := readProjectDescriptorFiles(absRoot, v)
	if err != nil {
		return Project{}, err
	}
	if files.redirectRoot != "" {
		redirectKey := "redirect\x00" + absRoot + "\x00" + strings.Join(requestedPackages, "\x00")
		if stack[redirectKey] {
			return Project{}, nil
		}
		stack[redirectKey] = true
		defer delete(stack, redirectKey)
		p, err := load(files.redirectRoot, v, stack, dependency, requestedPackages...)
		if err == nil && p.Root != "" {
			p.ConfigCandidates = append(p.ConfigCandidates, files.localPath, filepath.Join(absRoot, "sfdx-project.json"))
		}
		return p, err
	}
	cfg, gladeCfg := files.sfdx, files.local
	sfdxManifestExists := files.manifestExists
	requestedSourceAPIVersion := files.requestedSourceAPIVersion
	sourceFloorNotice := apexversion.SourceFloorNotice(requestedSourceAPIVersion, cfg.SourceAPIVersion)
	hasLocalConfig := files.localPath != ""
	var dependencyCfg config.Config
	dependencyCfgOK := false
	loadManagedDependenciesFromConfig := false
	if hasLocalConfig {
		dependencyCfg = gladeCfg
		dependencyCfgOK = true
	}
	if dependency {
		cfg.PackageDirectories = dependencyPackageDirectories(cfg.PackageDirectories, requestedPackages...)
	}
	viewKey := dependencyPackageViewKey(absRoot, cfg.PackageDirectories)
	if stack[viewKey] {
		return Project{}, nil
	}
	stack[viewKey] = true
	defer delete(stack, viewKey)

	p := Project{
		inputs:                    v,
		sfdxManifestDigest:        cfg.manifestDigest,
		sfdxManifestExists:        sfdxManifestExists,
		sfdxManifestCaptured:      true,
		Root:                      absRoot,
		DependencyView:            dependency,
		Namespace:                 cfg.Namespace,
		SourceAPIVersion:          cfg.SourceAPIVersion,
		RequestedSourceAPIVersion: requestedSourceAPIVersion,
		PackageDirectories:        cfg.PackageDirectories,
	}
	if hasLocalConfig {
		if !dependency {
			p.Test = gladeCfg.Test
		}
		p.ExtraMetadataDirs = gladeCfg.Project.ExtraMetadataDirs
		p.OrgDomainURL = gladeCfg.Org.DomainURL
		p.ProfilePermissionSetLabelsByName = gladeCfg.Org.ProfilePermissionSetLabelsByName
		p.HierarchyAccessObjects = append([]string(nil), gladeCfg.Org.HierarchyAccessObjects...)
		p.SchemaSnapshot = gladeCfg.Project.SchemaSnapshot
		p.SchemaSnapshotSHA256 = gladeCfg.Project.SchemaSnapshotSHA256
		p.NamespaceRemaps = gladeCfg.Project.NamespaceRemaps
		p.ManagedPackageDependencies, p.DependencyDiagnostics = loadManagedPackageDependencies(gladeCfg.Project.ManagedPackageDependencies, gladeCfg.Project.NamespaceRemaps, v, stack)
		p.PackageShims, p.DependencyDiagnostics = loadPackageShims(gladeCfg.Project.PackageShims, v, stack, p.DependencyDiagnostics)
	}
	p.ConfigCandidates = []string{filepath.Join(absRoot, "sfdx-project.json"), filepath.Join(absRoot, "glade.yml")}
	if !hasLocalConfig {
		nearestCfg, path, err := config.LoadNearestWithInputs(absRoot, v)
		for dir := absRoot; dir != filepath.Dir(dir) && filepath.Join(dir, "glade.yml") != path; {
			dir = filepath.Dir(dir)
			p.ConfigCandidates = append(p.ConfigCandidates, filepath.Join(dir, "glade.yml"))
		}
		if err == nil {
			if !dependency {
				p.Test = nearestCfg.Test
			}
			p.OrgDomainURL = nearestCfg.Org.DomainURL
			p.ProfilePermissionSetLabelsByName = nearestCfg.Org.ProfilePermissionSetLabelsByName
			p.HierarchyAccessObjects = append([]string(nil), nearestCfg.Org.HierarchyAccessObjects...)
			dependencyCfg = nearestCfg
			dependencyCfgOK = true
			loadManagedDependenciesFromConfig = true
		} else if !errors.Is(err, config.ErrNotFound) {
			return Project{}, err
		}
	}
	// A dependency's development org never selects rules for the consumer.
	if !dependency || dependencyCfg.DuplicateRules.StandardSet {
		p.StandardDuplicateRules = effectiveStandardDuplicateRules(v, absRoot, dependencyCfg)
	}
	var dependencyPaths []string
	if hasLocalConfig {
		dependencyPaths = gladeCfg.Project.DependencyPaths
	} else if dependencyCfgOK {
		dependencyPaths = dependencyCfg.Project.DependencyPaths
	}
	p.ManagedPackageDependencies, p.DependencyDiagnostics = loadLocalSFDXPackageDependencies(absRoot, cfg, p, stack, dependencyCfg, dependencyCfgOK, loadManagedDependenciesFromConfig, dependencyPaths)
	var externalNamespaces []string
	if hasLocalConfig {
		externalNamespaces = gladeCfg.Project.ExternalNamespaces
	} else if dependencyCfgOK {
		externalNamespaces = dependencyCfg.Project.ExternalNamespaces
	}
	p.ManagedPackageDependencies = appendDeclaredExternalNamespaces(p.ManagedPackageDependencies, externalNamespaces)

	includeConventionalRoots := !dependency && !cfg.HasManifest
	ignore := newForceIgnoreSet()
	ignore.inputs = v
	for _, pkgRoot := range packageRoots(v, absRoot, p.PackageDirectories, includeConventionalRoots) {
		if _, err := p.Stat(pkgRoot); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if sfdxManifestExists && p.missingPackageDir == nil {
					p.missingPackageDir = fmt.Errorf("package directory: %w", err)
				}
				continue
			}
			return Project{}, err
		}
		collectAncestorSourceNamespaces(absRoot, pkgRoot, &p)
		if err := collectFiles(pkgRoot, &p, ignore); err != nil {
			return Project{}, err
		}
	}

	for _, dir := range p.ExtraMetadataDirs {
		info, err := p.Stat(dir)
		if err != nil {
			return Project{}, fmt.Errorf("project.extraMetadataDirs: %w", err)
		}
		if !info.IsDir() {
			return Project{}, fmt.Errorf("project.extraMetadataDirs: %q is not a directory", dir)
		}
		if err := collectBoundedExtraDir(dir, &p); err != nil {
			return Project{}, err
		}
	}
	for dir, file := range ignore.loaded {
		if file != nil {
			// Retain the governing rules for paths added after this load.
			p.packageIgnoreRules = append(p.packageIgnoreRules, forceIgnoreFile{prefix: file.prefix, rules: file.rules})
		}
		p.ConfigCandidates = append(p.ConfigCandidates, filepath.Join(dir, ForceIgnoreFileName))
	}
	p.ForceIgnoreConfigs = ignore.Files()
	sort.Strings(p.ForceIgnoreConfigs)
	if !dependency {
		for _, dir := range p.SetupMetadataRoots() {
			if err := collectFiles(dir, &p, nil); err != nil {
				return Project{}, err
			}
		}
	}
	sort.Strings(p.ConfigCandidates)
	sort.Slice(p.packageIgnoreRules, func(i, j int) bool { return p.packageIgnoreRules[i].prefix > p.packageIgnoreRules[j].prefix })
	dedupeProjectFiles(&p)
	// Configs affect ownership even when no selected source belongs to them.
	// Only advertise namespaces that actually own selected Apex files.
	resolveNamespace := p.SourceNamespaceResolver()
	for _, path := range p.SelectedApexFiles() {
		p.SourceNamespaces = appendSourceNamespace(p.SourceNamespaces, p.Namespace, resolveNamespace(path, p.Namespace))
	}

	sort.Strings(p.ApexFiles)
	p.SourceWarnings = p.duplicateApexClassSourceWarnings()
	if sourceFloorNotice != "" {
		p.SourceWarnings = append(p.SourceWarnings, sourceFloorNotice)
	}
	sort.Strings(p.ObjectFiles)
	sort.Strings(p.FieldFiles)
	sort.Strings(p.FieldSetFiles)
	sort.Strings(p.RecordTypeFiles)
	sort.Strings(p.ValidationRuleFiles)
	sort.Strings(p.LabelFiles)
	sort.Strings(p.TranslationFiles)
	sort.Strings(p.StaticResourceFiles)
	sort.Strings(p.StaticResourceMetas)
	sort.Strings(p.DataCategoryGroupFiles)
	sort.Strings(p.PlatformEventChannelMemberFiles)
	sort.Strings(p.CachePartitionFiles)
	sort.Strings(p.DataWeaveFiles)
	sort.Strings(p.DataWeaveMetas)
	sort.Strings(p.ContentAssetFiles)
	sort.Strings(p.ContentAssetMetas)
	sort.Strings(p.EmailTemplateFiles)
	sort.Strings(p.EmailServiceFiles)
	sort.Strings(p.FolderFiles)
	sort.Strings(p.PaymentGatewayProviderFiles)
	sort.Strings(p.ReportFiles)
	sort.Strings(p.DashboardFiles)
	sort.Strings(p.NamedCredentialFiles)
	sort.Strings(p.RemoteSiteFiles)
	sort.Strings(p.CustomPermissionFiles)
	sort.Strings(p.CustomMetadataFiles)
	sort.Strings(p.FeatureParameterFiles)
	sort.Strings(p.AutoResponseRuleFiles)
	sort.Strings(p.ApprovalProcessFiles)
	sort.Strings(p.AssignmentRuleFiles)
	sort.Strings(p.WorkflowFiles)
	sort.Strings(p.FlowFiles)
	sort.Strings(p.OwnerSharingRuleFiles)
	sort.Strings(p.GroupFiles)
	sort.Strings(p.QueueFiles)
	sort.Strings(p.RoleFiles)
	sort.Strings(p.ProfileFiles)
	sort.Strings(p.NetworkFiles)
	sort.Strings(p.SiteFiles)
	sort.Strings(p.ExperienceBundleMetaFiles)
	sort.Strings(p.PermissionSetFiles)
	sort.Strings(p.PermissionSetGroupFiles)
	sort.Strings(p.MutingPermissionSetFiles)
	sort.Strings(p.BusinessHoursSettingsFiles)
	sort.Strings(p.SharingSettingsFiles)
	sort.Strings(p.DuplicateRuleFiles)
	sort.Strings(p.MatchingRuleFiles)
	sort.Strings(p.PermissionAssignmentFiles)
	sort.Strings(p.ListViewFiles)
	sort.Strings(p.LayoutFiles)
	sort.Strings(p.CompactLayoutFiles)
	sort.Strings(p.TabFiles)
	sort.Strings(p.WebLinkFiles)
	sort.Strings(p.QuickActionFiles)
	sort.Strings(p.GlobalValueSetFiles)
	sort.Strings(p.StandardValueSetFiles)
	sort.Strings(p.ValueSetTranslationFiles)
	sort.Strings(p.FlexiPageFiles)
	sort.Strings(p.ApplicationFiles)
	sort.Strings(p.VisualforcePageFiles)
	p.VisualforcePageFiles = normalizeVisualforcePageFiles(p.VisualforcePageFiles)
	sort.Strings(p.VisualforceComponentFiles)
	sort.Strings(p.AuraFiles)
	sort.Strings(p.LWCFiles)
	sort.Strings(p.LWCHTMLFiles)
	sort.Strings(p.LWCCSSFiles)
	sort.Strings(p.LWCMetaFiles)
	sort.Strings(p.MessageChannelFiles)
	if err := validateTestPermissions(p); err != nil {
		return Project{}, err
	}
	return p, nil
}

func dedupeProjectFiles(p *Project) {
	keys := newCanonicalFileKeys(p.inputs)
	p.ApexFiles = dedupeFilePaths(keys, p.ApexFiles)
	p.ObjectFiles = dedupeFilePaths(keys, p.ObjectFiles)
	p.FieldFiles = dedupeFilePaths(keys, p.FieldFiles)
	p.FieldSetFiles = dedupeFilePaths(keys, p.FieldSetFiles)
	p.RecordTypeFiles = dedupeFilePaths(keys, p.RecordTypeFiles)
	p.ValidationRuleFiles = dedupeFilePaths(keys, p.ValidationRuleFiles)
	p.LabelFiles = dedupeFilePaths(keys, p.LabelFiles)
	p.TranslationFiles = dedupeFilePaths(keys, p.TranslationFiles)
	p.StaticResourceFiles = dedupeFilePaths(keys, p.StaticResourceFiles)
	p.StaticResourceMetas = dedupeFilePaths(keys, p.StaticResourceMetas)
	p.DataCategoryGroupFiles = dedupeFilePaths(keys, p.DataCategoryGroupFiles)
	p.PlatformEventChannelMemberFiles = dedupeFilePaths(keys, p.PlatformEventChannelMemberFiles)
	p.CachePartitionFiles = dedupeFilePaths(keys, p.CachePartitionFiles)
	p.DataWeaveFiles = dedupeFilePaths(keys, p.DataWeaveFiles)
	p.DataWeaveMetas = dedupeFilePaths(keys, p.DataWeaveMetas)
	p.ContentAssetFiles = dedupeFilePaths(keys, p.ContentAssetFiles)
	p.ContentAssetMetas = dedupeFilePaths(keys, p.ContentAssetMetas)
	p.EmailTemplateFiles = dedupeFilePaths(keys, p.EmailTemplateFiles)
	p.EmailServiceFiles = dedupeFilePaths(keys, p.EmailServiceFiles)
	p.FolderFiles = dedupeFilePaths(keys, p.FolderFiles)
	p.PaymentGatewayProviderFiles = dedupeFilePaths(keys, p.PaymentGatewayProviderFiles)
	p.ReportFiles = dedupeFilePaths(keys, p.ReportFiles)
	p.DashboardFiles = dedupeFilePaths(keys, p.DashboardFiles)
	p.NamedCredentialFiles = dedupeFilePaths(keys, p.NamedCredentialFiles)
	p.RemoteSiteFiles = dedupeFilePaths(keys, p.RemoteSiteFiles)
	p.CustomPermissionFiles = dedupeFilePaths(keys, p.CustomPermissionFiles)
	p.CustomMetadataFiles = dedupeFilePaths(keys, p.CustomMetadataFiles)
	p.FeatureParameterFiles = dedupeFilePaths(keys, p.FeatureParameterFiles)
	p.AutoResponseRuleFiles = dedupeFilePaths(keys, p.AutoResponseRuleFiles)
	p.ApprovalProcessFiles = dedupeFilePaths(keys, p.ApprovalProcessFiles)
	p.AssignmentRuleFiles = dedupeFilePaths(keys, p.AssignmentRuleFiles)
	p.WorkflowFiles = dedupeFilePaths(keys, p.WorkflowFiles)
	p.FlowFiles = dedupeFilePaths(keys, p.FlowFiles)
	p.OwnerSharingRuleFiles = dedupeFilePaths(keys, p.OwnerSharingRuleFiles)
	p.GroupFiles = dedupeFilePaths(keys, p.GroupFiles)
	p.QueueFiles = dedupeFilePaths(keys, p.QueueFiles)
	p.RoleFiles = dedupeFilePaths(keys, p.RoleFiles)
	p.ProfileFiles = dedupeFilePaths(keys, p.ProfileFiles)
	p.NetworkFiles = dedupeFilePaths(keys, p.NetworkFiles)
	p.SiteFiles = dedupeFilePaths(keys, p.SiteFiles)
	p.ExperienceBundleMetaFiles = dedupeFilePaths(keys, p.ExperienceBundleMetaFiles)
	p.PermissionSetFiles = dedupeFilePaths(keys, p.PermissionSetFiles)
	p.PermissionSetGroupFiles = dedupeFilePaths(keys, p.PermissionSetGroupFiles)
	p.MutingPermissionSetFiles = dedupeFilePaths(keys, p.MutingPermissionSetFiles)
	p.BusinessHoursSettingsFiles = dedupeFilePaths(keys, p.BusinessHoursSettingsFiles)
	p.SharingSettingsFiles = dedupeFilePaths(keys, p.SharingSettingsFiles)
	p.DuplicateRuleFiles = dedupeFilePaths(keys, p.DuplicateRuleFiles)
	p.MatchingRuleFiles = dedupeFilePaths(keys, p.MatchingRuleFiles)
	p.PermissionAssignmentFiles = dedupeFilePaths(keys, p.PermissionAssignmentFiles)
	p.ListViewFiles = dedupeFilePaths(keys, p.ListViewFiles)
	p.LayoutFiles = dedupeFilePaths(keys, p.LayoutFiles)
	p.CompactLayoutFiles = dedupeFilePaths(keys, p.CompactLayoutFiles)
	p.TabFiles = dedupeFilePaths(keys, p.TabFiles)
	p.WebLinkFiles = dedupeFilePaths(keys, p.WebLinkFiles)
	p.QuickActionFiles = dedupeFilePaths(keys, p.QuickActionFiles)
	p.GlobalValueSetFiles = dedupeFilePaths(keys, p.GlobalValueSetFiles)
	p.StandardValueSetFiles = dedupeFilePaths(keys, p.StandardValueSetFiles)
	p.ValueSetTranslationFiles = dedupeFilePaths(keys, p.ValueSetTranslationFiles)
	p.FlexiPageFiles = dedupeFilePaths(keys, p.FlexiPageFiles)
	p.ApplicationFiles = dedupeFilePaths(keys, p.ApplicationFiles)
	p.VisualforcePageFiles = dedupeFilePaths(keys, p.VisualforcePageFiles)
	p.VisualforceComponentFiles = dedupeFilePaths(keys, p.VisualforceComponentFiles)
	p.AuraFiles = dedupeFilePaths(keys, p.AuraFiles)
	p.LWCFiles = dedupeFilePaths(keys, p.LWCFiles)
	p.LWCHTMLFiles = dedupeFilePaths(keys, p.LWCHTMLFiles)
	p.LWCCSSFiles = dedupeFilePaths(keys, p.LWCCSSFiles)
	p.LWCMetaFiles = dedupeFilePaths(keys, p.LWCMetaFiles)
	p.MessageChannelFiles = dedupeFilePaths(keys, p.MessageChannelFiles)
}

func (p *Project) duplicateApexClassSourceWarnings() []string {
	classCount := 0
	for _, path := range p.ApexFiles {
		if strings.EqualFold(filepath.Ext(path), ".cls") {
			classCount++
			if classCount == 2 {
				break
			}
		}
	}
	if classCount < 2 {
		return nil
	}
	classKey := p.apexClassSourceKeyer()
	pathsByClass := make(map[string][]string)
	nameByClass := make(map[string]string)
	for _, path := range p.ApexFiles {
		if !strings.EqualFold(filepath.Ext(path), ".cls") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		key := classKey(path)
		nameByClass[key] = name
		pathsByClass[key] = append(pathsByClass[key], path)
	}

	var classNames []string
	for name, paths := range pathsByClass {
		if len(paths) > 1 {
			classNames = append(classNames, name)
		}
	}
	if len(classNames) == 0 {
		return nil
	}
	sort.Strings(classNames)

	duplicates := make([]string, 0, len(classNames))
	for _, key := range classNames {
		paths := pathsByClass[key]
		sort.Strings(paths)
		relativePaths := make([]string, 0, len(paths))
		for _, path := range paths {
			if relative, err := filepath.Rel(p.Root, path); err == nil {
				path = relative
			}
			relativePaths = append(relativePaths, filepath.ToSlash(path))
		}
		duplicates = append(duplicates, fmt.Sprintf(`duplicate Apex class %q has multiple project sources: %s`, nameByClass[key], strings.Join(relativePaths, ", "))+"; selected "+relativePaths[len(relativePaths)-1])
	}
	warnings := make([]string, len(duplicates))
	for i, duplicate := range duplicates {
		warnings[i] = duplicate + "; keep one source copy or set project.packageDirs in glade.yml to select one directory"
	}
	return warnings
}

func dedupeFilePaths(keys *canonicalFileKeys, paths []string) []string {
	if len(paths) < 2 {
		return paths
	}
	seen := make(map[string]bool, len(paths))
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		key := keys.key(path)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, path)
	}
	return out
}

// canonicalFileKeys resolves symlinks once per directory instead of once per
// file. A file whose own entry is a symlink, or whose directory cannot be
// resolved, takes the full per-path resolution.
type canonicalFileKeys struct {
	inputs *inputview.View
	dirs   map[string]string
}

func newCanonicalFileKeys(v *inputview.View) *canonicalFileKeys {
	return &canonicalFileKeys{inputs: v, dirs: make(map[string]string)}
}

func (c *canonicalFileKeys) key(path string) string {
	dir, base := filepath.Split(path)
	info, err := c.inputs.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || base == "" || base == "." || base == ".." {
		return canonicalFileKey(c.inputs, path)
	}
	resolvedDir, ok := c.dirs[dir]
	if !ok {
		resolved, err := c.inputs.EvalSymlinks(filepath.Clean(dir))
		if err != nil {
			c.dirs[dir] = ""
			return canonicalFileKey(c.inputs, path)
		}
		resolvedDir = filepath.Clean(resolved)
		c.dirs[dir] = resolvedDir
	}
	if resolvedDir == "" {
		return canonicalFileKey(c.inputs, path)
	}
	return filepath.Join(resolvedDir, base)
}

func canonicalFileKey(v *inputview.View, path string) string {
	resolved, err := v.EvalSymlinks(path)
	if err == nil {
		return filepath.Clean(resolved)
	}
	if abs, err := filepath.Abs(path); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(path)
}

func packageDirectoriesFromConfig(paths []string, manifest []PackageDirectory) []PackageDirectory {
	out := make([]PackageDirectory, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		configured := PackageDirectory{Path: filepath.ToSlash(path)}
		for _, dir := range manifest {
			if filepath.Clean(filepath.FromSlash(dir.Path)) == filepath.Clean(filepath.FromSlash(path)) {
				configured = dir
				configured.Path = filepath.ToSlash(path)
				break
			}
		}
		out = append(out, configured)
	}
	return out
}

func dependencyPackageDirectories(dirs []PackageDirectory, requestedPackages ...string) []PackageDirectory {
	if selected := requestedDependencyPackageDirectories(dirs, requestedPackages); len(selected) > 0 {
		return selected
	}
	var defaults []PackageDirectory
	for _, dir := range dirs {
		if dir.Default {
			defaults = append(defaults, dir)
		}
	}
	if len(defaults) > 0 {
		return defaults
	}
	return dirs
}

// PackageNamespaceBinding says which namespaces the project's declared package
// dependencies bind. Narrow is false when the project declares no dependency,
// or declares one whose namespace is unknown (an SFDX alias with no namespace
// binding); the caller then keeps its open tolerance. Sourceless lists the
// declared namespaces whose package source is absent: the package is installed
// in the org but Glade cannot see its fields.
type PackageNamespaceBinding struct {
	Narrow     bool
	Sourceless []string
}

// PackageNamespaceBinding reads the declared dependencies of this project only.
func (p Project) PackageNamespaceBinding() PackageNamespaceBinding {
	known := make(map[string]bool, len(p.ManagedPackageDependencies))
	var binding PackageNamespaceBinding
	for _, dep := range p.ManagedPackageDependencies {
		namespace := strings.TrimSpace(dep.Namespace)
		if namespace == "" {
			return PackageNamespaceBinding{}
		}
		key := strings.ToLower(namespace)
		known[key] = true
		sourcePresent := dep.Status == "loaded" && (dep.Project != nil || dep.ArtifactPath != "")
		if !sourcePresent {
			binding.Sourceless = append(binding.Sourceless, namespace)
		}
	}
	for _, diag := range p.DependencyDiagnostics {
		if !known[strings.ToLower(strings.TrimSpace(diag.Namespace))] {
			return PackageNamespaceBinding{}
		}
	}
	binding.Narrow = len(known) > 0
	if !binding.Narrow {
		binding.Sourceless = nil
	}
	return binding
}

// DependencyStatusDeclared marks a namespace-only declaration from glade.yml
// project.externalNamespaces: an installed package without source. It is
// open like a dependency whose source is missing, without a diagnostic.
const DependencyStatusDeclared = "declared"

// appendDeclaredExternalNamespaces adds each declared external namespace that
// no other dependency entry already names; a configured source or artifact
// for the same namespace wins.
func appendDeclaredExternalNamespaces(deps []ManagedPackageDependency, namespaces []string) []ManagedPackageDependency {
	if len(namespaces) == 0 {
		return deps
	}
	seen := make(map[string]bool, len(deps)+len(namespaces))
	for _, dep := range deps {
		seen[strings.ToLower(strings.TrimSpace(dep.Namespace))] = true
	}
	for _, namespace := range namespaces {
		namespace = strings.TrimSpace(namespace)
		key := strings.ToLower(namespace)
		if namespace == "" || seen[key] {
			continue
		}
		seen[key] = true
		deps = append(deps, ManagedPackageDependency{Namespace: namespace, Status: DependencyStatusDeclared})
	}
	return deps
}

func loadManagedPackageDependencies(configured []config.ManagedPackageDependency, remaps []namespaceremap.Rule, v *inputview.View, stack map[string]bool) ([]ManagedPackageDependency, []DependencyDiagnostic) {
	deps := make([]ManagedPackageDependency, 0, len(configured))
	var diagnostics []DependencyDiagnostic
	for _, dep := range configured {
		projectDep := ManagedPackageDependency{
			Namespace:    dep.Namespace,
			SourceRoot:   dep.SourceRoot,
			ArtifactPath: dep.ArtifactPath,
			Version:      dep.Version,
		}
		if dep.Namespace == "" || (dep.SourceRoot == "" && dep.ArtifactPath == "") {
			projectDep.Status = "invalid"
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  dep.Namespace,
				SourceRoot: dep.SourceRoot,
				Version:    dep.Version,
				Status:     "invalid",
				Code:       "dependency_invalid",
				Message:    "managed package dependency requires namespace and sourceRoot or artifactPath",
			})
			deps = append(deps, projectDep)
			continue
		}
		if dep.ArtifactPath != "" {
			if err := loadManagedPackageArtifactMetadata(v, dep.ArtifactPath, &projectDep); err != nil {
				status, code := managedPackageArtifactDiagnostic(err)
				projectDep.Status = status
				diagnostics = append(diagnostics, DependencyDiagnostic{
					Namespace:  dep.Namespace,
					SourceRoot: dep.ArtifactPath,
					Version:    dep.Version,
					Status:     status,
					Code:       code,
					Message:    err.Error(),
				})
				deps = append(deps, projectDep)
				continue
			}
			projectDep.Status = "loaded"
			deps = append(deps, projectDep)
			continue
		}
		info, err := v.Stat(dep.SourceRoot)
		if err != nil || !info.IsDir() {
			projectDep.Status = "missing"
			message := "managed package dependency source root not found"
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				message = err.Error()
			}
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  dep.Namespace,
				SourceRoot: dep.SourceRoot,
				Version:    dep.Version,
				Status:     "missing",
				Code:       "dependency_missing",
				Message:    message,
			})
			deps = append(deps, projectDep)
			continue
		}
		loaded, err := load(dep.SourceRoot, v, stack, true)
		if err != nil {
			projectDep.Status = "load_error"
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  dep.Namespace,
				SourceRoot: dep.SourceRoot,
				Version:    dep.Version,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    err.Error(),
			})
			deps = append(deps, projectDep)
			continue
		}
		loadedSourceNamespace := loaded.Namespace
		matchedRemaps := matchingNamespaceRemaps(remaps, loadedSourceNamespace, dep.Namespace)
		if sourceNamespaceRemapRequired(loadedSourceNamespace, dep.Namespace) && len(matchedRemaps) == 0 {
			projectDep.Status = "namespace_mismatch"
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  dep.Namespace,
				SourceRoot: dep.SourceRoot,
				Version:    dep.Version,
				Status:     "namespace_mismatch",
				Code:       "dependency_namespace_remap_missing",
				Message:    fmt.Sprintf("managed package dependency source namespace %q differs from configured namespace %q; add project.namespaceRemaps: [\"%s:%s\"]", loadedSourceNamespace, dep.Namespace, loadedSourceNamespace, dep.Namespace),
			})
			deps = append(deps, projectDep)
			continue
		}
		loaded.NamespaceRemaps = appendNamespaceRemaps(loaded.NamespaceRemaps, matchedRemaps...)
		loaded.Namespace = dep.Namespace
		projectDep.Project = &loaded
		projectDep.Status = "loaded"
		deps = append(deps, projectDep)
	}
	return deps, diagnostics
}

func loadLocalSFDXPackageDependencies(root string, cfg sfdxProject, p Project, stack map[string]bool, dependencyCfg config.Config, dependencyCfgOK, loadManagedDependenciesFromConfig bool, dependencyPaths []string) ([]ManagedPackageDependency, []DependencyDiagnostic) {
	deps := append([]ManagedPackageDependency(nil), p.ManagedPackageDependencies...)
	diagnostics := append([]DependencyDiagnostic(nil), p.DependencyDiagnostics...)
	packageNames := sfdxPackageDependencyNames(cfg)
	explicitNames := make(map[string]bool)
	if dependencyCfgOK {
		configuredLocal := matchingConfiguredLocalPackageDependencies(packageNames, dependencyCfg.Project.Dependencies)
		for _, dep := range configuredLocal {
			explicitNames[normalizeSFDXPackageName(dep.Name)] = true
		}
		if len(explicitNames) > 0 {
			deps, diagnostics = removeManagedDependencyOverrides(deps, diagnostics, explicitNames)
		}
		localDeps, localDiagnostics := loadConfiguredLocalPackageDependencies(cfg, configuredLocal, p.inputs, stack)
		for _, dep := range localDeps {
			if !managedPackageDependencyViewLoaded(deps, dep) {
				deps = append(deps, dep)
			}
		}
		diagnostics = append(diagnostics, localDiagnostics...)

		if loadManagedDependenciesFromConfig {
			configured := matchingConfiguredManagedPackageDependencies(packageNames, dependencyCfg.Project.ManagedPackageDependencies)
			if len(explicitNames) > 0 {
				configured = filterManagedDependencies(configured, explicitNames)
			}
			configDeps, configDiagnostics := loadManagedPackageDependencies(configured, dependencyCfg.Project.NamespaceRemaps, p.inputs, stack)
			for _, dep := range configDeps {
				if managedPackageDependencySourceLoaded(p.inputs, deps, dep.SourceRoot) || managedPackageDependencyNamespaceLoaded(deps, dep.Namespace) {
					continue
				}
				deps = append(deps, dep)
			}
			diagnostics = append(diagnostics, configDiagnostics...)
		}
	}
	siblingScan := SiblingDependencyScanEnabled(dependencyCfg, dependencyCfgOK)
	for _, packageName := range packageNames {
		if explicitNames[normalizeSFDXPackageName(packageName)] {
			continue
		}
		if managedPackageDependencyNamespaceLoaded(deps, packageName) {
			continue
		}
		// Resolution is deterministic by default: only project.dependencies,
		// project.managedPackageDependencies and project.dependencyPaths supply
		// a dependency. Looking in the directories beside the project is an
		// opt-in (project.siblingDependencyScan or --sibling-dependencies),
		// because it makes the result depend on what else is on disk.
		depRoots := findLocalSFDXPackageDependencyRoots(p.inputs, root, packageName, siblingScan, siblingScan && sfdxProjectHasPackageAlias(cfg, packageName), dependencyPaths)
		if len(depRoots) == 0 {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace: packageName,
				Status:    "missing",
				Code:      "dependency_missing",
				Message: fmt.Sprintf("declared SFDX package dependency %q has no configured source or artifact; "+
					"add the directory that holds its sfdx-project.json (or a parent of it) to glade.yml, "+
					"for example project.dependencyPaths: [\"../path/to/%s\"], "+
					"or project.managedPackageDependencies for a namespaced package; "+
					"sibling directories are searched only with project.siblingDependencyScan: true "+
					"or --sibling-dependencies", packageName, packageName),
			})
			continue
		}
		if len(depRoots) > 1 {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace: packageName,
				Status:    "ambiguous",
				Code:      "dependency_ambiguous",
				Message:   "declared SFDX package dependency matches multiple local projects: " + strings.Join(depRoots, ", "),
			})
			continue
		}
		depRoot := depRoots[0]
		if managedPackageDependencySourceLoaded(p.inputs, deps, depRoot) {
			continue
		}
		loaded, err := load(depRoot, p.inputs, stack, true, packageNames...)
		if err != nil {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: depRoot,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    err.Error(),
			})
			continue
		}
		if loaded.Root == "" {
			continue
		}
		namespace := loaded.Namespace
		if namespace == "" {
			namespace = p.Namespace
		}
		deps = append(deps, ManagedPackageDependency{
			Namespace:  namespace,
			SourceRoot: depRoot,
			Project:    &loaded,
			Status:     "loaded",
		})
	}
	for _, depRoot := range findReferencedNamespaceSiblingSFDXPackageDependencyRoots(root, packageNames, p, siblingScan) {
		if sameFilePath(p.inputs, depRoot, root) || managedPackageDependencySourceLoaded(p.inputs, deps, depRoot) {
			continue
		}
		loaded, err := load(depRoot, p.inputs, stack, true)
		if err != nil {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: depRoot,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    err.Error(),
			})
			continue
		}
		if loaded.Root == "" || loaded.Namespace == "" || managedPackageDependencyNamespaceLoaded(deps, loaded.Namespace) {
			continue
		}
		deps = append(deps, ManagedPackageDependency{
			Namespace:  loaded.Namespace,
			SourceRoot: depRoot,
			Project:    &loaded,
			Status:     "loaded",
		})
	}
	return deps, diagnostics
}

func matchingConfiguredLocalPackageDependencies(packageNames []string, configured []config.LocalPackageDependency) []config.LocalPackageDependency {
	wanted := make(map[string]bool, len(packageNames))
	for _, name := range packageNames {
		if normalized := normalizeSFDXPackageName(name); normalized != "" {
			wanted[normalized] = true
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	matched := make([]config.LocalPackageDependency, 0, len(configured))
	for _, dep := range configured {
		if wanted[normalizeSFDXPackageName(dep.Name)] {
			matched = append(matched, dep)
		}
	}
	return matched
}

func removeManagedDependencyOverrides(deps []ManagedPackageDependency, diagnostics []DependencyDiagnostic, names map[string]bool) ([]ManagedPackageDependency, []DependencyDiagnostic) {
	filteredDeps := deps[:0]
	for _, dep := range deps {
		if names[normalizeSFDXPackageName(dep.Namespace)] {
			continue
		}
		filteredDeps = append(filteredDeps, dep)
	}
	filteredDiagnostics := diagnostics[:0]
	for _, diagnostic := range diagnostics {
		if names[normalizeSFDXPackageName(diagnostic.Namespace)] {
			continue
		}
		filteredDiagnostics = append(filteredDiagnostics, diagnostic)
	}
	return filteredDeps, filteredDiagnostics
}

func filterManagedDependencies(configured []config.ManagedPackageDependency, names map[string]bool) []config.ManagedPackageDependency {
	filtered := configured[:0]
	for _, dep := range configured {
		if names[normalizeSFDXPackageName(dep.Namespace)] {
			continue
		}
		filtered = append(filtered, dep)
	}
	return filtered
}

func loadConfiguredLocalPackageDependencies(consumer sfdxProject, configured []config.LocalPackageDependency, v *inputview.View, stack map[string]bool) ([]ManagedPackageDependency, []DependencyDiagnostic) {
	deps := make([]ManagedPackageDependency, 0, len(configured))
	var diagnostics []DependencyDiagnostic
	for _, configuredDep := range configured {
		root := configuredDep.Path
		info, err := v.Stat(root)
		if err != nil {
			status, code := "load_error", "dependency_load_error"
			if errors.Is(err, os.ErrNotExist) {
				status, code = "missing", "dependency_missing"
			}
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: root,
				Status:     status,
				Code:       code,
				Message:    fmt.Sprintf("configured source for package dependency %q could not be read: %v", configuredDep.Name, err),
			})
			continue
		}
		if !info.IsDir() {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: root,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    fmt.Sprintf("configured source for package dependency %q is not a directory", configuredDep.Name),
			})
			continue
		}

		var requestedPackages []string
		if configuredDep.Package != "" {
			dependencyProject, err := loadSFDXProject(root)
			if err != nil {
				diagnostics = append(diagnostics, DependencyDiagnostic{
					SourceRoot: root,
					Status:     "load_error",
					Code:       "dependency_load_error",
					Message:    fmt.Sprintf("configured source for package dependency %q could not be loaded: %v", configuredDep.Name, err),
				})
				continue
			}
			if !dependencyProject.HasManifest || !sfdxProjectDeclaresPackage(dependencyProject, normalizeSFDXPackageName(configuredDep.Package)) {
				diagnostics = append(diagnostics, DependencyDiagnostic{
					SourceRoot: root,
					Status:     "missing",
					Code:       "dependency_package_missing",
					Message:    fmt.Sprintf("configured source for package dependency %q does not declare package %q", configuredDep.Name, configuredDep.Package),
				})
				continue
			}
			requestedPackages = []string{configuredDep.Package}
		} else if dependencyProject, err := loadSFDXProject(root); err == nil && dependencyProject.HasManifest &&
			sfdxProjectDeclaresPackage(dependencyProject, normalizeSFDXPackageName(configuredDep.Name)) {
			// With no explicit package, a mapping name that is itself a package of
			// the source project selects that package. Two mappings to the same
			// source then load their own package directories instead of both
			// collapsing onto the default package view.
			requestedPackages = []string{configuredDep.Name}
		}

		loaded, err := load(root, v, stack, true, requestedPackages...)
		if err != nil {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: root,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    fmt.Sprintf("configured source for package dependency %q could not be loaded: %v", configuredDep.Name, err),
			})
			continue
		}
		if loaded.Root == "" {
			diagnostics = append(diagnostics, DependencyDiagnostic{
				SourceRoot: root,
				Status:     "load_error",
				Code:       "dependency_load_error",
				Message:    fmt.Sprintf("configured source for package dependency %q creates a dependency cycle", configuredDep.Name),
			})
			continue
		}
		version := configuredDep.Version
		if version == "" {
			version = sfdxPackageDependencyVersion(consumer, configuredDep.Name)
		}
		deps = append(deps, ManagedPackageDependency{
			Namespace:  loaded.Namespace,
			SourceRoot: root,
			Version:    version,
			Project:    &loaded,
			Status:     "loaded",
		})
	}
	return deps, diagnostics
}

func sfdxPackageDependencyVersion(cfg sfdxProject, packageName string) string {
	wanted := normalizeSFDXPackageName(packageName)
	for _, dir := range cfg.PackageDirectories {
		for _, dependency := range dir.Dependencies {
			if normalizeSFDXPackageName(dependency.Package) == wanted {
				return dependency.VersionNumber
			}
		}
	}
	return ""
}

func managedPackageDependencyViewLoaded(deps []ManagedPackageDependency, candidate ManagedPackageDependency) bool {
	if candidate.Project == nil {
		return false
	}
	wanted := dependencyPackageViewKey(candidate.Project.Root, candidate.Project.PackageDirectories)
	for _, dep := range deps {
		if dep.Project == nil || dep.Version != candidate.Version {
			continue
		}
		if dependencyPackageViewKey(dep.Project.Root, dep.Project.PackageDirectories) == wanted {
			return true
		}
	}
	return false
}

func matchingConfiguredManagedPackageDependencies(packageNames []string, configured []config.ManagedPackageDependency) []config.ManagedPackageDependency {
	wanted := make(map[string]bool, len(packageNames))
	for _, name := range packageNames {
		if normalized := normalizeSFDXPackageName(name); normalized != "" {
			wanted[normalized] = true
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	matched := make([]config.ManagedPackageDependency, 0, len(configured))
	for _, dep := range configured {
		if wanted[normalizeSFDXPackageName(dep.Namespace)] {
			matched = append(matched, dep)
		}
	}
	return matched
}

func sfdxPackageDependencyNames(cfg sfdxProject) []string {
	seen := make(map[string]bool)
	declared := make(map[string]bool)
	for _, dir := range cfg.PackageDirectories {
		if name := normalizeSFDXPackageName(dir.Package); name != "" {
			declared[name] = true
		}
	}
	var names []string
	for _, dir := range cfg.PackageDirectories {
		for _, dep := range dir.Dependencies {
			name := normalizeSFDXPackageName(dep.Package)
			// A dependency between package directories in this manifest is
			// already represented by the loaded project source. It is not an
			// external managed-package dependency that needs a separate root.
			if name == "" || declared[name] || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, dep.Package)
		}
	}
	return names
}

// SiblingDependencyScanEnvVar turns on sibling-directory dependency lookup for
// the process. The CLI sets it for --sibling-dependencies so child processes
// such as the test daemon see the same choice.
const SiblingDependencyScanEnvVar = "GLADE_SIBLING_DEPENDENCIES"

// SiblingDependencyScanEnabled reports whether declared SFDX package
// dependencies may be resolved from sibling project directories. It is off
// unless the project's glade.yml sets project.siblingDependencyScan: true or the
// process opted in with --sibling-dependencies.
func SiblingDependencyScanEnabled(cfg config.Config, cfgOK bool) bool {
	if cfgOK && cfg.Project.SiblingDependencyScan {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv(SiblingDependencyScanEnvVar))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func findLocalSFDXPackageDependencyRoots(v *inputview.View, root, packageName string, allowSiblingScan, allowWorkspaceScan bool, dependencyPaths []string) []string {
	wanted := normalizeSFDXPackageName(packageName)
	if wanted == "" {
		return nil
	}
	root = filepath.Clean(root)
	seen := make(map[string]bool)
	var matches []string
	for _, candidate := range localSFDXPackageDependencyCandidates(v, root, packageName, allowSiblingScan, allowWorkspaceScan, dependencyPaths) {
		if sameFilePath(v, candidate, root) || seen[candidate] {
			continue
		}
		seen[candidate] = true
		cfg, err := loadSFDXProjectWithInputs(candidate, v)
		if err != nil || !sfdxProjectDeclaresPackage(cfg, wanted) {
			continue
		}
		duplicate := false
		for _, match := range matches {
			if sameFilePath(v, match, candidate) {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		matches = append(matches, candidate)
	}
	sort.Strings(matches)
	return matches
}

func findReferencedNamespaceSiblingSFDXPackageDependencyRoots(root string, packageNames []string, p Project, allowSiblingScan bool) []string {
	if !allowSiblingScan {
		return nil
	}
	unresolved := make(map[string]bool, len(packageNames))
	for _, packageName := range packageNames {
		if normalized := normalizeSFDXPackageName(packageName); normalized != "" {
			unresolved[normalized] = true
		}
	}
	if len(unresolved) == 0 {
		return nil
	}
	parent := filepath.Dir(filepath.Clean(root))
	var candidates []struct{ root, namespace string }
	for _, candidate := range localSFDXSiblingProjectCandidates(p.inputs, parent) {
		if sameFilePath(p.inputs, candidate, root) {
			continue
		}
		cfg, err := loadSFDXProject(candidate)
		if err != nil {
			continue
		}
		for _, dir := range cfg.PackageDirectories {
			delete(unresolved, normalizeSFDXPackageName(dir.Package))
		}
		namespace := strings.TrimSpace(cfg.Namespace)
		if namespace == "" || strings.EqualFold(namespace, p.Namespace) {
			continue
		}
		candidates = append(candidates, struct{ root, namespace string }{candidate, namespace})
	}
	tokens := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		tokens[candidate.namespace+"__"] = false
	}
	for _, pkgRoot := range packageRoots(p.inputs, root, p.PackageDirectories, true) {
		referencesNamespaceTokensInRoot(p.inputs, pkgRoot, tokens)
	}
	var roots []string
	for _, candidate := range candidates {
		if tokens[candidate.namespace+"__"] {
			roots = append(roots, candidate.root)
		}
	}
	return roots
}

func localSFDXPackageDependencyCandidates(v *inputview.View, root, packageName string, allowSiblingScan, allowWorkspaceScan bool, dependencyPaths []string) []string {
	seen := make(map[string]bool)
	var candidates []string
	add := func(dir string) {
		dir = filepath.Clean(dir)
		if dir == "." || dir == string(filepath.Separator) || seen[dir] {
			return
		}
		seen[dir] = true
		candidates = append(candidates, dir)
	}
	parent := filepath.Dir(filepath.Clean(root))
	grandparent := filepath.Dir(parent)
	if allowSiblingScan {
		for _, base := range []string{parent, grandparent} {
			if base == "" || base == "." {
				continue
			}
			add(base)
			for _, name := range localSFDXPackageDependencyDirNames(packageName) {
				if name == "" {
					continue
				}
				add(filepath.Join(base, name))
				add(filepath.Join(base, "packages", name))
			}
		}
		for _, candidate := range localSFDXSiblingProjectCandidates(v, parent) {
			add(candidate)
		}
	}
	// Explicit project.dependencyPaths: each entry is itself a candidate
	// project or a directory whose children are candidate projects.
	for _, dir := range dependencyPaths {
		add(dir)
		for _, candidate := range localSFDXSiblingProjectCandidates(v, dir) {
			add(candidate)
		}
	}
	if allowWorkspaceScan {
		// Some SFDX workspaces keep package sources in category directories
		// beside the consumer (for example, flow_action_components and
		// flow_screen_components). The packageAliases entry is the explicit
		// Salesforce identity that makes this bounded workspace lookup safe;
		// without it, retain the historical parent/grandparent-only search.
		for _, category := range localSFDXDirectoryChildren(v, grandparent) {
			for _, candidate := range localSFDXDirectoryChildren(v, category) {
				add(candidate)
			}
		}
	}
	return candidates
}

func localSFDXDirectoryChildren(v *inputview.View, parent string) []string {
	entries, err := v.ReadDirNonHidden(parent)
	if err != nil {
		return nil
	}
	children := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		children = append(children, filepath.Join(parent, entry.Name()))
	}
	sort.Strings(children)
	return children
}

func sfdxProjectHasPackageAlias(cfg sfdxProject, packageName string) bool {
	wanted := normalizeSFDXPackageName(packageName)
	if wanted == "" {
		return false
	}
	for alias := range cfg.PackageAliases {
		if normalizeSFDXPackageName(alias) == wanted {
			return true
		}
	}
	return false
}

func localSFDXSiblingProjectCandidates(v *inputview.View, parent string) []string {
	entries, err := v.ReadDirNonHidden(parent)
	if err != nil {
		return nil
	}
	candidates := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		candidate := filepath.Join(parent, entry.Name())
		info, err := v.Stat(filepath.Join(candidate, "sfdx-project.json"))
		if err == nil && !info.IsDir() {
			candidates = append(candidates, candidate)
		}
	}
	sort.Strings(candidates)
	return candidates
}

func localSFDXPackageDependencyDirNames(packageName string) []string {
	raw := strings.TrimSpace(packageName)
	if i := strings.Index(raw, "@"); i >= 0 {
		raw = strings.TrimSpace(raw[:i])
	}
	normalized := normalizeSFDXPackageName(raw)
	var names []string
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || strings.ContainsAny(name, `/\`) {
			return
		}
		for _, existing := range names {
			if existing == name {
				return
			}
		}
		names = append(names, name)
	}
	add(normalized)
	add(raw)
	add(strings.ReplaceAll(normalized, " ", "-"))
	add(strings.ReplaceAll(normalized, " ", "_"))
	add(strings.ReplaceAll(normalized, " ", ""))
	return names
}

func sfdxProjectDeclaresPackage(cfg sfdxProject, wanted string) bool {
	for _, dir := range cfg.PackageDirectories {
		if normalizeSFDXPackageName(dir.Package) == wanted {
			return true
		}
	}
	return false
}

func projectRootReferencesNamespaceToken(root string, p Project, namespace string) bool {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return false
	}
	token := namespace + "__"
	for _, pkgRoot := range packageRoots(p.inputs, root, p.PackageDirectories, true) {
		if referencesNamespaceTokenInRoot(p.inputs, pkgRoot, token) {
			return true
		}
	}
	return false
}

func referencesNamespaceTokenInRoot(v *inputview.View, root, token string) bool {
	tokens := map[string]bool{token: false}
	referencesNamespaceTokensInRoot(v, root, tokens)
	return tokens[token]
}

func referencesNamespaceTokensInRoot(v *inputview.View, root string, tokens map[string]bool) {
	remaining := 0
	for _, found := range tokens {
		if !found {
			remaining++
		}
	}
	if remaining == 0 {
		return
	}
	_ = v.WalkDirNonHidden(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if shouldSkipDir(d.Name()) && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !namespaceReferenceCandidatePath(path) {
			return nil
		}
		data, err := v.ReadFile(path)
		if err != nil {
			return nil
		}
		for token, found := range tokens {
			if !found && strings.Contains(string(data), token) {
				tokens[token] = true
				remaining--
			}
		}
		if remaining == 0 {
			return errFoundNamespaceReference
		}
		return nil
	})
}

var errFoundNamespaceReference = errors.New("found namespace reference")

func namespaceReferenceCandidatePath(path string) bool {
	lower := strings.ToLower(path)
	for _, suffix := range []string{
		".cls",
		".trigger",
		".object",
		".object-meta.xml",
		".field-meta.xml",
		".fieldset-meta.xml",
		".recordtype-meta.xml",
		".validationrule-meta.xml",
		".layout-meta.xml",
		".permissionset-meta.xml",
		".profile-meta.xml",
	} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func normalizeSFDXPackageName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if i := strings.Index(name, "@"); i >= 0 {
		name = name[:i]
	}
	return strings.ToLower(strings.TrimSpace(name))
}

func managedPackageDependencySourceLoaded(v *inputview.View, deps []ManagedPackageDependency, sourceRoot string) bool {
	for _, dep := range deps {
		if dep.SourceRoot != "" && sameFilePath(v, dep.SourceRoot, sourceRoot) {
			return true
		}
	}
	return false
}

func managedPackageDependencyNamespaceLoaded(deps []ManagedPackageDependency, namespace string) bool {
	namespace = normalizeSFDXPackageName(namespace)
	if namespace == "" {
		return false
	}
	for _, dep := range deps {
		if normalizeSFDXPackageName(dep.Namespace) == namespace {
			return true
		}
	}
	return false
}

func sameFilePath(v *inputview.View, left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	if leftInfo, leftErr := v.Stat(left); leftErr == nil {
		if rightInfo, rightErr := v.Stat(right); rightErr == nil && os.SameFile(leftInfo, rightInfo) {
			return true
		}
	}
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	if leftErr == nil {
		left = leftAbs
	}
	if rightErr == nil {
		right = rightAbs
	}
	return filepath.Clean(left) == filepath.Clean(right)
}

func matchingNamespaceRemaps(rules []namespaceremap.Rule, loadedNamespace, configuredNamespace string) []namespaceremap.Rule {
	var matched []namespaceremap.Rule
	for _, rule := range rules {
		if strings.EqualFold(loadedNamespace, rule.From) && strings.EqualFold(configuredNamespace, rule.To) {
			matched = append(matched, rule)
		}
	}
	return matched
}

func sourceNamespaceRemapRequired(loadedNamespace, configuredNamespace string) bool {
	loadedNamespace = strings.TrimSpace(loadedNamespace)
	configuredNamespace = strings.TrimSpace(configuredNamespace)
	return loadedNamespace != "" && configuredNamespace != "" && !strings.EqualFold(loadedNamespace, configuredNamespace)
}

func appendNamespaceRemaps(base []namespaceremap.Rule, extra ...namespaceremap.Rule) []namespaceremap.Rule {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[string]bool, len(base)+len(extra))
	for _, rule := range base {
		seen[namespaceRemapKey(rule)] = true
	}
	for _, rule := range extra {
		key := namespaceRemapKey(rule)
		if seen[key] {
			continue
		}
		seen[key] = true
		base = append(base, rule)
	}
	return base
}

func namespaceRemapKey(rule namespaceremap.Rule) string {
	return strings.ToLower(rule.From) + "\x00" + strings.ToLower(rule.To)
}

func loadPackageShims(configured []config.PackageShim, v *inputview.View, stack map[string]bool, diagnostics []DependencyDiagnostic) ([]PackageShim, []DependencyDiagnostic) {
	shims := make([]PackageShim, 0, len(configured))
	for _, shim := range configured {
		projectShim := PackageShim{
			Namespace:  shim.Namespace,
			SourceRoot: shim.SourceRoot,
		}
		if shim.Namespace == "" || shim.SourceRoot == "" {
			projectShim.Status = "invalid"
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  shim.Namespace,
				SourceRoot: shim.SourceRoot,
				Status:     "invalid",
				Code:       "package_shim_invalid",
				Message:    "package shim requires namespace and sourceRoot",
			})
			shims = append(shims, projectShim)
			continue
		}
		info, err := v.Stat(shim.SourceRoot)
		if err != nil || !info.IsDir() {
			projectShim.Status = "missing"
			message := "package shim source root not found"
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				message = err.Error()
			}
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  shim.Namespace,
				SourceRoot: shim.SourceRoot,
				Status:     "missing",
				Code:       "package_shim_missing",
				Message:    message,
			})
			shims = append(shims, projectShim)
			continue
		}
		loaded, err := load(shim.SourceRoot, v, stack, true)
		if err != nil {
			projectShim.Status = "load_error"
			diagnostics = append(diagnostics, DependencyDiagnostic{
				Namespace:  shim.Namespace,
				SourceRoot: shim.SourceRoot,
				Status:     "load_error",
				Code:       "package_shim_load_error",
				Message:    err.Error(),
			})
			shims = append(shims, projectShim)
			continue
		}
		loaded.Namespace = shim.Namespace
		projectShim.Project = &loaded
		projectShim.Status = "loaded"
		shims = append(shims, projectShim)
	}
	return shims, diagnostics
}

type managedPackageArtifactError struct {
	status  string
	code    string
	message string
}

type managedPackageArtifactMetadata struct {
	SchemaVersion    int    `json:"schemaVersion"`
	Namespace        string `json:"namespace"`
	Version          string `json:"version"`
	SourceHash       string `json:"sourceHash"`
	SourceAPIVersion string `json:"sourceApiVersion"`
	ApexTypes        []struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"apexTypes"`
	Objects []struct {
		Name string `json:"name"`
	} `json:"objects"`
}

func (e managedPackageArtifactError) Error() string {
	return e.message
}

func newManagedPackageArtifactError(status, code, message string) error {
	return managedPackageArtifactError{status: status, code: code, message: message}
}

func managedPackageArtifactDiagnostic(err error) (string, string) {
	var artifactErr managedPackageArtifactError
	if errors.As(err, &artifactErr) {
		return artifactErr.status, artifactErr.code
	}
	if errors.Is(err, os.ErrNotExist) {
		return "missing", "dependency_missing"
	}
	return "load_error", "dependency_load_error"
}

func loadManagedPackageArtifactMetadata(v *inputview.View, path string, dep *ManagedPackageDependency) error {
	info, err := v.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return newManagedPackageArtifactError("missing", "dependency_missing", "managed package dependency artifact not found")
		}
		return newManagedPackageArtifactError("load_error", "dependency_load_error", err.Error())
	}
	if info.IsDir() {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", "managed package dependency artifact path is a directory")
	}
	data, err := v.ReadFile(path)
	if err != nil {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", err.Error())
	}
	var metadata managedPackageArtifactMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", err.Error())
	}
	if issues := validateManagedPackageArtifactMetadata(metadata); len(issues) > 0 {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", "managed package dependency artifact invalid: "+strings.Join(issues, "; "))
	}
	if strings.TrimSpace(metadata.Namespace) == "" {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", "managed package dependency artifact namespace is required")
	}
	if !strings.EqualFold(metadata.Namespace, dep.Namespace) {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", "managed package dependency artifact namespace does not match configured namespace")
	}
	if dep.Version != "" && strings.TrimSpace(metadata.Version) == "" {
		return newManagedPackageArtifactError("load_error", "dependency_load_error", "managed package dependency artifact version is required when config pins a version")
	}
	if dep.Version != "" && dep.Version != metadata.Version {
		return newManagedPackageArtifactError("version_mismatch", "dependency_version_mismatch", fmt.Sprintf("managed package dependency artifact version %q does not match configured version %q", metadata.Version, dep.Version))
	}
	if dep.Version == "" {
		dep.Version = metadata.Version
	}
	return nil
}

func validateManagedPackageArtifactMetadata(metadata managedPackageArtifactMetadata) []string {
	issues := make([]string, 0)
	if metadata.SchemaVersion > 2 {
		issues = append(issues, fmt.Sprintf("unsupported artifact schemaVersion %d", metadata.SchemaVersion))
	}
	if strings.TrimSpace(metadata.Namespace) == "" {
		issues = append(issues, "namespace is required")
	}
	if strings.TrimSpace(metadata.SourceHash) == "" {
		issues = append(issues, "sourceHash is required")
	}
	if metadata.SchemaVersion == 2 {
		if strings.TrimSpace(metadata.SourceAPIVersion) == "" {
			issues = append(issues, "sourceApiVersion is required")
		} else if _, err := apexversion.PreserveSource(metadata.SourceAPIVersion); err != nil {
			issues = append(issues, err.Error())
		}
	}
	for _, typ := range metadata.ApexTypes {
		if strings.TrimSpace(typ.Name) == "" {
			issues = append(issues, "apex type name is required")
		}
		if strings.TrimSpace(typ.Namespace) == "" {
			issues = append(issues, "apex type "+typ.Name+" is missing namespace")
		}
	}
	for _, object := range metadata.Objects {
		if strings.TrimSpace(object.Name) == "" {
			issues = append(issues, "object name is required")
		}
	}
	return issues
}

func loadSFDXProject(root string) (sfdxProject, error) { return loadSFDXProjectWithInputs(root, nil) }

func loadSFDXProjectWithInputs(root string, v *inputview.View) (sfdxProject, error) {
	path := filepath.Join(root, "sfdx-project.json")
	data, err := v.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return sfdxProject{PackageDirectories: []PackageDirectory{{Path: "."}}}, nil
		}
		return sfdxProject{}, err
	}

	var cfg sfdxProject
	if err := json.Unmarshal(data, &cfg); err != nil {
		return sfdxProject{}, err
	}
	cfg.HasManifest = true
	cfg.manifestDigest = sha256.Sum256(data)
	return cfg, nil
}

// PackageRoots returns the absolute, cleaned package directories the loader
// resolves for this project, including entries that sit outside Root.
func (p Project) PackageRoots() []string {
	if strings.TrimSpace(p.Root) == "" {
		return nil
	}
	return packageRoots(p.inputs, p.Root, p.PackageDirectories, false)
}

func packageRoots(v *inputview.View, root string, packageDirs []PackageDirectory, includeConventionalRoots bool) []string {
	seen := make(map[string]bool)
	var roots []string
	add := func(rel string) {
		if rel == "" {
			return
		}
		abs := filepath.Clean(filepath.Join(root, filepath.FromSlash(rel)))
		if seen[abs] {
			return
		}
		seen[abs] = true
		roots = append(roots, abs)
	}
	for _, pkg := range packageDirs {
		add(pkg.Path)
	}
	if !includeConventionalRoots {
		return roots
	}
	for _, rel := range []string{"src", "force-app", "sfdx-source", "unpackaged"} {
		abs := filepath.Clean(filepath.Join(root, filepath.FromSlash(rel)))
		if hasCoveredRoot(abs, roots) {
			continue
		}
		if fi, err := v.Stat(abs); err == nil && fi.IsDir() {
			add(rel)
		}
	}
	return roots
}

func hasCoveredRoot(root string, roots []string) bool {
	for _, existing := range roots {
		if existing == root || strings.HasPrefix(existing, root+string(filepath.Separator)) || strings.HasPrefix(root, existing+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// unpackaged/pre and unpackaged/post hold setup metadata deployed around the
// source package before tests run (the CumulusCI convention; the stage
// directory itself is the declaration, with or without cumulusci.yml). Feed
// those roots through the ordinary collector and schema loader, including
// mdapi inline fields and recordTypes. Other unpackaged bundles are not
// deployed by default. Dependency package views keep their selected package
// boundary; their development setup is not installed.
// SetupMetadataRoots returns the existing unpackaged setup stage directories
// under Root. Load collects them for the consumer project only; dependency
// package views do not load their setup stages.
func (p Project) SetupMetadataRoots() []string {
	if strings.TrimSpace(p.Root) == "" {
		return nil
	}
	return setupMetadataRoots(p.Root, p.inputs)
}

func setupMetadataRoots(root string, v *inputview.View) []string {
	var roots []string
	for _, stage := range []string{"pre", "post"} {
		dir := filepath.Join(root, "unpackaged", stage)
		if info, err := v.Stat(dir); err == nil && info.IsDir() {
			roots = append(roots, dir)
		}
	}
	return roots
}

// collectAncestorSourceNamespaces includes project configs between the
// project root and a selected package root, which the package walk cannot see.
func collectAncestorSourceNamespaces(root, packageRoot string, p *Project) {
	root = filepath.Clean(root)
	dir := filepath.Dir(filepath.Clean(packageRoot))
	rel, err := filepath.Rel(root, dir)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return
	}
	for dir != root {
		recordSourceNamespace(dir, p)
		dir = filepath.Dir(dir)
	}
}

func recordSourceNamespace(dir string, p *Project) {
	p.ConfigCandidates = append(p.ConfigCandidates, filepath.Join(dir, "sfdx-project.json"))
	if cfg, err := loadSFDXProject(dir); err == nil && cfg.HasManifest {
		if p.SourceNamespaceRoots == nil {
			p.SourceNamespaceRoots = make(map[string]string)
		}
		p.SourceNamespaceRoots[dir] = strings.TrimSpace(cfg.Namespace)
	}
}

// hasNonCustomSiteRoot reports whether a .site-meta.xml file has a readable
// root element other than CustomSite, such as ExperienceBundle. A file that
// cannot be read or parsed stays a site file, so site seeding still reports it.
func (p *Project) hasNonCustomSiteRoot(path string) bool {
	data, err := p.ReadFile(path)
	if err != nil {
		return false
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		if root, ok := token.(xml.StartElement); ok {
			return root.Name.Local != "CustomSite"
		}
	}
}

// collectFiles walks one source root. ignore, when set, applies the
// deploy-time .forceignore rules; package directories pass it, while
// glade-only extra metadata dirs and setup stages do not.
func collectFiles(root string, p *Project, ignore *forceIgnoreSet) error {
	return collectFilesWalk(root, p, ignore, nil)
}

func collectFilesWalk(root string, p *Project, ignore *forceIgnoreSet, visit func(string, os.DirEntry) error) error {
	return p.inputs.WalkDirNonHidden(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && d.IsDir() && shouldSkipDir(d.Name()) {
			return filepath.SkipDir
		}
		if visit != nil {
			if vErr := visit(path, d); vErr != nil {
				return vErr
			}
		}
		if d.IsDir() || (path != root && strings.HasPrefix(d.Name(), ".")) {
			return nil
		}
		if ignore != nil && ignore.Ignored(path) {
			p.ForceIgnored = append(p.ForceIgnored, path)
			return nil
		}

		if d.Name() == "sfdx-project.json" {
			if dir := filepath.Clean(filepath.Dir(path)); dir != filepath.Clean(p.Root) {
				recordSourceNamespace(dir, p)
			}
			return nil
		}
		lower := strings.ToLower(path)
		// Files directly under an LWC root are outside any component bundle,
		// including names that otherwise resemble a different metadata type.
		if isLWCPath(lower) && strings.EqualFold(filepath.Base(filepath.Dir(path)), "lwc") {
			return nil
		}
		switch {
		case isStaticResourceContentFile(path):
			p.StaticResourceFiles = append(p.StaticResourceFiles, path)
		case strings.HasSuffix(lower, ".cls"), strings.HasSuffix(lower, ".trigger"):
			p.ApexFiles = append(p.ApexFiles, path)
		case strings.HasSuffix(lower, ".object-meta.xml"), strings.HasSuffix(lower, ".object") && isLegacyObjectPath(lower):
			p.ObjectFiles = append(p.ObjectFiles, path)
		case strings.HasSuffix(lower, ".field-meta.xml"):
			p.FieldFiles = append(p.FieldFiles, path)
		case strings.HasSuffix(lower, ".fieldset-meta.xml"):
			p.FieldSetFiles = append(p.FieldSetFiles, path)
		case strings.HasSuffix(lower, ".recordtype-meta.xml"):
			p.RecordTypeFiles = append(p.RecordTypeFiles, path)
		case strings.HasSuffix(lower, ".validationrule-meta.xml"):
			p.ValidationRuleFiles = append(p.ValidationRuleFiles, path)
		case strings.HasSuffix(lower, ".labels"), strings.HasSuffix(lower, ".labels-meta.xml"):
			p.LabelFiles = append(p.LabelFiles, path)
		case strings.HasSuffix(lower, ".translation"), strings.HasSuffix(lower, ".translation-meta.xml"):
			p.TranslationFiles = append(p.TranslationFiles, path)
		case strings.HasSuffix(lower, ".resource-meta.xml"), strings.HasSuffix(lower, ".staticresource-meta.xml"):
			p.StaticResourceMetas = append(p.StaticResourceMetas, path)
		case strings.HasSuffix(lower, ".datacategorygroup-meta.xml"):
			p.DataCategoryGroupFiles = append(p.DataCategoryGroupFiles, path)
		case strings.HasSuffix(lower, ".platformeventchannelmember-meta.xml"), strings.HasSuffix(lower, ".platformeventchannelmember"):
			p.PlatformEventChannelMemberFiles = append(p.PlatformEventChannelMemberFiles, path)
		case strings.HasSuffix(lower, ".cachepartition-meta.xml"):
			p.CachePartitionFiles = append(p.CachePartitionFiles, path)
		case strings.HasSuffix(lower, ".dwl-meta.xml"):
			p.DataWeaveMetas = append(p.DataWeaveMetas, path)
		case strings.HasSuffix(lower, ".dwl"):
			p.DataWeaveFiles = append(p.DataWeaveFiles, path)
		case strings.HasSuffix(lower, ".resource"):
			p.StaticResourceFiles = append(p.StaticResourceFiles, path)
		case strings.HasSuffix(lower, ".asset-meta.xml"):
			p.ContentAssetMetas = append(p.ContentAssetMetas, path)
		case strings.HasSuffix(lower, ".asset"):
			p.ContentAssetFiles = append(p.ContentAssetFiles, path)
		case strings.HasSuffix(lower, ".email"), strings.HasSuffix(lower, ".email-meta.xml"):
			p.EmailTemplateFiles = append(p.EmailTemplateFiles, path)
		case strings.HasSuffix(lower, ".xml") && strings.EqualFold(filepath.Base(filepath.Dir(path)), "emailservices"):
			p.EmailServiceFiles = append(p.EmailServiceFiles, path)
		case isFolderItemMetadataPath(lower, "reports", ".report"):
			p.ReportFiles = append(p.ReportFiles, path)
		case isFolderItemMetadataPath(lower, "dashboards", ".dashboard"):
			p.DashboardFiles = append(p.DashboardFiles, path)
		case isFolderMetadataPath(lower):
			p.FolderFiles = append(p.FolderFiles, path)
		case strings.HasSuffix(lower, ".paymentgatewayprovider"), strings.HasSuffix(lower, ".paymentgatewayprovider-meta.xml"):
			p.PaymentGatewayProviderFiles = append(p.PaymentGatewayProviderFiles, path)
		case strings.HasSuffix(lower, ".namedcredential"), strings.HasSuffix(lower, ".namedcredential-meta.xml"):
			p.NamedCredentialFiles = append(p.NamedCredentialFiles, path)
		case strings.HasSuffix(lower, ".remotesite"), strings.HasSuffix(lower, ".remotesite-meta.xml"):
			p.RemoteSiteFiles = append(p.RemoteSiteFiles, path)
		case strings.HasSuffix(lower, ".md-meta.xml"), strings.HasSuffix(lower, ".md") && isCustomMetadataPath(lower):
			p.CustomMetadataFiles = append(p.CustomMetadataFiles, path)
		case isFeatureParameterMetadataPath(path):
			p.FeatureParameterFiles = append(p.FeatureParameterFiles, path)
		case strings.HasSuffix(lower, ".autoresponserules-meta.xml"), strings.HasSuffix(lower, ".autoresponserules"):
			p.AutoResponseRuleFiles = append(p.AutoResponseRuleFiles, path)
		case strings.HasSuffix(lower, ".approvalprocess-meta.xml"), strings.HasSuffix(lower, ".approvalprocess"):
			p.ApprovalProcessFiles = append(p.ApprovalProcessFiles, path)
		case strings.HasSuffix(lower, ".assignmentrules-meta.xml"), strings.HasSuffix(lower, ".assignmentrules"):
			p.AssignmentRuleFiles = append(p.AssignmentRuleFiles, path)
		case strings.HasSuffix(lower, ".workflow-meta.xml"), strings.HasSuffix(lower, ".workflow"):
			p.WorkflowFiles = append(p.WorkflowFiles, path)
		case strings.HasSuffix(lower, ".flow-meta.xml"), strings.HasSuffix(lower, ".flow"):
			p.FlowFiles = append(p.FlowFiles, path)
		case strings.HasSuffix(lower, ".sharingrules"), strings.HasSuffix(lower, ".sharingrules-meta.xml"):
			p.OwnerSharingRuleFiles = append(p.OwnerSharingRuleFiles, path)
		case strings.HasSuffix(lower, ".group"), strings.HasSuffix(lower, ".group-meta.xml"):
			p.GroupFiles = append(p.GroupFiles, path)
		case strings.HasSuffix(lower, ".queue"), strings.HasSuffix(lower, ".queue-meta.xml"):
			p.QueueFiles = append(p.QueueFiles, path)
		case strings.HasSuffix(lower, ".role"), strings.HasSuffix(lower, ".role-meta.xml"):
			p.RoleFiles = append(p.RoleFiles, path)
		case strings.HasSuffix(lower, ".network"), strings.HasSuffix(lower, ".network-meta.xml"):
			p.NetworkFiles = append(p.NetworkFiles, path)
		case strings.HasSuffix(lower, ".site"):
			// SiteDotCom shares the suffix but lives in siteDotComSites. Its
			// content is a binary export, not CustomSite XML: a project
			// input, never a site to seed.
			if strings.EqualFold(filepath.Base(filepath.Dir(path)), "siteDotComSites") {
				p.ExperienceBundleMetaFiles = append(p.ExperienceBundleMetaFiles, path)
			} else {
				p.SiteFiles = append(p.SiteFiles, path)
			}
		case strings.HasSuffix(lower, ".site-meta.xml"):
			// ExperienceBundle metadata also uses this suffix. It is not a
			// site, but it is still a project input.
			if p.hasNonCustomSiteRoot(path) {
				p.ExperienceBundleMetaFiles = append(p.ExperienceBundleMetaFiles, path)
			} else {
				p.SiteFiles = append(p.SiteFiles, path)
			}
		case strings.HasSuffix(lower, ".profile"), strings.HasSuffix(lower, ".profile-meta.xml"):
			p.ProfileFiles = append(p.ProfileFiles, path)
		case strings.HasSuffix(lower, ".custompermission"), strings.HasSuffix(lower, ".custompermission-meta.xml"):
			p.CustomPermissionFiles = append(p.CustomPermissionFiles, path)
		case strings.HasSuffix(lower, ".permissionset"), strings.HasSuffix(lower, ".permissionset-meta.xml"):
			p.PermissionSetFiles = append(p.PermissionSetFiles, path)
		case strings.EqualFold(filepath.Base(path), "BusinessHours.settings-meta.xml"), strings.EqualFold(filepath.Base(path), "BusinessHours.settings"):
			p.BusinessHoursSettingsFiles = append(p.BusinessHoursSettingsFiles, path)
		case strings.EqualFold(filepath.Base(path), "Sharing.settings-meta.xml"), strings.EqualFold(filepath.Base(path), "Sharing.settings"):
			p.SharingSettingsFiles = append(p.SharingSettingsFiles, path)
		case strings.HasSuffix(lower, ".matchingrule"), strings.HasSuffix(lower, ".matchingrule-meta.xml"):
			p.MatchingRuleFiles = append(p.MatchingRuleFiles, path)
		case strings.HasSuffix(lower, ".duplicaterule"), strings.HasSuffix(lower, ".duplicaterule-meta.xml"):
			p.DuplicateRuleFiles = append(p.DuplicateRuleFiles, path)
		case strings.HasSuffix(lower, ".mutingpermissionset"), strings.HasSuffix(lower, ".mutingpermissionset-meta.xml"):
			p.MutingPermissionSetFiles = append(p.MutingPermissionSetFiles, path)
		case strings.HasSuffix(lower, ".permissionsetgroup"), strings.HasSuffix(lower, ".permissionsetgroup-meta.xml"):
			p.PermissionSetGroupFiles = append(p.PermissionSetGroupFiles, path)
		case strings.HasSuffix(lower, ".permissionsetassignment"), strings.HasSuffix(lower, ".permissionsetassignment-meta.xml"):
			p.PermissionAssignmentFiles = append(p.PermissionAssignmentFiles, path)
		case strings.HasSuffix(lower, ".listview-meta.xml"):
			p.ListViewFiles = append(p.ListViewFiles, path)
		case strings.HasSuffix(lower, ".layout-meta.xml"), strings.HasSuffix(lower, ".layout"):
			p.LayoutFiles = append(p.LayoutFiles, path)
		case strings.HasSuffix(lower, ".compactlayout-meta.xml"):
			p.CompactLayoutFiles = append(p.CompactLayoutFiles, path)
		case strings.HasSuffix(lower, ".tab"), strings.HasSuffix(lower, ".tab-meta.xml"):
			p.TabFiles = append(p.TabFiles, path)
		case strings.HasSuffix(lower, ".weblink"), strings.HasSuffix(lower, ".weblink-meta.xml"):
			p.WebLinkFiles = append(p.WebLinkFiles, path)
		case strings.HasSuffix(lower, ".quickaction"), strings.HasSuffix(lower, ".quickaction-meta.xml"):
			p.QuickActionFiles = append(p.QuickActionFiles, path)
		case strings.HasSuffix(lower, ".globalvalueset"), strings.HasSuffix(lower, ".globalvalueset-meta.xml"):
			p.GlobalValueSetFiles = append(p.GlobalValueSetFiles, path)
		case strings.HasSuffix(lower, ".standardvalueset"), strings.HasSuffix(lower, ".standardvalueset-meta.xml"):
			p.StandardValueSetFiles = append(p.StandardValueSetFiles, path)
		case strings.HasSuffix(lower, ".standardvaluesettranslation"), strings.HasSuffix(lower, ".standardvaluesettranslation-meta.xml"):
			p.ValueSetTranslationFiles = append(p.ValueSetTranslationFiles, path)
		case strings.HasSuffix(lower, ".flexipage"), strings.HasSuffix(lower, ".flexipage-meta.xml"):
			p.FlexiPageFiles = append(p.FlexiPageFiles, path)
		case strings.HasSuffix(lower, ".app-meta.xml"), strings.HasSuffix(lower, ".app") && strings.Contains(filepath.ToSlash(lower), "/applications/"):
			p.ApplicationFiles = append(p.ApplicationFiles, path)
		case strings.HasSuffix(lower, ".page"), strings.HasSuffix(lower, ".page-meta.xml"):
			p.VisualforcePageFiles = append(p.VisualforcePageFiles, path)
		case strings.HasSuffix(lower, ".component"):
			p.VisualforceComponentFiles = append(p.VisualforceComponentFiles, path)
		case strings.HasSuffix(lower, ".messagechannel-meta.xml"):
			p.MessageChannelFiles = append(p.MessageChannelFiles, path)
		case isAuraPath(lower) && isAuraSourceFile(lower):
			p.AuraFiles = append(p.AuraFiles, path)
		case isLWCPath(lower):
			switch {
			case strings.HasSuffix(lower, ".js"):
				p.LWCFiles = append(p.LWCFiles, path)
			case strings.HasSuffix(lower, ".html"):
				p.LWCHTMLFiles = append(p.LWCHTMLFiles, path)
			case strings.HasSuffix(lower, ".css"):
				p.LWCCSSFiles = append(p.LWCCSSFiles, path)
			case strings.HasSuffix(lower, ".js-meta.xml"):
				p.LWCMetaFiles = append(p.LWCMetaFiles, path)
			}
		}
		return nil
	})
}

// SourceNamespaceForFile returns the namespace declared by the nested project
// that owns the source file, or fallback if no nested project owns it.
func (p Project) SourceNamespaceForFile(path, fallback string) string {
	return p.SourceNamespaceResolver()(path, fallback)
}

// SourceNamespaceResolver indexes nested manifests once for a batch of files.
// Each lookup visits only ancestors of the source and may run concurrently.
func (p Project) SourceNamespaceResolver() func(path, fallback string) string {
	return p.sourceNamespaceResolver(runtime.GOOS == "windows")
}

func (p Project) sourceNamespaceResolver(foldCase bool) func(path, fallback string) string {
	return p.indexSourceNamespaces(foldCase, false)
}

func (p Project) indexSourceNamespaces(foldCase, perFileTies bool) func(path, fallback string) string {
	if len(p.SourceNamespaceRoots) == 0 {
		return func(_, fallback string) string { return fallback }
	}
	type sourceRoot struct {
		namespace string
		pathLen   int
		ties      map[string]struct{}
	}
	roots := make(map[string]sourceRoot, len(p.SourceNamespaceRoots))
	for dir, namespace := range p.SourceNamespaceRoots {
		dir = filepath.Clean(dir)
		key := namespacePathKey(dir, foldCase)
		// Preserve the longest cleaned path when Windows folds roots together.
		root := roots[key]
		switch {
		case len(dir) > root.pathLen:
			roots[key] = sourceRoot{namespace: namespace, pathLen: len(dir)}
		case perFileTies && len(dir) == root.pathLen && namespace != root.namespace:
			if root.ties == nil {
				root.ties = map[string]struct{}{root.namespace: {}}
				roots[key] = root
			}
			root.ties[namespace] = struct{}{}
		}
	}
	return func(path, fallback string) string {
		dir := filepath.Clean(path)
		best := sourceRoot{namespace: fallback}
		for {
			if root := roots[namespacePathKey(dir, foldCase)]; root.pathLen > best.pathLen {
				best = root
				// On Windows even a shallower root can have a longer spelling.
				if !foldCase {
					break
				}
			}
			parent := filepath.Dir(dir)
			if parent == dir || filepath.Base(dir) == ".." {
				break
			}
			dir = parent
		}
		// As in the original map scan, any equally long winning spelling
		// can supply the namespace. Only ambiguous per-file lookups have ties.
		if best.ties != nil {
			for namespace := range best.ties {
				return namespace
			}
		}
		return best.namespace
	}
}

func namespacePathKey(path string, foldCase bool) string {
	if foldCase {
		// Dir returns a trailing separator at a UNC share root. Rel also
		// treats the bare share name as the root of that volume.
		if volume := filepath.VolumeName(path); len(volume) > 2 && path == volume {
			path += string(filepath.Separator)
		}
		// filepath.Rel compares Windows path components with strings.EqualFold.
		path = strings.Map(func(r rune) rune {
			for next := unicode.SimpleFold(r); next > r; next = unicode.SimpleFold(r) {
				r = next
			}
			return r
		}, path)
	}
	return path
}

func appendSourceNamespace(namespaces []string, own, namespace string) []string {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" || strings.EqualFold(namespace, own) {
		return namespaces
	}
	for _, existing := range namespaces {
		if strings.EqualFold(existing, namespace) {
			return namespaces
		}
	}
	namespaces = append(namespaces, namespace)
	sort.Strings(namespaces)
	return namespaces
}

func isFeatureParameterMetadataPath(path string) bool {
	normalized := "/" + strings.ToLower(filepath.ToSlash(path)) + "/"
	if !strings.Contains(normalized, "/featureparameters/") {
		return false
	}
	name := strings.ToLower(filepath.Base(path))
	return strings.HasSuffix(name, ".featureparameterboolean-meta.xml") ||
		strings.HasSuffix(name, ".featureparameterdate-meta.xml") ||
		strings.HasSuffix(name, ".featureparameterinteger-meta.xml")
}

// IncludesSourcePath applies the directory exclusions of a source walk. Package
// roots use their loaded .forceignore rules. Extra metadata and setup roots pass nil.
func (p *Project) IncludesSourcePath(root, rel string) bool {
	dir, file := filepath.Split(rel)
	if strings.HasPrefix(file, ".") && file != ForceIgnoreFileName {
		return false
	}
	for part := range strings.SplitSeq(dir, string(filepath.Separator)) {
		if shouldSkipDir(part) {
			return false
		}
	}
	if file == ForceIgnoreFileName {
		return p != nil
	}
	if p == nil {
		return true
	}
	path := filepath.Join(root, rel)
	// In reverse path order the nearest governing directory matches first.
	for i := range p.packageIgnoreRules {
		rule := &p.packageIgnoreRules[i]
		if strings.HasPrefix(path, rule.prefix) {
			return !rule.ignored(path)
		}
	}
	return true
}

func shouldSkipDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case ".git", ".sfdx", ".sf", ".claude", "node_modules", ".idea", ".vscode", ".DS_Store", "__tests__":
		return true
	default:
		return false
	}
}

func isStaticResourceContentFile(path string) bool {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for i, part := range parts {
		if part != "staticresources" || i >= len(parts)-1 {
			continue
		}
		name := strings.ToLower(parts[len(parts)-1])
		if strings.HasSuffix(name, "-meta.xml") || strings.HasSuffix(name, ".xml") {
			return false
		}
		return true
	}
	return false
}

func isFolderItemMetadataPath(path, directory, suffix string) bool {
	path = filepath.ToSlash(path)
	return strings.Contains(path, "/"+directory+"/") && (strings.HasSuffix(path, suffix) || strings.HasSuffix(path, suffix+"-meta.xml"))
}

func isFolderMetadataPath(path string) bool {
	for _, suffix := range []string{
		".documentfolder-meta.xml",
		".emailfolder-meta.xml",
		".reportfolder-meta.xml",
		".dashboardfolder-meta.xml",
	} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	if !strings.HasSuffix(path, "-meta.xml") {
		return false
	}
	switch strings.ToLower(filepath.Base(filepath.Dir(path))) {
	case "documents", "reports", "dashboards":
		return true
	default:
		return false
	}
}

func isCustomMetadataPath(path string) bool {
	slash := filepath.ToSlash(path)
	if strings.Contains(slash, "/custommetadata/") {
		return true
	}
	const marker = "/objects/"
	for idx := strings.Index(slash, marker); idx >= 0; {
		rest := slash[idx+len(marker):]
		next := strings.IndexByte(rest, '/')
		if next > 0 && strings.HasSuffix(rest[:next], "__mdt") && strings.HasPrefix(rest[next+1:], "records/") {
			return true
		}
		nextIdx := strings.Index(rest, marker)
		if nextIdx < 0 {
			break
		}
		idx += len(marker) + nextIdx
	}
	return false
}

func isLegacyObjectPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/objects/")
}

func isAuraPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/aura/")
}

func isLWCPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/lwc/")
}

func isAuraSourceFile(path string) bool {
	for _, suffix := range []string{
		".cmp", ".cmp-meta.xml",
		".app", ".app-meta.xml",
		".evt", ".evt-meta.xml",
		".intf", ".intf-meta.xml",
		".design", ".design-meta.xml",
		".css", ".svg", ".auradoc",
	} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	base := filepath.Base(path)
	return strings.HasSuffix(base, ".js")
}

// Bounds for project.extraMetadataDirs walks. The editor extension loads the
// project on activation, so an oversized or hostile directory must fail with a
// clear diagnostic instead of scanning without limit. Symlinks are never
// followed (the walk uses Lstat semantics).
var (
	maxExtraMetadataFiles = 200000
	maxExtraMetadataDepth = 64
)

func collectBoundedExtraDir(dir string, p *Project) error {
	files := 0
	err := collectFilesWalk(dir, p, nil, func(path string, d os.DirEntry) error {
		if d.IsDir() {
			rel, relErr := filepath.Rel(dir, path)
			if relErr == nil && rel != "." && strings.Count(rel, string(filepath.Separator))+1 > maxExtraMetadataDepth {
				return fmt.Errorf("project.extraMetadataDirs: %q exceeds the maximum directory depth of %d; narrow the directory", dir, maxExtraMetadataDepth)
			}
			return nil
		}
		files++
		if files > maxExtraMetadataFiles {
			return fmt.Errorf("project.extraMetadataDirs: %q exceeds the maximum of %d files; narrow the directory", dir, maxExtraMetadataFiles)
		}
		return nil
	})
	return err
}
