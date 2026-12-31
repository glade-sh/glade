package resource

import (
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dataweave/dwgo"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

type customLabelsXML struct {
	Labels []customLabelXML `xml:"labels"`
}

type customLabelXML struct {
	FullName         string `xml:"fullName"`
	Value            string `xml:"value"`
	Language         string `xml:"language"`
	Protected        bool   `xml:"protected"`
	ShortDescription string `xml:"shortDescription"`
	Categories       string `xml:"categories"`
}

type translationsXML struct {
	CustomLabels []translatedLabelXML `xml:"customLabels"`
}

type translatedLabelXML struct {
	Name  string `xml:"name"`
	Label string `xml:"label"`
}

type standardValueSetTranslationXML struct {
	XMLName xml.Name `xml:"StandardValueSetTranslation"`
	Values  []struct {
		MasterLabel string `xml:"masterLabel"`
		Translation string `xml:"translation"`
	} `xml:"valueTranslation"`
}

type tabXML struct {
	LWCComponent  string `xml:"lwcComponent"`
	AuraComponent string `xml:"auraComponent"`
	CustomObject  bool   `xml:"customObject"`
	Page          string `xml:"page"`
	URL           string `xml:"url"`
	Description   string `xml:"description"`
	Label         string `xml:"label"`
	Motif         string `xml:"motif"`
}

type applicationXML struct {
	Label       string   `xml:"label"`
	Description string   `xml:"description"`
	Logo        string   `xml:"logo"`
	Tabs        []string `xml:"tabs"`
}

type quickActionXML struct {
	Label                 string                     `xml:"label"`
	Type                  string                     `xml:"type"`
	TargetObject          string                     `xml:"targetObject"`
	PredefinedFieldValues []quickActionFieldValueXML `xml:"predefinedFieldValues"`
}

type quickActionFieldValueXML struct {
	Field string `xml:"field"`
	Value string `xml:"value"`
}

type dataCategoryGroupXML struct {
	Label          string                       `xml:"label"`
	Description    string                       `xml:"description"`
	ObjectUsage    []dataCategoryObjectUsageXML `xml:"objectUsage"`
	DataCategories []dataCategoryXML            `xml:"dataCategory"`
}

type dataCategoryObjectUsageXML struct {
	Object string `xml:"object"`
}

type dataCategoryXML struct {
	Name       string            `xml:"name"`
	Label      string            `xml:"label"`
	Categories []dataCategoryXML `xml:"dataCategory"`
}

type fieldSetXML struct {
	FullName        string              `xml:"fullName"`
	Label           string              `xml:"label"`
	Description     string              `xml:"description"`
	DisplayedFields []fieldSetMemberXML `xml:"displayedFields"`
	AvailableFields []fieldSetMemberXML `xml:"availableFields"`
}

type objectFieldSetsXML struct {
	FieldSets []fieldSetXML `xml:"fieldSets"`
}

type fieldSetMemberXML struct {
	Field    string `xml:"field"`
	Required bool   `xml:"isRequired"`
}

type staticResourceXML struct {
	CacheControl string `xml:"cacheControl"`
	ContentType  string `xml:"contentType"`
	Description  string `xml:"description"`
}

type namedCredentialXML struct {
	FullName      string `xml:"fullName"`
	Endpoint      string `xml:"endpoint"`
	Protocol      string `xml:"protocol"`
	PrincipalType string `xml:"principalType"`
}

type remoteSiteXML struct {
	FullName    string `xml:"fullName"`
	URL         string `xml:"url"`
	Active      *bool  `xml:"isActive"`
	Description string `xml:"description"`
}

type emailTemplateXML struct {
	FullName      string `xml:"fullName"`
	Name          string `xml:"name"`
	Subject       string `xml:"subject"`
	Body          string `xml:"body"`
	HTMLValue     string `xml:"htmlValue"`
	Markup        string `xml:"markup"`
	TemplateType  string `xml:"templateType"`
	TemplateStyle string `xml:"templateStyle"`
	Encoding      string `xml:"encodingKey"`
	Description   string `xml:"description"`
	FolderName    string `xml:"folderName"`
	Active        *bool  `xml:"available"`
}

type folderXML struct {
	Name               string `xml:"name"`
	AccessType         string `xml:"accessType"`
	PublicFolderAccess string `xml:"publicFolderAccess"`
	FolderShares       []struct {
		AccessLevel  string `xml:"accessLevel"`
		SharedTo     string `xml:"sharedTo"`
		SharedToType string `xml:"sharedToType"`
	} `xml:"folderShares"`
}

type documentXML struct {
	XMLName         xml.Name `xml:"Document"`
	InternalUseOnly *bool    `xml:"internalUseOnly"`
	Name            string   `xml:"name"`
	Public          *bool    `xml:"public"`
}

type reportXML struct {
	XMLName        xml.Name            `xml:"Report"`
	Format         string              `xml:"format"`
	Name           string              `xml:"name"`
	Description    string              `xml:"description"`
	ReportType     string              `xml:"reportType"`
	Scope          string              `xml:"scope"`
	ShowDetails    string              `xml:"showDetails"`
	ShowGrandTotal string              `xml:"showGrandTotal"`
	ShowSubTotals  string              `xml:"showSubTotals"`
	TimeFrame      *reportTimeFrameXML `xml:"timeFrameFilter"`
	Columns        []reportColumnXML   `xml:"columns"`
	GroupingsDown  []reportGroupingXML `xml:"groupingsDown"`
	Other          []reportOtherXML    `xml:",any"`
}

type reportOtherXML struct{ XMLName xml.Name }
type reportTimeFrameXML struct {
	DateColumn string           `xml:"dateColumn"`
	Interval   string           `xml:"interval"`
	StartDate  *string          `xml:"startDate"`
	EndDate    *string          `xml:"endDate"`
	Other      []reportOtherXML `xml:",any"`
}
type reportColumnXML struct {
	Field string           `xml:"field"`
	Other []reportOtherXML `xml:",any"`
}
type reportGroupingXML struct {
	Field     string           `xml:"field"`
	SortOrder string           `xml:"sortOrder"`
	Other     []reportOtherXML `xml:",any"`
}

type dashboardXML struct {
	XMLName xml.Name `xml:"Dashboard"`
	Title   string   `xml:"title"`
	Type    string   `xml:"dashboardType"`
}

type visualforcePageXML struct {
	APIVersion                string `xml:"apiVersion"`
	AvailableInTouch          *bool  `xml:"availableInTouch"`
	ConfirmationTokenRequired *bool  `xml:"confirmationTokenRequired"`
	Description               string `xml:"description"`
	Label                     string `xml:"label"`
}

func LoadProject(p project.Project) (storage.MetadataRegistry, error) {
	return loadProject(p, p.ReadFile)
}

func loadProject(p project.Project, readMetadata func(string) ([]byte, error)) (storage.MetadataRegistry, error) {
	if readMetadata == nil {
		readMetadata = p.ReadFile
	}
	var registry storage.MetadataRegistry
	scripts, err := loadDataWeaveResources(p)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	registry.DataWeaveResources = scripts
	resolveNamespace := p.SourceNamespaceResolver()
	for _, path := range p.LabelFiles {
		labels, err := loadLabels(readMetadata, path, resolveNamespace(path, p.Namespace))
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Labels = append(registry.Labels, labels...)
	}
	for _, path := range p.TranslationFiles {
		labels, err := loadTranslations(readMetadata, path, resolveNamespace(path, p.Namespace))
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Labels = append(registry.Labels, labels...)
	}
	for _, path := range p.ValueSetTranslationFiles {
		data, err := readMetadata(path)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		name := filepath.Base(path)
		lower := strings.ToLower(name)
		for _, suffix := range []string{".standardvaluesettranslation-meta.xml", ".standardvaluesettranslation"} {
			if strings.HasSuffix(lower, suffix) {
				name = name[:len(name)-len(suffix)]
				break
			}
		}
		separator := strings.LastIndexByte(name, '-')
		if separator <= 0 || separator == len(name)-1 {
			continue
		}
		var raw standardValueSetTranslationXML
		if err := xml.Unmarshal(data, &raw); err != nil {
			return storage.MetadataRegistry{}, err
		}
		for _, entry := range raw.Values {
			if entry.MasterLabel == "" || entry.Translation == "" {
				continue
			}
			registry.ValueSetTranslations = append(registry.ValueSetTranslations, storage.StandardValueSetTranslation{
				ValueSet: name[:separator], Language: name[separator+1:], MasterLabel: entry.MasterLabel, Translation: entry.Translation,
			})
		}
	}
	closed, err := loadCaseClosedStatuses(p.StandardValueSetFiles, readMetadata)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	registry.CaseClosedStatuses = closed
	if registry.StatusValues, err = loadStatusValues(p.StandardValueSetFiles, readMetadata); err != nil {
		return storage.MetadataRegistry{}, err
	}
	resources, err := loadStaticResources(p, p.StaticResourceFiles, p.StaticResourceMetas, p.Namespace)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	registry.StaticResources = resources
	assets, err := loadContentAssets(p, p.ContentAssetFiles, p.ContentAssetMetas)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	registry.ContentAssets = assets
	templates, err := loadEmailTemplates(p, p.EmailTemplateFiles, p.Namespace)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	registry.EmailTemplates = templates
	for _, path := range p.MessageChannelFiles {
		channel, err := loadMessageChannel(p, path, p.Namespace)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.MessageChannels = append(registry.MessageChannels, channel)
	}
	registry.ManagedLabelNamespaces = p.ManagedLabelNamespaces()
	binding := p.PackageNamespaceBinding()
	registry.PackageFieldsNarrow = binding.Narrow
	registry.SourcelessPackageNamespaces = binding.Sourceless
	registry.DeclaredPackages = p.DeclaredPackageNamespaces()
	for _, path := range p.TabFiles {
		tab, err := loadTab(p, path, p.Namespace)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Tabs = append(registry.Tabs, tab)
	}
	for _, path := range p.ApplicationFiles {
		app, err := loadApplication(p, path, p.Namespace)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Applications = append(registry.Applications, app)
	}
	for _, path := range p.QuickActionFiles {
		action, err := loadQuickAction(p, path)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.QuickActions = append(registry.QuickActions, action)
	}
	for _, path := range p.DataCategoryGroupFiles {
		groups, err := loadDataCategoryGroup(p, path)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.DataCategoryGroups = append(registry.DataCategoryGroups, groups...)
	}
	for _, path := range p.FieldSetFiles {
		fieldSet, err := loadFieldSet(p, path, p.Namespace)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.FieldSets = append(registry.FieldSets, fieldSet)
	}
	for _, path := range p.ObjectFiles {
		fieldSets, err := loadObjectFieldSets(p, path, p.Namespace)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.FieldSets = append(registry.FieldSets, fieldSets...)
	}
	for _, path := range p.NamedCredentialFiles {
		endpoint, err := loadNamedCredential(path, readMetadata)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Endpoints = append(registry.Endpoints, endpoint)
	}
	for _, path := range p.RemoteSiteFiles {
		endpoint, err := loadRemoteSite(p, path)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		registry.Endpoints = append(registry.Endpoints, endpoint)
	}
	featureParameters, diagnostics := loadFeatureParameterMetadata(p.FeatureParameterFiles, readMetadata)
	registry.FeatureParameters = featureParameters
	logFeatureParameterDiagnostics(diagnostics)
	remapProjectRegistry(&registry, p)
	sortRegistry(&registry)
	return registry, nil
}

func ApplyProject(org *storage.OrgState, p project.Project, metadataReaders ...func(string) ([]byte, error)) error {
	_, err := applyProject(org, p, false, metadataReaders)
	return err
}

// ApplyProjectTolerant applies project metadata like ApplyProject, but skips an
// invalid email-service file instead of failing. A metadata deploy rejects such
// a file; a local run must keep every unrelated test runnable. Each skipped
// file is returned with the native rejection text.
func ApplyProjectTolerant(org *storage.OrgState, p project.Project, metadataReaders ...func(string) ([]byte, error)) ([]project.EmailServiceRejection, error) {
	return applyProject(org, p, true, metadataReaders)
}

func applyProject(org *storage.OrgState, p project.Project, tolerant bool, metadataReaders []func(string) ([]byte, error)) ([]project.EmailServiceRejection, error) {
	readMetadata := p.ReadFile
	if len(metadataReaders) > 0 && metadataReaders[0] != nil {
		readMetadata = metadataReaders[0]
	}
	registry, err := loadProjectWithDependencies(p, readMetadata)
	if err != nil {
		return nil, err
	}
	if !tolerant {
		var resources dwgo.ResourceSet
		for _, script := range registry.DataWeaveResources {
			if script.ContentPath != "" {
				resources.Add(script.Namespace, script.Name, script.Content, script.APIVersion)
			}
		}
		for _, script := range registry.DataWeaveResources {
			if err := resources.Check(script.Namespace, script.Name); err != nil {
				return nil, fmt.Errorf("deploy DataWeave resource %s: %w", script.Name, err)
			}
		}
	}
	registry.ToolingRecords = org.Metadata.ToolingRecords
	org.Metadata = registry
	ApplyHierarchyAccessObjects(org, p.HierarchyAccessObjects)
	ensureMetadataObjects(org, p, readMetadata)
	if err := applyPaymentGatewayProviders(org, p, readMetadata); err != nil {
		return nil, err
	}
	if err := applyPlatformCachePartitions(org, p); err != nil {
		return nil, err
	}
	if err := ensureFolderObject(p, org, projectFolderFilesWithDependencies(p), p.Namespace, readMetadata); err != nil {
		return nil, err
	}
	// Email template FolderId must reference the loaded folder record so
	// Folder.DeveloperName predicates work.
	if len(org.Metadata.EmailTemplates) > 0 {
		ensureEmailTemplateObject(org)
	}
	if err := ensureDocumentAndReportObjects(p, org, projectFolderFilesWithDependencies(p), p.Namespace, len(metadataReaders) == 0 && len(p.ReportFiles) == 0 && len(p.DashboardFiles) == 0); err != nil {
		return nil, err
	}
	if err := applyProjectFolderItems(org, p, readMetadata); err != nil {
		return nil, err
	}
	if err := ensureApexPageObject(p, org, p.VisualforcePageFiles, p.Namespace, p.RequestedSourceVersion()); err != nil {
		return nil, err
	}
	if err := LoadLayoutMetadata(org, LayoutMetadataFiles(p), readMetadata); err != nil {
		return nil, err
	}
	if err := applySetupRecordMetadata(org, p, readMetadata); err != nil {
		return nil, err
	}
	var rejections []project.EmailServiceRejection
	var services []project.EmailService
	if tolerant {
		services, rejections = project.LoadEmailServicesTolerant(p, readMetadata)
	} else if services, err = project.LoadEmailServices(p, readMetadata); err != nil {
		return nil, err
	}
	if len(services) > 0 {
		ensureEmailServiceRunAsUser(org)
	}
	if !tolerant {
		return nil, storage.ApplyEmailServices(org, services)
	}
	// ApplyEmailServices is atomic per call, so a rejected service leaves no
	// rows and the valid ones still seed.
	for _, service := range services {
		if err := storage.ApplyEmailServices(org, []project.EmailService{service}); err != nil {
			rejections = append(rejections, project.EmailServiceRejection{File: service.SourceFile, Message: err.Error()})
		}
	}
	return rejections, nil
}

func ensureEmailServiceRunAsUser(org *storage.OrgState) {
	// Sites can seed a guest before the users needed by email service metadata.
	for _, user := range org.Objects["User"].Records {
		if user.Fields["UserType"].String != "Guest" {
			return
		}
	}
	storage.EnsureDeterministicPlatformData(org)
}

// RefreshProjectPackages gives a retained org the packages that its reloaded
// project declares, so that a prefix means the same as after a fresh start.
func RefreshProjectPackages(org *storage.OrgState, p project.Project) {
	if org == nil || p.Root == "" {
		return
	}
	binding := p.PackageNamespaceBinding()
	org.Metadata.PackageFieldsNarrow = binding.Narrow
	if !slices.Equal(org.Metadata.SourcelessPackageNamespaces, binding.Sourceless) {
		org.Metadata.SourcelessPackageNamespaces = binding.Sourceless
	}
	var next storage.OrgState
	next.SetSourceNamespaces(p.SourceNamespaces)
	next.Metadata.DeclaredPackages = p.DeclaredPackageNamespaces()
	if !org.SameSourceNamespaces(next) {
		org.CopySourceNamespaces(next)
	}
}

// ApplyHierarchyAccessObjects applies the explicit org-level hierarchy setting.
// Hierarchy access is an org setting, not a CustomObject metadata field. Only
// explicitly configured custom objects receive this grant; an absent setting
// preserves the existing fail-closed behavior.
func ApplyHierarchyAccessObjects(org *storage.OrgState, names []string) {
	if org == nil {
		return
	}
	for name, state := range org.Objects {
		if !strings.HasSuffix(strings.ToLower(name), "__c") {
			continue
		}
		enabled := false
		for _, configured := range names {
			if strings.EqualFold(name, configured) {
				enabled = true
				break
			}
		}
		if !enabled && state.Definition.Metadata["gladeHierarchyAccess"] == "" {
			continue
		}
		metadata := make(map[string]string, len(state.Definition.Metadata)+1)
		for key, value := range state.Definition.Metadata {
			if key != "gladeHierarchyAccess" {
				metadata[key] = value
			}
		}
		if enabled {
			metadata["gladeHierarchyAccess"] = "true"
		}
		state.Definition.Metadata = metadata
		org.Objects[name] = state
	}
}

// LayoutMetadataFiles includes declarations from loaded project dependencies.
func LayoutMetadataFiles(p project.Project) []string {
	files := append([]string(nil), p.LayoutFiles...)
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		files = append(files, LayoutMetadataFiles(*dep.Project)...)
	}
	return files
}

// LabelMetadataFiles lists the inputs read for local and dependency labels.
func LabelMetadataFiles(p project.Project) []string {
	files := append([]string(nil), p.LabelFiles...)
	files = append(files, p.TranslationFiles...)
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" {
			continue
		}
		if dep.ArtifactPath != "" {
			files = append(files, dep.ArtifactPath)
		} else if dep.Project != nil {
			files = append(files, LabelMetadataFiles(*dep.Project)...)
		}
	}
	return files
}

// StandardValueSetTranslationMetadataFiles includes loaded dependencies so
// runtime metadata snapshots capture every value used by the resolver.
func StandardValueSetTranslationMetadataFiles(p project.Project) []string {
	files := append([]string(nil), p.ValueSetTranslationFiles...)
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status == "loaded" && dep.Project != nil {
			files = append(files, StandardValueSetTranslationMetadataFiles(*dep.Project)...)
		}
	}
	return files
}

// StandardValueSetMetadataFiles includes loaded dependencies so runtime metadata
// snapshots capture every standard value set, not only those read today.
func StandardValueSetMetadataFiles(p project.Project) []string {
	files := append([]string(nil), p.StandardValueSetFiles...)
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status == "loaded" && dep.Project != nil {
			files = append(files, StandardValueSetMetadataFiles(*dep.Project)...)
		}
	}
	return files
}

func isCaseStatusValueSet(path string) bool {
	name, _, _ := strings.Cut(filepath.Base(path), ".")
	return strings.EqualFold(name, "CaseStatus")
}

func projectFolderFilesWithDependencies(p project.Project) []string {
	files := append([]string(nil), p.FolderFiles...)
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		files = append(files, projectFolderFilesWithDependencies(*dep.Project)...)
	}
	return files
}

func LoadProjectWithDependencies(p project.Project) (storage.MetadataRegistry, error) {
	return loadProjectWithDependencies(p, p.ReadFile)
}

func loadProjectWithDependencies(p project.Project, readMetadata func(string) ([]byte, error)) (storage.MetadataRegistry, error) {
	registry, err := loadProject(p, readMetadata)
	if err != nil {
		return storage.MetadataRegistry{}, err
	}
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status == "loaded" && dep.ArtifactPath != "" {
			artifact, err := packageartifact.ReadJSONWith(readMetadata, dep.ArtifactPath)
			if err != nil {
				return storage.MetadataRegistry{}, err
			}
			origin := artifactLabelOrigin + dep.ArtifactPath
			for _, name := range artifact.LabelNames {
				label, ok := artifact.LabelValues[name]
				if !ok {
					continue
				}
				local := storage.StripNamespaceToken(dep.Namespace, name)
				registry.Labels = append(registry.Labels, storage.LabelMetadata{
					Name: local, Namespace: dep.Namespace, Language: label.Language,
					Value: strings.TrimFunc(label.Value, isCustomLabelValueSpace),
					File:  origin,
				})
			}
			continue
		}
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		depRegistry, err := loadProjectWithDependencies(*dep.Project, readMetadata)
		if err != nil {
			return storage.MetadataRegistry{}, err
		}
		mergeRegistry(&registry, depRegistry)
	}
	sortRegistry(&registry)
	return registry, nil
}

// loadCaseClosedStatuses reads the values marked closed in the standard value set
// CaseStatus. A file that is not valid XML marks none: the schema loader accepts
// such a file for its values, so it must not fail the load here.
func loadCaseClosedStatuses(paths []string, readMetadata func(string) ([]byte, error)) ([]string, error) {
	var closed []string
	for _, path := range paths {
		if !isCaseStatusValueSet(path) {
			continue
		}
		values, err := readStatusValues(path, "CaseStatus", readMetadata)
		if err != nil {
			return nil, err
		}
		for _, value := range values {
			if value.Closed {
				closed = append(closed, value.Value)
			}
		}
	}
	return closed, nil
}

// loadStatusValues reads the standard value sets TaskStatus and OpportunityStage.
func loadStatusValues(paths []string, readMetadata func(string) ([]byte, error)) ([]storage.StatusValue, error) {
	var out []storage.StatusValue
	for _, path := range paths {
		name, _, _ := strings.Cut(filepath.Base(path), ".")
		for _, set := range []string{"TaskStatus", "OpportunityStage"} {
			if !strings.EqualFold(name, set) {
				continue
			}
			values, err := readStatusValues(path, set, readMetadata)
			if err != nil {
				return nil, err
			}
			out = append(out, values...)
		}
	}
	return out, nil
}

func readStatusValues(path, set string, readMetadata func(string) ([]byte, error)) ([]storage.StatusValue, error) {
	data, err := readMetadata(path)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Values []struct {
			FullName string `xml:"fullName"`
			Closed   bool   `xml:"closed"`
			Won      bool   `xml:"won"`
		} `xml:"standardValue"`
	}
	if xml.Unmarshal(data, &raw) != nil {
		return nil, nil
	}
	out := make([]storage.StatusValue, 0, len(raw.Values))
	for _, value := range raw.Values {
		name, err := url.PathUnescape(value.FullName)
		if err != nil {
			name = value.FullName
		}
		out = append(out, storage.StatusValue{Set: set, Value: name, Closed: value.Closed, Won: value.Won})
	}
	return out, nil
}

func mergeRegistry(dst *storage.MetadataRegistry, src storage.MetadataRegistry) {
	if dst == nil {
		return
	}
	dst.Labels = append(dst.Labels, src.Labels...)
	dst.ValueSetTranslations = append(dst.ValueSetTranslations, src.ValueSetTranslations...)
	dst.CaseClosedStatuses = append(dst.CaseClosedStatuses, src.CaseClosedStatuses...)
	dst.StatusValues = append(dst.StatusValues, src.StatusValues...)
	dst.ManagedLabelNamespaces = append(dst.ManagedLabelNamespaces, src.ManagedLabelNamespaces...)
	dst.DataCategoryGroups = append(dst.DataCategoryGroups, src.DataCategoryGroups...)
	dst.StaticResources = append(dst.StaticResources, src.StaticResources...)
	dst.DataWeaveResources = append(dst.DataWeaveResources, src.DataWeaveResources...)
	dst.ContentAssets = append(dst.ContentAssets, src.ContentAssets...)
	dst.EmailTemplates = append(dst.EmailTemplates, src.EmailTemplates...)
	dst.MessageChannels = append(dst.MessageChannels, src.MessageChannels...)
	dst.Tabs = append(dst.Tabs, src.Tabs...)
	dst.Applications = append(dst.Applications, src.Applications...)
	dst.QuickActions = append(dst.QuickActions, src.QuickActions...)
	dst.FieldSets = append(dst.FieldSets, src.FieldSets...)
	dst.Endpoints = append(dst.Endpoints, src.Endpoints...)
	dst.FeatureParameters = append(dst.FeatureParameters, src.FeatureParameters...)
}

func remapProjectRegistry(registry *storage.MetadataRegistry, p project.Project) {
	if registry == nil {
		return
	}
	for i := range registry.Labels {
		registry.Labels[i].Name = remapProjectMetadataName(p, registry.Labels[i].Name)
		registry.Labels[i].Namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.Labels[i].Namespace)
	}
	for i := range registry.ManagedLabelNamespaces {
		registry.ManagedLabelNamespaces[i] = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.ManagedLabelNamespaces[i])
	}
	registry.ManagedLabelNamespaces = uniqueNonProjectNamespaces(registry.ManagedLabelNamespaces, p.Namespace)
	for i := range registry.DataCategoryGroups {
		registry.DataCategoryGroups[i].SObjectName = remapProjectMetadataName(p, registry.DataCategoryGroups[i].SObjectName)
	}
	for i := range registry.StaticResources {
		registry.StaticResources[i].Name = remapProjectMetadataName(p, registry.StaticResources[i].Name)
		registry.StaticResources[i].NamespacePrefix = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.StaticResources[i].NamespacePrefix)
		registry.StaticResources[i].URL = StaticResourceURL(registry.StaticResources[i].Name)
	}
	for i := range registry.ContentAssets {
		registry.ContentAssets[i].Name = remapProjectMetadataName(p, registry.ContentAssets[i].Name)
		registry.ContentAssets[i].URL = ContentAssetURL(registry.ContentAssets[i].Name)
	}
	for i := range registry.Tabs {
		registry.Tabs[i].Name = remapProjectMetadataName(p, registry.Tabs[i].Name)
		registry.Tabs[i].SObjectName = remapProjectMetadataName(p, registry.Tabs[i].SObjectName)
	}
	for i := range registry.Applications {
		app := &registry.Applications[i]
		app.Name = remapProjectMetadataName(p, app.Name)
		app.Namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, app.Namespace)
		for j, tab := range app.Tabs {
			if !strings.HasPrefix(tab, "standard-") {
				app.Tabs[j] = remapProjectMetadataName(p, tab)
			}
		}
	}
	for i := range registry.QuickActions {
		registry.QuickActions[i].Name = remapProjectMetadataName(p, registry.QuickActions[i].Name)
		registry.QuickActions[i].TargetObject = remapProjectMetadataName(p, registry.QuickActions[i].TargetObject)
		for j := range registry.QuickActions[i].PredefinedFieldValues {
			registry.QuickActions[i].PredefinedFieldValues[j].Field = remapProjectMetadataName(p, registry.QuickActions[i].PredefinedFieldValues[j].Field)
		}
	}
	for i := range registry.FieldSets {
		registry.FieldSets[i].ObjectName = remapProjectMetadataName(p, registry.FieldSets[i].ObjectName)
		registry.FieldSets[i].Name = remapProjectMetadataName(p, registry.FieldSets[i].Name)
		registry.FieldSets[i].Namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.FieldSets[i].Namespace)
		for j := range registry.FieldSets[i].Fields {
			registry.FieldSets[i].Fields[j].Field = remapProjectMetadataName(p, registry.FieldSets[i].Fields[j].Field)
		}
	}
	for i := range registry.EmailTemplates {
		registry.EmailTemplates[i].Name = remapProjectMetadataName(p, registry.EmailTemplates[i].Name)
		registry.EmailTemplates[i].DeveloperName = remapProjectMetadataName(p, registry.EmailTemplates[i].DeveloperName)
		registry.EmailTemplates[i].Namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.EmailTemplates[i].Namespace)
	}
	for i := range registry.MessageChannels {
		registry.MessageChannels[i].Name = remapProjectMetadataName(p, registry.MessageChannels[i].Name)
		registry.MessageChannels[i].Namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, registry.MessageChannels[i].Namespace)
	}
	for i := range registry.Endpoints {
		registry.Endpoints[i].Name = remapProjectMetadataName(p, registry.Endpoints[i].Name)
	}
}

func remapProjectMetadataName(p project.Project, name string) string {
	return namespaceremap.ApplyMetadataName(p.NamespaceRemaps, name)
}

func uniqueNonProjectNamespaces(values []string, projectNamespace string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || (projectNamespace != "" && strings.EqualFold(value, projectNamespace)) {
			continue
		}
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func StaticResourceURL(name string) string {
	return "/resource/" + strings.Trim(strings.TrimSpace(name), "/")
}

func ContentAssetURL(name string) string {
	return "/sfc/servlet.shepherd/version/download/" + strings.Trim(strings.TrimSpace(name), "/")
}

func URLForStaticResource(registry storage.MetadataRegistry, name, path string) (string, bool) {
	name = strings.TrimSpace(name)
	for _, resource := range registry.StaticResources {
		if metadataNameMatches(resource.Name, name) {
			return joinURLPath(resourceURL(resource), path), true
		}
	}
	for _, asset := range registry.ContentAssets {
		if metadataNameMatches(asset.Name, name) {
			return joinURLPath(assetURL(asset), path), true
		}
	}
	return "", false
}

func loadTab(in inputs, path string, namespace ...string) (storage.TabMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return storage.TabMetadata{}, err
	}
	var raw tabXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return storage.TabMetadata{}, err
		}
	}
	name := metadataNameFromPath(path, ".tab-meta.xml", ".tab")
	label := strings.TrimSpace(raw.Label)
	if label == "" {
		label = name
	}
	tab := storage.TabMetadata{
		Name:  name,
		Label: label,
		Page:  strings.TrimSpace(raw.Page),
		URL:   strings.TrimSpace(raw.URL),
		// Every CustomTab component is custom; customObject identifies its backing object.
		Custom:      true,
		Motif:       strings.TrimSpace(raw.Motif),
		Description: strings.TrimSpace(raw.Description),
		File:        path,
	}
	componentNamespace := ""
	if len(namespace) > 0 {
		componentNamespace = namespace[0]
	}
	if target := strings.TrimSpace(raw.LWCComponent); target != "" {
		tab.ComponentBundleID = localComponentBundleID("0Rb", componentNamespace, target)
	} else if target := strings.TrimSpace(raw.AuraComponent); target != "" {
		tab.ComponentBundleID = localComponentBundleID("0Ab", componentNamespace, target)
	}
	if raw.CustomObject || hasSuffixFold(name, "__c") {
		tab.SObjectName = name
	}
	return tab, nil
}

// Local IDs preserve the captured bundle prefix and identity relationships;
// their org-specific Salesforce suffix is unavailable in an offline project.
func localComponentBundleID(prefix, namespace, target string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(namespace) + "\x00" + strings.ToLower(target)))
	return fmt.Sprintf("%s%x", prefix, sum[:6])
}

func loadApplication(in inputs, path, namespace string) (storage.ApplicationMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return storage.ApplicationMetadata{}, err
	}
	var raw applicationXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return storage.ApplicationMetadata{}, err
		}
	}
	name := metadataNameFromPath(path, ".app-meta.xml", ".app")
	return storage.ApplicationMetadata{
		Name: name, Label: strings.TrimSpace(raw.Label),
		Description: strings.TrimSpace(raw.Description), Namespace: namespace,
		Logo: strings.TrimSpace(raw.Logo), Tabs: raw.Tabs, File: path,
	}, nil
}

func loadQuickAction(in inputs, path string) (storage.QuickActionMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return storage.QuickActionMetadata{}, err
	}
	var raw quickActionXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return storage.QuickActionMetadata{}, err
		}
	}
	name := metadataNameFromPath(path, ".quickAction-meta.xml", ".quickaction-meta.xml", ".quickAction", ".quickaction")
	targetObject := strings.TrimSpace(raw.TargetObject)
	if targetObject == "" {
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			targetObject = name[:dot]
		}
	}
	label := strings.TrimSpace(raw.Label)
	if label == "" {
		label = name
	}
	defaults := make([]storage.QuickActionFieldValue, 0, len(raw.PredefinedFieldValues))
	for _, fieldValue := range raw.PredefinedFieldValues {
		field := strings.TrimSpace(fieldValue.Field)
		if field == "" {
			continue
		}
		defaults = append(defaults, storage.QuickActionFieldValue{
			Field: field,
			Value: strings.TrimSpace(fieldValue.Value),
		})
	}
	return storage.QuickActionMetadata{
		Name:                  name,
		Label:                 label,
		Type:                  strings.TrimSpace(raw.Type),
		TargetObject:          targetObject,
		PredefinedFieldValues: defaults,
		File:                  path,
	}, nil
}

func loadDataCategoryGroup(in inputs, path string) ([]storage.DataCategoryGroup, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw dataCategoryGroupXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
	}
	name := metadataNameFromPath(path, ".dataCategoryGroup-meta.xml")
	group := storage.DataCategoryGroup{
		Name:        name,
		Label:       strings.TrimSpace(raw.Label),
		Description: strings.TrimSpace(raw.Description),
		Categories:  dataCategoriesFromXML(raw.DataCategories),
	}
	objects := make([]string, 0, len(raw.ObjectUsage))
	for _, usage := range raw.ObjectUsage {
		objectName := strings.TrimSpace(usage.Object)
		if objectName != "" {
			objects = append(objects, objectName)
		}
	}
	if len(objects) == 0 {
		return []storage.DataCategoryGroup{group}, nil
	}
	out := make([]storage.DataCategoryGroup, 0, len(objects))
	for _, objectName := range objects {
		copy := group
		copy.SObjectName = objectName
		out = append(out, copy)
	}
	return out, nil
}

func dataCategoriesFromXML(raw []dataCategoryXML) []storage.DataCategory {
	out := make([]storage.DataCategory, 0, len(raw))
	for _, category := range raw {
		name := strings.TrimSpace(category.Name)
		if name == "" {
			continue
		}
		out = append(out, storage.DataCategory{
			Name:     name,
			Label:    strings.TrimSpace(category.Label),
			Children: dataCategoriesFromXML(category.Categories),
		})
	}
	return out
}

func loadFieldSet(in inputs, path, namespace string) (storage.FieldSetMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return storage.FieldSetMetadata{}, err
	}
	var raw fieldSetXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return storage.FieldSetMetadata{}, err
		}
	}
	return fieldSetFromXML(raw, objectNameFromFieldSetPath(path), metadataNameFromPath(path, ".fieldSet-meta.xml", ".fieldSet"), namespace, path), nil
}

func loadObjectFieldSets(in inputs, path, namespace string) ([]storage.FieldSetMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw objectFieldSetsXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
	}
	out := make([]storage.FieldSetMetadata, 0, len(raw.FieldSets))
	objectName := objectNameFromObjectPath(path)
	for _, rawFieldSet := range raw.FieldSets {
		fieldSet := fieldSetFromXML(rawFieldSet, objectName, "", namespace, path)
		if fieldSet.Name == "" {
			continue
		}
		out = append(out, fieldSet)
	}
	return out, nil
}

func fieldSetFromXML(raw fieldSetXML, objectName, fallbackName, namespace, path string) storage.FieldSetMetadata {
	name := strings.TrimSpace(raw.FullName)
	if name == "" {
		name = fallbackName
	}
	members := make([]storage.FieldSetMemberMetadata, 0, len(raw.DisplayedFields))
	for _, member := range raw.DisplayedFields {
		field := strings.TrimSpace(member.Field)
		if field == "" {
			continue
		}
		members = append(members, storage.FieldSetMemberMetadata{Field: field, Required: member.Required})
	}
	return storage.FieldSetMetadata{
		ObjectName:  objectName,
		Namespace:   strings.TrimSpace(namespace),
		Name:        name,
		Label:       strings.TrimSpace(raw.Label),
		Description: strings.TrimSpace(raw.Description),
		Fields:      members,
		File:        path,
	}
}

func objectNameFromFieldSetPath(path string) string {
	dir := filepath.Dir(path)
	if filepath.Base(dir) != "fieldSets" {
		return ""
	}
	objectDir := filepath.Dir(dir)
	if filepath.Base(filepath.Dir(objectDir)) != "objects" {
		return ""
	}
	return filepath.Base(objectDir)
}

func objectNameFromObjectPath(path string) string {
	base := filepath.Base(path)
	for _, suffix := range []string{".object-meta.xml", ".object"} {
		if strings.HasSuffix(base, suffix) {
			return strings.TrimSuffix(base, suffix)
		}
	}
	return ""
}

func metadataNameFromPath(path string, suffixes ...string) string {
	base := filepath.Base(path)
	lower := strings.ToLower(base)
	for _, suffix := range suffixes {
		if strings.HasSuffix(lower, strings.ToLower(suffix)) {
			return base[:len(base)-len(suffix)]
		}
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// LabelMatches accepts both a separate owner and a qualified source name.
func LabelMatches(label storage.LabelMetadata, owner, name string) bool {
	if strings.EqualFold(label.Namespace, owner) && strings.EqualFold(label.Name, name) {
		return true
	}
	return owner != "" && (label.Namespace == "" || strings.EqualFold(label.Namespace, owner)) &&
		strings.EqualFold(label.Name, owner+"__"+name)
}

func LookupLabel(registry storage.MetadataRegistry, namespace, name string) (string, bool) {
	return lookupLabel(registry, "", strings.TrimSpace(namespace), strings.TrimSpace(name))
}

func lookupLabel(registry storage.MetadataRegistry, orgNamespace, namespace, name string) (string, bool) {
	owner := namespace
	unqualified := namespace == "" || strings.EqualFold(namespace, "c")
	if unqualified {
		owner = orgNamespace
	}
	labels := LabelsForOwner(registry.Labels, owner, name, true)
	if namespace == "" && len(labels) != 0 {
		return labels[0].Value, true
	}
	// Qualified lookups prefer the last localization.
	for i := len(labels) - 1; i >= 0; i-- {
		label := labels[i]
		if label.Namespace == "" || strings.EqualFold(label.Namespace, owner) || strings.EqualFold(label.Namespace, namespace) {
			return label.Value, true
		}
	}
	return "", false
}

type LabelLookupStatus string

const (
	LabelLookupMissing                  LabelLookupStatus = "missing"
	LabelLookupPlatformFallback         LabelLookupStatus = "platform-label-fallback"
	LabelLookupManagedNamespaceFallback LabelLookupStatus = "managed-namespace-fallback"
	LabelLookupResolved                 LabelLookupStatus = "resolved"
)

func ResolveLabel(registry storage.MetadataRegistry, orgNamespace, namespace, name string) (string, LabelLookupStatus) {
	namespace = strings.TrimSpace(namespace)
	name = strings.TrimSpace(name)
	if value, ok := lookupLabel(registry, orgNamespace, namespace, name); ok {
		return value, LabelLookupResolved
	}
	if namespace == "" || name == "" {
		return "", LabelLookupMissing
	}
	if isPlatformLabelNamespace(namespace) {
		return name, LabelLookupPlatformFallback
	}
	if orgNamespace != "" && strings.EqualFold(namespace, orgNamespace) {
		return "", LabelLookupMissing
	}
	for _, managed := range registry.ManagedLabelNamespaces {
		if strings.EqualFold(strings.TrimSpace(managed), namespace) {
			return name, LabelLookupManagedNamespaceFallback
		}
	}
	return "", LabelLookupMissing
}

func isPlatformLabelNamespace(namespace string) bool {
	switch strings.ToLower(strings.TrimSpace(namespace)) {
	case "site":
		return true
	default:
		return false
	}
}

func labelNameMatches(candidate, requested string) bool {
	candidate = strings.TrimSpace(candidate)
	requested = strings.TrimSpace(requested)
	if strings.EqualFold(candidate, requested) {
		return true
	}
	strippedCandidate := stripAnyNamespaceToken(candidate)
	if strippedCandidate != candidate && strings.EqualFold(strippedCandidate, requested) {
		return true
	}
	strippedRequested := stripAnyNamespaceToken(requested)
	return strippedRequested != requested && strings.EqualFold(candidate, strippedRequested)
}

func ResolveEndpoint(registry storage.MetadataRegistry, endpoint string) (string, bool) {
	if !hasPrefixFold(endpoint, "callout:") {
		return endpoint, true
	}
	rest := endpoint[len("callout:"):]
	name, suffix, _ := strings.Cut(rest, "/")
	for _, candidate := range registry.Endpoints {
		if !strings.EqualFold(strings.TrimSpace(candidate.Kind), "NamedCredential") || !candidate.Active {
			continue
		}
		if !metadataNameMatches(candidate.Name, name) {
			continue
		}
		base := strings.TrimRight(candidate.URL, "/")
		if suffix == "" {
			return base, true
		}
		return base + "/" + strings.TrimLeft(suffix, "/"), true
	}
	return endpoint, false
}

func metadataNameMatches(candidate, requested string) bool {
	candidate = strings.TrimSpace(candidate)
	requested = strings.TrimSpace(requested)
	if strings.EqualFold(candidate, requested) {
		return true
	}
	strippedRequested := stripAnyNamespaceToken(requested)
	if strippedRequested != requested && strings.EqualFold(candidate, strippedRequested) {
		return true
	}
	strippedCandidate := stripAnyNamespaceToken(candidate)
	return strippedCandidate != candidate && strings.EqualFold(strippedCandidate, requested)
}

func loadLabels(read func(string) ([]byte, error), path, namespace string) ([]storage.LabelMetadata, error) {
	data, err := read(path)
	if err != nil {
		return nil, err
	}
	var raw customLabelsXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	labels := make([]storage.LabelMetadata, 0, len(raw.Labels))
	for _, label := range raw.Labels {
		name := strings.TrimSpace(label.FullName)
		if name == "" {
			continue
		}
		labels = append(labels, storage.LabelMetadata{
			Name:             name,
			Namespace:        namespace,
			Language:         strings.TrimSpace(label.Language),
			Value:            strings.TrimFunc(label.Value, isCustomLabelValueSpace),
			Protected:        label.Protected,
			ShortDescription: strings.TrimSpace(label.ShortDescription),
			Categories:       strings.TrimSpace(label.Categories),
			File:             path,
		})
	}
	return labels, nil
}

// Custom label values retain next-line and nonbreaking spaces at their edges.
func isCustomLabelValueSpace(r rune) bool {
	switch r {
	case '\u0085', '\u00a0', '\u2007', '\u202f':
		return false
	default:
		return unicode.IsSpace(r)
	}
}

func loadTranslations(read func(string) ([]byte, error), path, namespace string) ([]storage.LabelMetadata, error) {
	data, err := read(path)
	if err != nil {
		return nil, err
	}
	var raw translationsXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	language := strings.TrimSuffix(filepath.Base(path), ".translation-meta.xml")
	language = strings.TrimSuffix(language, ".translation")
	labels := make([]storage.LabelMetadata, 0, len(raw.CustomLabels))
	for _, label := range raw.CustomLabels {
		name := strings.TrimSpace(label.Name)
		if name == "" {
			continue
		}
		entry := storage.LabelMetadata{Name: name, Namespace: namespace, Language: language, Value: strings.TrimSpace(label.Label), File: path}
		raw := label.Label
		entry.TranslationSourceRaw = &raw
		labels = append(labels, entry)
	}
	return labels, nil
}

func loadStaticResources(in inputs, contentFiles, metaFiles []string, namespace string) ([]storage.StaticResourceMetadata, error) {
	byName := make(map[string]*storage.StaticResourceMetadata)
	namespace = strings.TrimSpace(namespace)
	for _, path := range contentFiles {
		name, subpath, ok := staticResourceNameAndSubpath(path)
		if !ok {
			name = resourceNameFromContentPath(path)
		}
		key := lookupKey(name)
		resource := byName[key]
		if resource == nil {
			resource = &storage.StaticResourceMetadata{Name: name, NamespacePrefix: namespace, URL: StaticResourceURL(name)}
			byName[key] = resource
		}
		if subpath != "" {
			if resource.Files == nil {
				resource.Files = make(map[string]string)
			}
			resource.Files[subpath] = path
			if root := staticResourceContentRoot(path, subpath); root != "" && resource.ContentPath == "" {
				resource.ContentPath = root
			}
			continue
		}
		content, err := in.ReadFile(path)
		if err != nil {
			return nil, err
		}
		resource.ContentPath = path
		resource.Content = string(content)
	}
	for _, path := range metaFiles {
		meta, err := loadResourceMeta(in, path)
		if err != nil {
			return nil, err
		}
		name := resourceNameFromMetaPath(path)
		resource := byName[lookupKey(name)]
		if resource == nil {
			resource = &storage.StaticResourceMetadata{Name: name, NamespacePrefix: namespace, URL: StaticResourceURL(name)}
			byName[lookupKey(name)] = resource
		}
		resource.NamespacePrefix = namespace
		resource.MetadataPath = path
		resource.ContentType = strings.TrimSpace(meta.ContentType)
		resource.CacheControl = strings.TrimSpace(meta.CacheControl)
		resource.Description = strings.TrimSpace(meta.Description)
	}
	out := make([]storage.StaticResourceMetadata, 0, len(byName))
	for _, resource := range byName {
		out = append(out, *resource)
	}
	return out, nil
}

func staticResourceNameAndSubpath(file string) (name string, subpath string, ok bool) {
	parts := strings.Split(filepath.ToSlash(file), "/")
	for i, part := range parts {
		if part == "staticresources" && i+1 < len(parts) {
			name = strings.TrimSuffix(parts[i+1], ".resource")
			if i+2 < len(parts) {
				subpath = strings.Join(parts[i+2:], "/")
			} else if name == parts[i+1] {
				name = strings.TrimSuffix(name, filepath.Ext(name))
			}
			return name, subpath, name != ""
		}
	}
	return "", "", false
}

func staticResourceContentRoot(file, subpath string) string {
	subpath = filepath.FromSlash(strings.Trim(subpath, "/"))
	if subpath == "" {
		return ""
	}
	root := filepath.Clean(file)
	for _, part := range strings.Split(subpath, string(filepath.Separator)) {
		if part == "" {
			continue
		}
		root = filepath.Dir(root)
	}
	return root
}

func loadContentAssets(in inputs, contentFiles, metaFiles []string) ([]storage.ContentAssetMetadata, error) {
	byName := make(map[string]*storage.ContentAssetMetadata)
	for _, path := range contentFiles {
		name := trimKnownSuffix(filepath.Base(path), ".asset")
		content, err := in.ReadFile(path)
		if err != nil {
			return nil, err
		}
		byName[lookupKey(name)] = &storage.ContentAssetMetadata{Name: name, ContentPath: path, Content: string(content), URL: ContentAssetURL(name)}
	}
	for _, path := range metaFiles {
		meta, err := loadResourceMeta(in, path)
		if err != nil {
			return nil, err
		}
		name := trimKnownSuffix(filepath.Base(path), ".asset-meta.xml")
		asset := byName[lookupKey(name)]
		if asset == nil {
			asset = &storage.ContentAssetMetadata{Name: name, URL: ContentAssetURL(name)}
			byName[lookupKey(name)] = asset
		}
		asset.MetadataPath = path
		asset.ContentType = strings.TrimSpace(meta.ContentType)
		asset.Description = strings.TrimSpace(meta.Description)
	}
	out := make([]storage.ContentAssetMetadata, 0, len(byName))
	for _, asset := range byName {
		out = append(out, *asset)
	}
	return out, nil
}

func loadEmailTemplates(in inputs, paths []string, namespace string) ([]storage.EmailTemplateMetadata, error) {
	byName := make(map[string]*storage.EmailTemplateMetadata)
	for _, path := range paths {
		name := emailTemplateNameFromPath(path)
		key := lookupKey(name)
		template := byName[key]
		if template == nil {
			template = &storage.EmailTemplateMetadata{Name: name, DeveloperName: name, Namespace: namespace}
			// Metadata API email templates identify their folder in the path;
			// folderName is commonly absent from the companion XML (R205-R213).
			folderPath := filepath.Dir(path)
			if strings.EqualFold(filepath.Base(filepath.Dir(folderPath)), "email") {
				template.FolderName = filepath.Base(folderPath)
			}
			byName[key] = template
		}
		lower := strings.ToLower(path)
		if strings.HasSuffix(lower, ".email-meta.xml") {
			meta, err := loadEmailTemplateMeta(in, path)
			if err != nil {
				return nil, err
			}
			template.MetadataPath = path
			template.File = firstNonEmpty(template.File, path)
			if meta.FullName != "" {
				template.Name = meta.FullName
				template.DeveloperName = developerNameFromFullName(meta.FullName)
			}
			if meta.Name != "" {
				template.Name = meta.Name
			}
			template.Subject = strings.TrimSpace(meta.Subject)
			if strings.TrimSpace(meta.Body) != "" {
				template.Body = strings.TrimSpace(meta.Body)
			}
			template.HTMLValue = strings.TrimSpace(meta.HTMLValue)
			template.Markup = strings.TrimSpace(meta.Markup)
			template.TemplateType = strings.TrimSpace(meta.TemplateType)
			template.TemplateStyle = strings.TrimSpace(meta.TemplateStyle)
			template.Encoding = strings.TrimSpace(meta.Encoding)
			template.Description = strings.TrimSpace(meta.Description)
			if folder := strings.TrimSpace(meta.FolderName); folder != "" {
				template.FolderName = folder
			}
			template.Active = meta.Active == nil || *meta.Active
			continue
		}
		content, err := in.ReadFile(path)
		if err != nil {
			return nil, err
		}
		template.File = path
		template.Body = strings.TrimSpace(string(content))
		if template.Active == false {
			template.Active = true
		}
	}
	out := make([]storage.EmailTemplateMetadata, 0, len(byName))
	for _, template := range byName {
		if template.DeveloperName == "" {
			template.DeveloperName = developerNameFromFullName(template.Name)
		}
		out = append(out, *template)
	}
	return out, nil
}

func loadEmailTemplateMeta(in inputs, path string) (emailTemplateXML, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return emailTemplateXML{}, err
	}
	var raw emailTemplateXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return emailTemplateXML{}, err
	}
	return raw, nil
}

func loadResourceMeta(in inputs, path string) (staticResourceXML, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return staticResourceXML{}, err
	}
	var raw staticResourceXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return staticResourceXML{}, err
	}
	return raw, nil
}

func loadNamedCredential(path string, readMetadata func(string) ([]byte, error)) (storage.EndpointMetadata, error) {
	data, err := readMetadata(path)
	if err != nil {
		return storage.EndpointMetadata{}, err
	}
	var raw namedCredentialXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return storage.EndpointMetadata{}, err
	}
	name := strings.TrimSpace(raw.FullName)
	if name == "" {
		name = baseNoMetaExt(path)
	}
	return storage.EndpointMetadata{Kind: "NamedCredential", Name: name, URL: strings.TrimSpace(raw.Endpoint), Protocol: strings.TrimSpace(raw.Protocol), PrincipalType: strings.TrimSpace(raw.PrincipalType), Active: true, File: path}, nil
}

func loadRemoteSite(in inputs, path string) (storage.EndpointMetadata, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return storage.EndpointMetadata{}, err
	}
	var raw remoteSiteXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return storage.EndpointMetadata{}, err
	}
	name := strings.TrimSpace(raw.FullName)
	if name == "" {
		name = baseNoMetaExt(path)
	}
	active := true
	if raw.Active != nil {
		active = *raw.Active
	}
	return storage.EndpointMetadata{Kind: "RemoteSiteSetting", Name: name, URL: strings.TrimSpace(raw.URL), Active: active, File: path}, nil
}

func ensureMetadataObjects(org *storage.OrgState, p project.Project, readMetadata func(string) ([]byte, error)) {
	if org == nil {
		return
	}
	if org.Objects == nil {
		org.Objects = make(map[string]storage.ObjectState)
	}
	ensureStaticResourceObject(org)
	ensureNamedCredentialObject(org, p, readMetadata)
	if len(org.Metadata.EmailTemplates) > 0 {
		ensureEmailTemplateObject(org)
	}
}

func ensureApexPageObject(in inputs, org *storage.OrgState, pageFiles []string, namespace, projectAPIVersion string) error {
	if org == nil || len(pageFiles) == 0 {
		return nil
	}
	object := storage.NewObjectState(storage.ObjectDefinition{
		APIName:   "ApexPage",
		Label:     "Apex Page",
		KeyPrefix: "066",
		Fields: map[string]storage.Field{
			"Id":                          {APIName: "Id", Label: "Record ID", Type: storage.FieldID},
			"Name":                        {APIName: "Name", Label: "Name", Type: storage.FieldString},
			"NamespacePrefix":             {APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: storage.FieldString},
			"ApiVersion":                  {APIName: "ApiVersion", Label: "API Version", Type: storage.FieldDecimal},
			"ControllerKey":               {APIName: "ControllerKey", Label: "Controller Key", Type: storage.FieldString},
			"ControllerType":              {APIName: "ControllerType", Label: "Controller Type", Type: storage.FieldString},
			"Description":                 {APIName: "Description", Label: "Description", Type: storage.FieldString},
			"IsAvailableInTouch":          {APIName: "IsAvailableInTouch", Label: "Available in Touch", Type: storage.FieldBoolean},
			"IsConfirmationTokenRequired": {APIName: "IsConfirmationTokenRequired", Label: "Confirmation Token Required", Type: storage.FieldBoolean},
			"Markup":                      {APIName: "Markup", Label: "Markup", Type: storage.FieldString},
			"MasterLabel":                 {APIName: "MasterLabel", Label: "Master Label", Type: storage.FieldString},
		},
	})
	paths := append([]string(nil), pageFiles...)
	sort.Strings(paths)
	for i, path := range paths {
		name := visualforcePageName(path)
		if name == "" {
			continue
		}
		meta, err := loadVisualforcePageMeta(in, visualforcePageMetaPath(path))
		if err != nil {
			return err
		}
		apiVersion, err := visualforceAPIVersion(in, path, projectAPIVersion, apexversion.NormalizeSource)
		if err != nil {
			return err
		}
		markup := ""
		if !hasSuffixFold(path, ".page-meta.xml") {
			data, err := in.ReadFile(path)
			if err == nil {
				markup = string(data)
			}
		}
		id := storage.ID("066" + leftPad(i+1, 12))
		object.PutRecord(id, storage.Record{ID: id, Object: "ApexPage", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":                          storage.IDValue(id),
			"Name":                        storage.StringValue(name),
			"NamespacePrefix":             storage.StringValue(namespace),
			"ApiVersion":                  visualforcePageAPIVersion(apiVersion),
			"ControllerKey":               storage.NullValue(),
			"ControllerType":              storage.NullValue(),
			"Description":                 storage.StringValue(meta.Description),
			"IsAvailableInTouch":          storage.BooleanValue(meta.AvailableInTouch != nil && *meta.AvailableInTouch),
			"IsConfirmationTokenRequired": storage.BooleanValue(meta.ConfirmationTokenRequired != nil && *meta.ConfirmationTokenRequired),
			"Markup":                      storage.StringValue(markup),
			"MasterLabel":                 storage.StringValue(firstNonEmpty(meta.Label, name)),
		}})
	}
	org.Objects["ApexPage"] = object
	return nil
}

// ReportedVisualforceAPIVersion returns the declared page or component API
// version for Tooling, falling back to the project version when absent.
func ReportedVisualforceAPIVersion(path, fallback string) (string, error) {
	return visualforceAPIVersion(project.Project{}, path, fallback, apexversion.NormalizeSource)
}

// EffectiveVisualforceAPIVersionForProject reads the sidecar through p and
// applies the runtime API version floor.
func EffectiveVisualforceAPIVersionForProject(p project.Project, path, fallback string) (string, error) {
	return visualforceAPIVersion(p, path, fallback, apexversion.PreserveSource)
}

func visualforceAPIVersion(in inputs, path, fallback string, normalize func(string) (string, error)) (string, error) {
	projectVersion, err := normalize(fallback)
	if err != nil {
		return "", fmt.Errorf("invalid project source API version %q: %w", strings.TrimSpace(fallback), err)
	}

	metaPath := visualforceMetadataPath(path)
	data, err := in.ReadFile(metaPath)
	if err != nil {
		if os.IsNotExist(err) {
			return projectVersion, nil
		}
		return "", fmt.Errorf("load Visualforce page metadata %s: %w", metaPath, err)
	}
	var metadata struct {
		APIVersion string `xml:"apiVersion"`
	}
	if err := xml.Unmarshal(data, &metadata); err != nil {
		return "", fmt.Errorf("load Visualforce page metadata %s: %w", metaPath, err)
	}
	if strings.TrimSpace(metadata.APIVersion) == "" {
		return projectVersion, nil
	}
	version, err := normalize(metadata.APIVersion)
	if err != nil {
		return "", fmt.Errorf("unsupported Visualforce source API version %q in %s: %w", strings.TrimSpace(metadata.APIVersion), metaPath, err)
	}
	return version, nil
}

func ensureStaticResourceObject(org *storage.OrgState) {
	object := storage.NewObjectState(storage.ObjectDefinition{
		APIName:   "StaticResource",
		Label:     "Static Resource",
		KeyPrefix: "081",
		Fields: map[string]storage.Field{
			"Name":            {APIName: "Name", Label: "Name", Type: storage.FieldString},
			"Body":            {APIName: "Body", Label: "Body", Type: storage.FieldBlob},
			"BodyLength":      {APIName: "BodyLength", Label: "Size", Type: storage.FieldInteger},
			"ContentType":     {APIName: "ContentType", Label: "Content Type", Type: storage.FieldString},
			"CacheControl":    {APIName: "CacheControl", Label: "Cache Control", Type: storage.FieldString},
			"NamespacePrefix": {APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: storage.FieldString},
			"SystemModStamp":  {APIName: "SystemModStamp", Label: "System Modstamp", Type: storage.FieldDateTime},
			"URL":             {APIName: "URL", Label: "URL", Type: storage.FieldString},
		},
	})
	for i, resource := range org.Metadata.StaticResources {
		id := storage.ID("081" + leftPad(i+1, 12))
		object.PutRecord(id, staticResourceRecord(id, resource))
	}
	org.Objects["StaticResource"] = object
}

// ApplySavedStaticResources publishes deployments in the org registry and SOQL records.
func ApplySavedStaticResources(org *storage.OrgState, saved []storage.SavedToolingRecord) {
	var object *storage.ObjectState
	for _, row := range saved {
		if row.Object != "StaticResource" {
			continue
		}
		if object == nil {
			*org = org.CloneObjectsShallow(1)
			org.Metadata.StaticResources = slices.Clone(org.Metadata.StaticResources)
			if _, exists := org.Objects[row.Object]; !exists {
				ensureStaticResourceObject(org)
			}
			object, _ = storage.EnsureMutableObjectRecords(org, row.Object)
		}
		entry := storage.StaticResourceMetadata{Name: row.Name, NamespacePrefix: org.Namespace, Content: string(row.Body), ContentType: row.ContentType, CacheControl: row.CacheControl, URL: StaticResourceURL(row.Name)}
		idx := slices.IndexFunc(org.Metadata.StaticResources, func(old storage.StaticResourceMetadata) bool {
			return strings.EqualFold(old.Name, row.Name) && strings.EqualFold(old.NamespacePrefix, org.Namespace)
		})
		if idx < 0 {
			// Unqualified lookups prefer the org resource over installed dependencies.
			org.Metadata.StaticResources = slices.Insert(org.Metadata.StaticResources, 0, entry)
		} else {
			org.Metadata.StaticResources[idx] = entry
		}
		id := metadataRecordIDForIdentity(*object, func(record storage.Record) bool {
			return strings.EqualFold(record.Fields["Name"].String, row.Name) && strings.EqualFold(record.Fields["NamespacePrefix"].String, org.Namespace)
		})
		object.PutRecord(id, staticResourceRecord(id, entry))
		org.Objects[row.Object] = *object
	}
}

func staticResourceRecord(id storage.ID, resource storage.StaticResourceMetadata) storage.Record {
	return storage.Record{ID: id, Object: "StaticResource", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
		"Name":            storage.StringValue(resource.Name),
		"Body":            storage.BlobValue(resource.Content),
		"BodyLength":      storage.IntegerValue(int64(len(resource.Content))),
		"ContentType":     storage.StringValue(resource.ContentType),
		"CacheControl":    storage.StringValue(resource.CacheControl),
		"NamespacePrefix": staticResourceNamespaceValue(resource.NamespacePrefix),
		"SystemModStamp":  storage.DateTimeValue("2026-01-01T00:00:00Z"),
		"URL":             storage.StringValue(resourceURL(resource)),
	}}
}

func staticResourceNamespaceValue(namespace string) storage.Value {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return storage.NullValue()
	}
	return storage.StringValue(namespace)
}

func ensureEmailTemplateObject(org *storage.OrgState) {
	storage.EnsureStandardObject(org, "EmailTemplate")
	object := org.Objects["EmailTemplate"]
	for i, template := range org.Metadata.EmailTemplates {
		folder := storage.StringValue(template.FolderName)
		if folderID, ok := projectFolderID(org, "Email", template.FolderName); ok {
			folder = storage.IDValue(folderID)
		}
		id := storage.ProjectEmailTemplateID(i)
		object.PutRecord(id, storage.Record{ID: id, Object: "EmailTemplate", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":              storage.IDValue(id),
			"Name":            storage.StringValue(firstNonEmpty(template.Name, template.DeveloperName)),
			"DeveloperName":   storage.StringValue(firstNonEmpty(template.DeveloperName, developerNameFromFullName(template.Name))),
			"NamespacePrefix": storage.StringValue(template.Namespace),
			"Subject":         storage.StringValue(template.Subject),
			"Body":            storage.StringValue(template.Body),
			"HtmlValue":       storage.StringValue(template.HTMLValue),
			"Markup":          storage.StringValue(template.Markup),
			"Description":     storage.StringValue(template.Description),
			"Encoding":        storage.StringValue(template.Encoding),
			"TemplateType":    storage.StringValue(template.TemplateType),
			"TemplateStyle":   storage.StringValue(template.TemplateStyle),
			"FolderId":        folder,
			"IsActive":        storage.BooleanValue(template.Active),
		}})
	}
	org.Objects["EmailTemplate"] = object
}

func ensureFolderObject(in inputs, org *storage.OrgState, folderFiles []string, namespace string, readers ...func(string) ([]byte, error)) error {
	if org == nil || len(folderFiles) == 0 {
		return nil
	}
	if org.Objects == nil {
		org.Objects = make(map[string]storage.ObjectState)
	}
	object := org.Objects["Folder"]
	object.Definition = object.Definition.Clone()
	if object.Definition.APIName == "" {
		object.Definition.APIName = "Folder"
	}
	if object.Definition.Label == "" {
		object.Definition.Label = "Folder"
	}
	if object.Definition.PluralLabel == "" {
		object.Definition.PluralLabel = "Folders"
	}
	if object.Definition.KeyPrefix == "" {
		object.Definition.KeyPrefix = "00l"
	}
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	ensureFolderFields(&object.Definition)

	paths := append([]string(nil), folderFiles...)
	sort.Strings(paths)
	for _, path := range paths {
		meta, err := loadFolderMeta(in, path, readers...)
		if err != nil {
			return err
		}
		developerName := folderDeveloperName(path)
		name := firstNonEmpty(meta.Name, developerName)
		if name == "" {
			continue
		}
		namespaceValue := storage.NullValue()
		if strings.TrimSpace(namespace) != "" {
			namespaceValue = storage.StringValue(strings.TrimSpace(namespace))
		}
		folderType := folderTypeFromPath(path)
		id := metadataRecordIDForIdentity(object, func(record storage.Record) bool {
			return strings.EqualFold(record.Fields["Type"].String, folderType) && strings.EqualFold(record.Fields["DeveloperName"].String, developerName)
		})
		if folderType == "Report" {
			for _, share := range meta.FolderShares {
				org.Metadata.ReportFolderShares = append(org.Metadata.ReportFolderShares, storage.ProjectReportFolderShare{FolderID: id, AccessLevel: strings.TrimSpace(share.AccessLevel), SharedTo: strings.TrimSpace(share.SharedTo), SharedToType: strings.TrimSpace(share.SharedToType)})
			}
		}
		object.PutRecord(id, storage.Record{ID: id, Object: "Folder", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":                 storage.IDValue(id),
			"Name":               storage.StringValue(name),
			"DeveloperName":      storage.StringValue(developerName),
			"Type":               storage.StringValue(folderType),
			"NamespacePrefix":    namespaceValue,
			"AccessType":         storage.StringValue(strings.TrimSpace(meta.AccessType)),
			"PublicFolderAccess": storage.StringValue(strings.TrimSpace(meta.PublicFolderAccess)),
		}})
	}
	org.Objects["Folder"] = object
	return nil
}

func ensureDocumentAndReportObjects(in inputs, org *storage.OrgState, folderFiles []string, namespace string, scanFolderItems bool) error {
	if org == nil || len(folderFiles) == 0 {
		return nil
	}
	paths := append([]string(nil), folderFiles...)
	sort.Strings(paths)
	for _, path := range paths {
		switch folderTypeFromPath(path) {
		case "Document":
			if err := loadFolderDocuments(in, org, path, namespace); err != nil {
				return err
			}
		case "Report":
			if !scanFolderItems {
				continue
			}
			if err := loadFolderReports(in, org, path, namespace); err != nil {
				return err
			}
		case "Dashboard":
			if !scanFolderItems {
				continue
			}
			if err := loadFolderDashboards(in, org, path, namespace); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadFolderDocuments(in inputs, org *storage.OrgState, folderPath, namespace string) error {
	directory := filepath.Join(filepath.Dir(folderPath), folderDeveloperName(folderPath))
	entries, err := in.ReadDir(directory)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	storage.EnsureStandardObject(org, "Document")
	object := org.Objects["Document"]
	folderID, ok := projectFolderID(org, "Document", folderDeveloperName(folderPath))
	if !ok {
		return fmt.Errorf("document folder %s was not indexed", folderPath)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(name), "-meta.xml") {
			continue
		}
		metaPath := filepath.Join(directory, name)
		contentPath, err := documentContentPath(metaPath, entries)
		if err != nil {
			return err
		}
		content, err := in.ReadFile(contentPath)
		if err != nil {
			return fmt.Errorf("load document body %s: %w", contentPath, err)
		}
		meta, err := loadDocumentMeta(in, metaPath)
		if err != nil {
			return err
		}
		fileName := filepath.Base(contentPath)
		documentName := firstNonEmpty(strings.TrimSpace(meta.Name), fileName)
		developerName := strings.TrimSuffix(documentName, filepath.Ext(documentName))
		id := metadataRecordIDForIdentity(object, func(record storage.Record) bool {
			return record.Fields["FolderId"].ID == folderID && strings.EqualFold(record.Fields["DeveloperName"].String, developerName)
		})
		object.PutRecord(id, storage.Record{ID: id, Object: "Document", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":                storage.IDValue(id),
			"Name":              storage.StringValue(documentName),
			"DeveloperName":     storage.StringValue(developerName),
			"Body":              storage.BlobValue(string(content)),
			"BodyLength":        storage.IntegerValue(int64(len(content))),
			"FolderId":          storage.IDValue(folderID),
			"IsInternalUseOnly": storage.BooleanValue(meta.InternalUseOnly != nil && *meta.InternalUseOnly),
			"IsPublic":          storage.BooleanValue(meta.Public != nil && *meta.Public),
			"NamespacePrefix":   nullableNamespace(namespace),
			"Type":              storage.StringValue(strings.TrimPrefix(filepath.Ext(fileName), ".")),
		}})
	}
	org.Objects["Document"] = object
	return nil
}

// Source-format Document metadata omits the body's extension from its sidecar.
// Metadata API source instead retains that extension before -meta.xml.
func documentContentPath(metaPath string, entries []os.DirEntry) (string, error) {
	if !hasSuffixFold(metaPath, ".document-meta.xml") {
		return strings.TrimSuffix(metaPath, "-meta.xml"), nil
	}
	base := trimKnownSuffix(filepath.Base(metaPath), ".document-meta.xml")
	var contentPath string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || hasSuffixFold(name, "-meta.xml") || strings.TrimSuffix(name, filepath.Ext(name)) != base {
			continue
		}
		if contentPath != "" {
			return "", fmt.Errorf("multiple content files for document metadata %s", metaPath)
		}
		contentPath = filepath.Join(filepath.Dir(metaPath), name)
	}
	if contentPath == "" {
		return "", fmt.Errorf("missing content file for document metadata %s", metaPath)
	}
	return contentPath, nil
}

func loadFolderReports(in inputs, org *storage.OrgState, folderPath, namespace string) error {
	directory := filepath.Join(filepath.Dir(folderPath), folderDeveloperName(folderPath))
	entries, err := in.ReadDir(directory)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	storage.EnsureStandardObject(org, "Report")
	object := org.Objects["Report"]
	folderName := folderDeveloperName(folderPath)
	folderMeta, err := loadFolderMeta(in, folderPath)
	if err != nil {
		return err
	}
	folderLabel := firstNonEmpty(strings.TrimSpace(folderMeta.Name), folderName)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || (!strings.HasSuffix(strings.ToLower(name), ".report-meta.xml") && !strings.HasSuffix(strings.ToLower(name), ".report")) {
			continue
		}
		metaPath := filepath.Join(directory, name)
		meta, err := loadReportMeta(in, metaPath)
		if err != nil {
			return err
		}
		developerName := metadataNameFromPath(metaPath, ".report-meta.xml", ".report")
		id := metadataRecordIDForIdentity(object, func(record storage.Record) bool {
			return strings.EqualFold(record.Fields["DeveloperName"].String, developerName) && strings.EqualFold(record.Fields["NamespacePrefix"].String, strings.TrimSpace(namespace))
		})
		object.PutRecord(id, storage.Record{ID: id, Object: "Report", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":              storage.IDValue(id),
			"Name":            storage.StringValue(firstNonEmpty(strings.TrimSpace(meta.Name), developerName)),
			"DeveloperName":   storage.StringValue(developerName),
			"FolderName":      storage.StringValue(folderLabel),
			"Format":          storage.StringValue(strings.TrimSpace(meta.Format)),
			"NamespacePrefix": nullableNamespace(namespace),
		}})
	}
	org.Objects["Report"] = object
	return nil
}

func loadFolderDashboards(in inputs, org *storage.OrgState, folderPath, namespace string) error {
	folderDeveloperName := folderDeveloperName(folderPath)
	folderID, ok := projectFolderID(org, "Dashboard", folderDeveloperName)
	if !ok {
		return fmt.Errorf("dashboard folder %q not found", folderDeveloperName)
	}
	folderMeta, err := loadFolderMeta(in, folderPath)
	if err != nil {
		return err
	}
	folderLabel := firstNonEmpty(strings.TrimSpace(folderMeta.Name), folderDeveloperName)
	directory := filepath.Join(filepath.Dir(folderPath), folderDeveloperName)
	entries, err := in.ReadDir(directory)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	storage.EnsureStandardObject(org, "Dashboard")
	object := org.Objects["Dashboard"]
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || (!hasSuffixFold(name, ".dashboard-meta.xml") && !hasSuffixFold(name, ".dashboard")) {
			continue
		}
		path := filepath.Join(directory, name)
		data, err := in.ReadFile(path)
		if err != nil {
			return err
		}
		var meta dashboardXML
		if err := xml.Unmarshal(data, &meta); err != nil {
			return fmt.Errorf("load Dashboard metadata %s: %w", path, err)
		}
		developerName := metadataNameFromPath(path, ".dashboard-meta.xml", ".dashboard")
		id := metadataRecordIDForIdentity(object, func(record storage.Record) bool {
			return strings.EqualFold(record.Fields["DeveloperName"].String, developerName) && strings.EqualFold(record.Fields["NamespacePrefix"].String, strings.TrimSpace(namespace))
		})
		object.PutRecord(id, storage.Record{ID: id, Object: "Dashboard", MetadataSourceUnit: storage.ProjectMetadataSource, Fields: map[string]storage.Value{
			"Id":              storage.IDValue(id),
			"DeveloperName":   storage.StringValue(developerName),
			"Title":           storage.StringValue(firstNonEmpty(strings.TrimSpace(meta.Title), developerName)),
			"FolderId":        storage.IDValue(folderID),
			"FolderName":      storage.StringValue(folderLabel),
			"Type":            storage.StringValue(strings.TrimSpace(meta.Type)),
			"NamespacePrefix": nullableNamespace(namespace),
		}})
	}
	org.Objects["Dashboard"] = object
	return nil
}

func projectFolderID(org *storage.OrgState, folderType, developerName string) (storage.ID, bool) {
	if org == nil {
		return "", false
	}
	object, ok := org.Objects["Folder"]
	if !ok {
		return "", false
	}
	for id, record := range object.Records {
		if strings.EqualFold(record.Fields["Type"].String, folderType) && strings.EqualFold(record.Fields["DeveloperName"].String, developerName) {
			return id, true
		}
	}
	return "", false
}

func metadataRecordIDForIdentity(object storage.ObjectState, matches func(storage.Record) bool) storage.ID {
	var existing storage.ID
	for id, record := range object.Records {
		if matches(record) && (existing == "" || id < existing) {
			existing = id
		}
	}
	if existing != "" {
		return existing
	}
	prefix := object.Definition.KeyPrefix
	if prefix == "" {
		prefix = "a00"
	}
	for index := 1; ; index++ {
		id := storage.ID(prefix + leftPad(index, 15-len(prefix)))
		if _, _, exists := storage.LookupRecordByID(object.Records, id); !exists {
			return id
		}
	}
}

func nullableNamespace(namespace string) storage.Value {
	if namespace = strings.TrimSpace(namespace); namespace == "" {
		return storage.NullValue()
	}
	return storage.StringValue(namespace)
}

func loadDocumentMeta(in inputs, path string) (documentXML, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return documentXML{}, err
	}
	var raw documentXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return documentXML{}, fmt.Errorf("load Document metadata %s: %w", path, err)
	}
	return raw, nil
}

func loadReportMeta(in inputs, path string) (reportXML, error) {
	data, err := in.ReadFile(path)
	if err != nil {
		return reportXML{}, err
	}
	var raw reportXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return reportXML{}, fmt.Errorf("load Report metadata %s: %w", path, err)
	}
	return raw, nil
}

func ensureFolderFields(definition *storage.ObjectDefinition) {
	if definition.Fields == nil {
		definition.Fields = make(map[string]storage.Field)
	}
	for _, field := range []storage.Field{
		{APIName: "Id", Label: "Record ID", Type: storage.FieldID},
		{APIName: "Name", Label: "Name", Type: storage.FieldString},
		{APIName: "DeveloperName", Label: "Developer Name", Type: storage.FieldString},
		{APIName: "Type", Label: "Type", Type: storage.FieldString},
		{APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: storage.FieldString},
		{APIName: "AccessType", Label: "Access Type", Type: storage.FieldString},
		{APIName: "PublicFolderAccess", Label: "Public Folder Access", Type: storage.FieldString},
	} {
		if _, ok := definition.Fields[field.APIName]; !ok {
			definition.Fields[field.APIName] = field
		}
	}
}

func loadFolderMeta(in inputs, path string, readers ...func(string) ([]byte, error)) (folderXML, error) {
	read := in.ReadFile
	if len(readers) > 0 && readers[0] != nil {
		read = readers[0]
	}
	data, err := read(path)
	if err != nil {
		return folderXML{}, err
	}
	var raw folderXML
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := xml.Unmarshal(data, &raw); err != nil {
			return folderXML{}, err
		}
	}
	return raw, nil
}

func folderDeveloperName(path string) string {
	if isLegacyFolderMetadataPath(path) {
		return metadataNameFromPath(path, "-meta.xml")
	}
	return metadataNameFromPath(path,
		".documentFolder-meta.xml",
		".emailFolder-meta.xml",
		".reportFolder-meta.xml",
		".dashboardFolder-meta.xml",
	)
}

func isLegacyFolderMetadataPath(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, "-meta.xml") || strings.HasSuffix(base, ".documentfolder-meta.xml") || strings.HasSuffix(base, ".emailfolder-meta.xml") || strings.HasSuffix(base, ".reportfolder-meta.xml") || strings.HasSuffix(base, ".dashboardfolder-meta.xml") {
		return false
	}
	switch strings.ToLower(filepath.Base(filepath.Dir(path))) {
	case "documents", "reports", "dashboards":
		return true
	default:
		return false
	}
}

func folderTypeFromPath(path string) string {
	if isLegacyFolderMetadataPath(path) {
		switch strings.ToLower(filepath.Base(filepath.Dir(path))) {
		case "documents":
			return "Document"
		case "reports":
			return "Report"
		case "dashboards":
			return "Dashboard"
		}
	}
	lower := strings.ToLower(filepath.Base(path))
	switch {
	case strings.HasSuffix(lower, ".documentfolder-meta.xml"):
		return "Document"
	case strings.HasSuffix(lower, ".emailfolder-meta.xml"):
		return "Email"
	case strings.HasSuffix(lower, ".reportfolder-meta.xml"):
		return "Report"
	case strings.HasSuffix(lower, ".dashboardfolder-meta.xml"):
		return "Dashboard"
	default:
		return ""
	}
}

func visualforcePageName(path string) string {
	base := filepath.Base(path)
	if hasSuffixFold(base, ".page-meta.xml") {
		return base[:len(base)-len(".page-meta.xml")]
	}
	return trimKnownSuffix(base, ".page")
}

func visualforcePageMetaPath(path string) string {
	return visualforceMetadataPath(path)
}

func visualforceMetadataPath(path string) string {
	if hasSuffixFold(path, ".page-meta.xml") || hasSuffixFold(path, ".component-meta.xml") {
		return path
	}
	return path + "-meta.xml"
}

func loadVisualforcePageMeta(in inputs, path string) (visualforcePageXML, error) {
	var page visualforcePageXML
	data, err := in.ReadFile(path)
	if err != nil {
		return page, nil
	}
	if err := xml.Unmarshal(data, &page); err != nil {
		return visualforcePageXML{}, fmt.Errorf("load Visualforce page metadata %s: %w", path, err)
	}
	return page, nil
}

func visualforcePageAPIVersion(raw string) storage.Value {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return storage.NullValue()
	}
	return storage.DecimalValue(raw)
}

func sortRegistry(registry *storage.MetadataRegistry) {
	sort.Slice(registry.FeatureParameters, func(i, j int) bool {
		left, right := registry.FeatureParameters[i], registry.FeatureParameters[j]
		if !strings.EqualFold(left.Name, right.Name) {
			return strings.ToLower(left.Name) < strings.ToLower(right.Name)
		}
		return strings.ToLower(left.Type) < strings.ToLower(right.Type)
	})
	sort.Slice(registry.DataWeaveResources, func(i, j int) bool {
		a, b := registry.DataWeaveResources[i], registry.DataWeaveResources[j]
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ContentPath < b.ContentPath
	})
	sort.Slice(registry.Labels, func(i, j int) bool {
		if registry.Labels[i].Name != registry.Labels[j].Name {
			return registry.Labels[i].Name < registry.Labels[j].Name
		}
		return registry.Labels[i].Language < registry.Labels[j].Language
	})
	sort.Slice(registry.Tabs, func(i, j int) bool { return registry.Tabs[i].Name < registry.Tabs[j].Name })
	sort.Slice(registry.Applications, func(i, j int) bool { return registry.Applications[i].Name < registry.Applications[j].Name })
	sort.Slice(registry.QuickActions, func(i, j int) bool { return registry.QuickActions[i].Name < registry.QuickActions[j].Name })
	sort.Slice(registry.DataCategoryGroups, func(i, j int) bool {
		if registry.DataCategoryGroups[i].SObjectName != registry.DataCategoryGroups[j].SObjectName {
			return registry.DataCategoryGroups[i].SObjectName < registry.DataCategoryGroups[j].SObjectName
		}
		return registry.DataCategoryGroups[i].Name < registry.DataCategoryGroups[j].Name
	})
	sort.Slice(registry.FieldSets, func(i, j int) bool {
		if registry.FieldSets[i].ObjectName != registry.FieldSets[j].ObjectName {
			return registry.FieldSets[i].ObjectName < registry.FieldSets[j].ObjectName
		}
		return registry.FieldSets[i].Name < registry.FieldSets[j].Name
	})
	sort.Slice(registry.StaticResources, func(i, j int) bool { return registry.StaticResources[i].Name < registry.StaticResources[j].Name })
	sort.Slice(registry.ContentAssets, func(i, j int) bool { return registry.ContentAssets[i].Name < registry.ContentAssets[j].Name })
	sort.Slice(registry.Endpoints, func(i, j int) bool {
		if registry.Endpoints[i].Name != registry.Endpoints[j].Name {
			return registry.Endpoints[i].Name < registry.Endpoints[j].Name
		}
		return registry.Endpoints[i].Kind < registry.Endpoints[j].Kind
	})
	sort.Slice(registry.MessageChannels, func(i, j int) bool {
		a, b := registry.MessageChannels[i], registry.MessageChannels[j]
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.File < b.File
	})
	sort.Slice(registry.EmailTemplates, func(i, j int) bool {
		return registry.EmailTemplates[i].DeveloperName < registry.EmailTemplates[j].DeveloperName
	})
}

func resourceURL(resource storage.StaticResourceMetadata) string {
	if strings.TrimSpace(resource.URL) != "" {
		return resource.URL
	}
	return StaticResourceURL(resource.Name)
}

func assetURL(asset storage.ContentAssetMetadata) string {
	if strings.TrimSpace(asset.URL) != "" {
		return asset.URL
	}
	return ContentAssetURL(asset.Name)
}

func joinURLPath(base, path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return base
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}

func resourceNameFromMetaPath(path string) string {
	base := filepath.Base(path)
	for _, suffix := range []string{".resource-meta.xml", ".staticresource-meta.xml"} {
		if hasSuffixFold(base, suffix) {
			return base[:len(base)-len(suffix)]
		}
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func resourceNameFromContentPath(path string) string {
	base := filepath.Base(path)
	if name := trimKnownSuffix(base, ".resource"); name != base {
		return name
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func baseNoMetaExt(path string) string {
	base := filepath.Base(path)
	for _, suffix := range []string{".namedCredential-meta.xml", ".namedCredential", ".remoteSite-meta.xml", ".remoteSite", ".email-meta.xml", ".email"} {
		if hasSuffixFold(base, suffix) {
			return base[:len(base)-len(suffix)]
		}
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func emailTemplateNameFromPath(path string) string {
	return baseNoMetaExt(path)
}

func developerNameFromFullName(fullName string) string {
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return ""
	}
	parts := strings.Split(fullName, "/")
	return parts[len(parts)-1]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func trimKnownSuffix(value, suffix string) string {
	if hasSuffixFold(value, suffix) {
		return value[:len(value)-len(suffix)]
	}
	return value
}

func hasPrefixFold(value, prefix string) bool {
	return len(value) >= len(prefix) && strings.EqualFold(value[:len(prefix)], prefix)
}

func hasSuffixFold(value, suffix string) bool {
	return len(value) >= len(suffix) && strings.EqualFold(value[len(value)-len(suffix):], suffix)
}

func lookupKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func stripAnyNamespaceToken(name string) string {
	first := strings.Index(name, "__")
	if first <= 0 || first+2 >= len(name) {
		return name
	}
	return name[first+2:]
}

func leftPad(value, width int) string {
	text := ""
	for value > 0 {
		text = string(rune('0'+value%10)) + text
		value /= 10
	}
	for len(text) < width {
		text = "0" + text
	}
	return text
}

// inputs is the file access a loader needs. A project.Project satisfies it and
// routes reads through the project's input view when it has one.
type inputs interface {
	ReadFile(path string) ([]byte, error)
	ReadDir(path string) ([]os.DirEntry, error)
}
