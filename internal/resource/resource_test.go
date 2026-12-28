package resource

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestLoadProjectResourcesLabelsAndEndpoints(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"pkg"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/labels/CustomLabels.labels"), `<CustomLabels>
  <labels><fullName>Greeting</fullName><value>Hello</value><language>en_US</language></labels>
  <labels><fullName>pkg__ManagedGreeting</fullName><value>Hello managed</value><language>en_US</language></labels>
</CustomLabels>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/ext__Widget__c/ext__Widget__c.object-meta.xml"), `<CustomObject><label>Widget</label></CustomObject>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/translations/fr.translation-meta.xml"), `<Translations>
  <customLabels><name>Greeting</name><label>Bonjour</label></customLabels>
</Translations>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/staticresources/Site.resource"), "site-body")
	writeFile(t, filepath.Join(root, "force-app/main/default/staticresources/Site.resource-meta.xml"), `<StaticResource><contentType>text/plain</contentType><cacheControl>Public</cacheControl></StaticResource>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/contentassets/Logo.asset"), "asset-body")
	writeFile(t, filepath.Join(root, "force-app/main/default/contentassets/Logo.asset-meta.xml"), `<ContentAsset><contentType>image/png</contentType></ContentAsset>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/tabs/ext__Widget__c.tab-meta.xml"), `<CustomTab>
  <customObject>true</customObject>
  <description>Widget tab</description>
  <label>Widgets</label>
  <motif>Custom1: Heart</motif>
</CustomTab>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/quickActions/Account.NewTask.quickAction-meta.xml"), `<QuickAction>
  <label>New Task</label>
  <type>Create</type>
  <targetObject>Account</targetObject>
  <predefinedFieldValues><field>Name</field><value>Seed Account</value></predefinedFieldValues>
  <predefinedFieldValues><field>Phone</field><value>555-0100</value></predefinedFieldValues>
</QuickAction>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fieldSets/Summary.fieldSet-meta.xml"), `<FieldSet>
  <fullName>Summary</fullName>
  <label>Account Summary</label>
  <displayedFields><field>Name</field><isRequired>true</isRequired></displayedFields>
  <availableFields><field>Rating</field></availableFields>
</FieldSet>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Account/Account.object-meta.xml"), `<CustomObject>
  <fieldSets>
    <fullName>InlineSummary</fullName>
    <label>Inline Summary</label>
    <displayedFields><field>Phone</field><isRequired>true</isRequired></displayedFields>
  </fieldSets>
</CustomObject>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/email/welcome.email"), "Hello {!Recipient.FirstName}")
	writeFile(t, filepath.Join(root, "force-app/main/default/email/welcome.email-meta.xml"), `<EmailTemplate>
  <fullName>unfiled$public/welcome</fullName>
  <name>Welcome</name>
  <subject>Welcome subject</subject>
  <htmlValue>&lt;p&gt;Hello {!Contact.FirstName}&lt;/p&gt;</htmlValue>
  <templateType>custom</templateType>
  <available>true</available>
</EmailTemplate>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/documents/GLExport.documentFolder-meta.xml"), `<DocumentFolder>
  <accessType>Public</accessType>
  <name>GL Export</name>
  <publicFolderAccess>ReadWrite</publicFolderAccess>
</DocumentFolder>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/namedCredentials/Billing.namedCredential"), `<NamedCredential><endpoint>https://billing.example.test</endpoint><protocol>NoAuthentication</protocol></NamedCredential>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/remoteSiteSettings/Maps.remoteSite"), `<RemoteSiteSetting><url>https://maps.example.test</url></RemoteSiteSetting>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := LookupLabel(registry, "pkg", "Greeting"); !ok || got != "Bonjour" {
		t.Fatalf("translated label = %q, %v", got, ok)
	}
	if got, ok := LookupLabel(registry, "pkg", "ManagedGreeting"); !ok || got != "Hello managed" {
		t.Fatalf("managed label fallback = %q, %v", got, ok)
	}
	if got, status := ResolveLabel(registry, "pkg", "ext", "External_Message"); got != "External_Message" || status != LabelLookupManagedNamespaceFallback {
		t.Fatalf("external managed label fallback = %q, %s", got, status)
	}
	if got, status := ResolveLabel(registry, "pkg", "Site", "invalid_email"); got != "invalid_email" || status != LabelLookupPlatformFallback {
		t.Fatalf("platform label fallback = %q, %s", got, status)
	}
	if got, status := ResolveLabel(registry, "pkg", "pkg", "Missing"); got != "" || status != LabelLookupMissing {
		t.Fatalf("own namespace missing label = %q, %s", got, status)
	}
	if got, status := ResolveLabel(registry, "pkg", "c", "Greeting"); got != "Bonjour" || status != LabelLookupResolved {
		t.Fatalf("c-prefixed package label = %q, %s", got, status)
	}
	if got, ok := URLForStaticResource(registry, "Site", "css/app.css"); !ok || got != "/resource/Site/css/app.css" {
		t.Fatalf("resource url = %q, %v", got, ok)
	}
	if got, ok := URLForStaticResource(registry, "pkg__Site", "css/app.css"); !ok || got != "/resource/Site/css/app.css" {
		t.Fatalf("namespaced resource url = %q, %v", got, ok)
	}
	if got, ok := URLForStaticResource(registry, "Logo", ""); !ok || got != "/sfc/servlet.shepherd/version/download/Logo" {
		t.Fatalf("asset url = %q, %v", got, ok)
	}
	if got, ok := ResolveEndpoint(registry, "callout:Billing/v1/accounts"); !ok || got != "https://billing.example.test/v1/accounts" {
		t.Fatalf("endpoint = %q, %v", got, ok)
	}
	if got, ok := ResolveEndpoint(registry, "CALLOUT:Billing/v1/accounts"); !ok || got != "https://billing.example.test/v1/accounts" {
		t.Fatalf("case-folded endpoint = %q, %v", got, ok)
	}
	if got, ok := ResolveEndpoint(registry, "callout:pkg__Billing/v1/accounts"); !ok || got != "https://billing.example.test/v1/accounts" {
		t.Fatalf("namespaced endpoint = %q, %v", got, ok)
	}
	if got, ok := ResolveEndpoint(registry, "callout:Maps/geocode"); ok || got != "callout:Maps/geocode" {
		t.Fatalf("remote site endpoint = %q, %v", got, ok)
	}
	if len(registry.Tabs) != 1 || registry.Tabs[0].Name != "ext__Widget__c" || registry.Tabs[0].Label != "Widgets" || registry.Tabs[0].SObjectName != "ext__Widget__c" {
		t.Fatalf("tabs = %#v", registry.Tabs)
	}
	if len(registry.QuickActions) != 1 || registry.QuickActions[0].Name != "Account.NewTask" || registry.QuickActions[0].TargetObject != "Account" || registry.QuickActions[0].Label != "New Task" {
		t.Fatalf("quick actions = %#v", registry.QuickActions)
	}
	if got := registry.QuickActions[0].PredefinedFieldValues; len(got) != 2 || got[0].Field != "Name" || got[0].Value != "Seed Account" || got[1].Field != "Phone" || got[1].Value != "555-0100" {
		t.Fatalf("quick action defaults = %#v", got)
	}
	if len(registry.FieldSets) != 2 || registry.FieldSets[0].ObjectName != "Account" || registry.FieldSets[0].Name != "InlineSummary" || len(registry.FieldSets[0].Fields) != 1 || !registry.FieldSets[0].Fields[0].Required || registry.FieldSets[1].Name != "Summary" || len(registry.FieldSets[1].Fields) != 1 || registry.FieldSets[1].Fields[0].Field != "Name" || !registry.FieldSets[1].Fields[0].Required {
		t.Fatalf("field sets = %#v", registry.FieldSets)
	}
	if len(registry.EmailTemplates) != 1 || registry.EmailTemplates[0].DeveloperName != "welcome" || registry.EmailTemplates[0].Body != "Hello {!Recipient.FirstName}" {
		t.Fatalf("email templates = %#v", registry.EmailTemplates)
	}
	org := storage.OrgState{Objects: map[string]storage.ObjectState{}}
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	if got := org.Objects["StaticResource"].Records["081000000000001"].Fields["Body"].String; got != "site-body" {
		t.Fatalf("StaticResource body = %q", got)
	}
	template := org.Objects["EmailTemplate"].Records["00X000000100001"]
	if got := template.Fields["DeveloperName"].String; got != "welcome" {
		t.Fatalf("EmailTemplate DeveloperName = %q", got)
	}
	if got := template.Fields["Subject"].String; got != "Welcome subject" {
		t.Fatalf("EmailTemplate Subject = %q", got)
	}
	folder := org.Objects["Folder"].Records["00l000000000001"]
	if got := folder.Fields["Name"].String; got != "GL Export" {
		t.Fatalf("Folder Name = %q", got)
	}
	if got := folder.Fields["DeveloperName"].String; got != "GLExport" {
		t.Fatalf("Folder DeveloperName = %q", got)
	}
	if got := folder.Fields["Type"].String; got != "Document" {
		t.Fatalf("Folder Type = %q", got)
	}
}

func TestApplyProjectIndexesMetadataOnlyVisualforcePage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/MetadataOnly.page-meta.xml"), `<ApexPage>
  <label>Metadata Only</label>
  <apiVersion>61.0</apiVersion>
</ApexPage>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	pages := org.Objects["ApexPage"].Records
	if len(pages) != 1 {
		t.Fatalf("ApexPage records = %#v", pages)
	}
	for _, page := range pages {
		if page.Fields["Name"].String != "MetadataOnly" || page.Fields["MasterLabel"].String != "Metadata Only" {
			t.Fatalf("ApexPage record = %#v", page)
		}
	}
}

func TestApplyProjectUsesVisualforceSidecarVersionAndProjectFallback(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	sidecarPath := filepath.Join(root, "force-app/main/default/pages/Sidecar.page")
	fallbackPath := filepath.Join(root, "force-app/main/default/pages/Fallback.page")
	writeFile(t, sidecarPath, `<apex:page/>`)
	writeFile(t, sidecarPath+"-meta.xml", `<ApexPage><apiVersion>61.0</apiVersion></ApexPage>`)
	writeFile(t, fallbackPath, `<apex:page/>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]storage.Record)
	for _, record := range org.Objects["ApexPage"].Records {
		byName[record.Fields["Name"].String] = record
	}
	if got := byName["Sidecar"].Fields["ApiVersion"].Decimal; got != "61.0" {
		t.Fatalf("sidecar API version = %q, want 61.0", got)
	}
	if got := byName["Fallback"].Fields["ApiVersion"].Decimal; got != "65.0" {
		t.Fatalf("fallback API version = %q, want 65.0", got)
	}
}

func TestApplyProjectRejectsInvalidVisualforceSidecarVersion(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/pages/Probe.page")
	writeFile(t, path, `<apex:page/>`)
	writeFile(t, path+"-meta.xml", `<ApexPage><apiVersion>67.1</apiVersion></ApexPage>`)
	org := storage.NewOrgState()
	err := ApplyProject(&org, project.Project{
		Root:                 root,
		SourceAPIVersion:     "65.0",
		VisualforcePageFiles: []string{path},
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported Visualforce source API version") {
		t.Fatalf("ApplyProject error = %v, want invalid sidecar version", err)
	}
}

func TestApplyProjectLoadsDependencyFolders(t *testing.T) {
	root := t.TempDir()
	depRoot := filepath.Join(root, "dep")
	writeFile(t, filepath.Join(depRoot, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"pkg"}`)
	writeFile(t, filepath.Join(depRoot, "force-app/main/default/documents/GLExport.documentFolder-meta.xml"), `<DocumentFolder>
  <name>GL Export</name>
</DocumentFolder>`)

	depProject, err := project.Load(depRoot)
	if err != nil {
		t.Fatal(err)
	}
	p := project.Project{
		ManagedPackageDependencies: []project.ManagedPackageDependency{{
			Namespace: "pkg",
			Status:    "loaded",
			Project:   &depProject,
		}},
	}
	org := storage.OrgState{Objects: map[string]storage.ObjectState{}}
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	folder := org.Objects["Folder"].Records["00l000000000001"]
	if got := folder.Fields["Name"].String; got != "GL Export" {
		t.Fatalf("Folder Name = %q", got)
	}
}

func TestLoadProjectDiscoversUnpackagedStaticResourceFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/staticresources/resetcss.resource"), "body")
	writeFile(t, filepath.Join(root, "force-app/main/default/staticresources/resetcss.resource-meta.xml"), `<StaticResource><contentType>text/css</contentType><cacheControl>Public</cacheControl></StaticResource>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := URLForStaticResource(registry, "resetcss", ""); !ok {
		t.Fatalf("resetcss static resource was not loaded; resources=%#v", registry.StaticResources)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	object := org.Objects["StaticResource"]
	for _, record := range object.Records {
		if record.Fields["Name"].String == "resetcss" {
			return
		}
	}
	t.Fatalf("resetcss StaticResource record was not created; records=%#v", object.Records)
}

func TestLoadStaticResourceExtensionFileUsesMetaName(t *testing.T) {
	root := t.TempDir()
	content := filepath.Join(root, "force-app/main/default/staticresources/resetcss.css")
	meta := filepath.Join(root, "force-app/main/default/staticresources/resetcss.resource-meta.xml")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, content, "h2{color:red}")
	writeFile(t, meta, `<StaticResource><contentType>text/css</contentType><cacheControl>Public</cacheControl></StaticResource>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.StaticResources) != 1 || registry.StaticResources[0].Name != "resetcss" {
		t.Fatalf("static resources = %#v", registry.StaticResources)
	}
	if registry.StaticResources[0].Content != "h2{color:red}" {
		t.Fatalf("static resource content = %q", registry.StaticResources[0].Content)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	for _, record := range org.Objects["StaticResource"].Records {
		if record.Fields["Name"].String == "resetcss" && record.Fields["Body"].String == "h2{color:red}" {
			return
		}
	}
	t.Fatalf("resetcss StaticResource body was not created; records=%#v", org.Objects["StaticResource"].Records)
}

func TestLoadResourceMemberUnderXMLNamedPackageDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"staticresources/Assets","default":true},{"path":"staticresources/Assets/templates.xml"}]}`)
	bundle := filepath.Join(root, "staticresources/Assets")
	member := filepath.Join(bundle, "templates.xml/logo.js")
	writeFile(t, member, "console.log('logo');")

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.StaticResources) != 1 {
		t.Fatalf("static resources = %#v, want Assets", registry.StaticResources)
	}
	got := registry.StaticResources[0]
	if got.Name != "Assets" || got.ContentPath != bundle || len(got.Files) != 1 || got.Files["templates.xml/logo.js"] != member {
		t.Fatalf("resource = %#v, want Assets with member templates.xml/logo.js", got)
	}
}

func TestInstallNetworkFromExternalPackageBelowResourceDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "app")
	const dir = "../staticresources/shared/main/default"
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"`+dir+`","default":true}]}`)
	network := filepath.Join(root, dir, "networks/Demo.network-meta.xml")
	writeFile(t, network, "<Network/>")

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.NetworkFiles) != 1 || p.NetworkFiles[0] != network || len(p.StaticResourceFiles) != 0 {
		t.Fatalf("networks = %v, resource content = %v, want only Network %s", p.NetworkFiles, p.StaticResourceFiles, network)
	}
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{"NetworksEnabled"})
	if err := ApplyProjectNetworks(&org, p); err != nil {
		t.Fatal(err)
	}
	records := org.Objects["Network"].Records
	if len(records) != 1 {
		t.Fatalf("installed %d networks, want Demo", len(records))
	}
	for _, record := range records {
		if got := record.Fields["Name"].String; got != "Demo" {
			t.Fatalf("installed Network name = %q, want Demo", got)
		}
	}
}

func TestLoadStaticResourcesKeepsDirectoryContentPath(t *testing.T) {
	root := t.TempDir()
	content := filepath.Join(root, "force-app/fixture-app/main/staticresources/Bundle/css/main.css")
	meta := filepath.Join(root, "force-app/fixture-app/main/staticresources/Bundle.resource-meta.xml")
	writeFile(t, content, "body{}")
	writeFile(t, meta, `<StaticResource xmlns="http://soap.sforce.com/2006/04/metadata"><contentType>text/css</contentType></StaticResource>`)

	p := project.Project{Root: root, StaticResourceFiles: []string{content}, StaticResourceMetas: []string{meta}}
	registry, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := URLForStaticResource(registry, "Bundle", "css/main.css")
	if !ok || got != "/resource/Bundle/css/main.css" {
		t.Fatalf("URLForStaticResource = %q, %t", got, ok)
	}
	if len(registry.StaticResources) != 1 || registry.StaticResources[0].Name != "Bundle" {
		t.Fatalf("static resources = %#v", registry.StaticResources)
	}
	if got := filepath.ToSlash(registry.StaticResources[0].ContentPath); !strings.HasSuffix(got, "staticresources/Bundle") {
		t.Fatalf("ContentPath = %q, want directory resource root", registry.StaticResources[0].ContentPath)
	}
}

func TestApplyProjectIncludesLoadedDependencyFieldSets(t *testing.T) {
	root := t.TempDir()
	depRoot := filepath.Join(root, "dep")
	consumerRoot := filepath.Join(root, "consumer")
	writeFile(t, filepath.Join(depRoot, "sfdx-project.json"), `{"namespace":"pkg","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(depRoot, "force-app/main/default/objects/Account/fieldSets/BillingAddress.fieldSet-meta.xml"), `<FieldSet>
  <fullName>BillingAddress</fullName>
  <label>Billing Address</label>
  <displayedFields><field>BillingStreet</field></displayedFields>
</FieldSet>`)
	writeFile(t, filepath.Join(consumerRoot, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(consumerRoot, "glade.yml"), `project:
  managedPackageDependencies: ["pkg:../dep:1.0"]
`)

	p, err := project.Load(consumerRoot)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	if len(org.Metadata.FieldSets) != 1 || org.Metadata.FieldSets[0].ObjectName != "Account" || org.Metadata.FieldSets[0].Name != "BillingAddress" || org.Metadata.FieldSets[0].Namespace != "pkg" {
		t.Fatalf("field sets = %#v", org.Metadata.FieldSets)
	}
}

func TestLoadProjectRemapsDependencyResourceNamespaces(t *testing.T) {
	root := t.TempDir()
	labelPath := filepath.Join(root, "force-app/main/labels/CustomLabels.labels-meta.xml")
	resourcePath := filepath.Join(root, "force-app/main/staticresources/BasePkg__BillingAssets.resource")
	resourceMeta := filepath.Join(root, "force-app/main/staticresources/BasePkg__BillingAssets.resource-meta.xml")
	contentAssetPath := filepath.Join(root, "force-app/main/contentassets/BasePkg__BillingLogo.asset")
	tabPath := filepath.Join(root, "force-app/main/tabs/BasePkg__Billing__c.tab-meta.xml")
	quickActionPath := filepath.Join(root, "force-app/main/quickActions/BasePkg__Billing__c.BasePkg__Create.quickAction-meta.xml")
	dataCategoryPath := filepath.Join(root, "force-app/main/datacategorygroups/Billing.dataCategoryGroup-meta.xml")
	namedCredentialPath := filepath.Join(root, "force-app/main/namedCredentials/BasePkg__BillingEndpoint.namedCredential-meta.xml")
	writeFile(t, labelPath, `<CustomLabels xmlns="http://soap.sforce.com/2006/04/metadata"><labels><fullName>BasePkg__Billing_Error</fullName><language>en_US</language><protected>false</protected><shortDescription>Billing Error</shortDescription><value>Bad bill</value></labels></CustomLabels>`)
	writeFile(t, resourcePath, "body")
	writeFile(t, resourceMeta, `<StaticResource xmlns="http://soap.sforce.com/2006/04/metadata"><cacheControl>Public</cacheControl><contentType>text/plain</contentType></StaticResource>`)
	writeFile(t, contentAssetPath, "logo")
	writeFile(t, tabPath, `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata"><customObject>true</customObject><label>Billing</label></CustomTab>`)
	writeFile(t, quickActionPath, `<QuickAction xmlns="http://soap.sforce.com/2006/04/metadata"><label>Create</label><type>Create</type><targetObject>BasePkg__Billing__c</targetObject><predefinedFieldValues><field>BasePkg__Code__c</field><value>42</value></predefinedFieldValues></QuickAction>`)
	writeFile(t, dataCategoryPath, `<DataCategoryGroup xmlns="http://soap.sforce.com/2006/04/metadata"><label>Billing</label><objectUsage><object>BasePkg__Billing__c</object></objectUsage><dataCategory><name>All</name><label>All</label></dataCategory></DataCategoryGroup>`)
	writeFile(t, namedCredentialPath, `<NamedCredential xmlns="http://soap.sforce.com/2006/04/metadata"><endpoint>https://example.com</endpoint><protocol>Password</protocol><principalType>NamedUser</principalType></NamedCredential>`)

	registry, err := LoadProject(project.Project{
		Root:      root,
		Namespace: "stagepkg",
		NamespaceRemaps: []namespaceremap.Rule{{
			From: "BasePkg",
			To:   "stagepkg",
		}},
		LabelFiles:             []string{labelPath},
		StaticResourceFiles:    []string{resourcePath},
		StaticResourceMetas:    []string{resourceMeta},
		ContentAssetFiles:      []string{contentAssetPath},
		TabFiles:               []string{tabPath},
		QuickActionFiles:       []string{quickActionPath},
		DataCategoryGroupFiles: []string{dataCategoryPath},
		NamedCredentialFiles:   []string{namedCredentialPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Labels) != 1 || registry.Labels[0].Name != "stagepkg__Billing_Error" || registry.Labels[0].Namespace != "stagepkg" {
		t.Fatalf("labels = %#v", registry.Labels)
	}
	if len(registry.StaticResources) != 1 || registry.StaticResources[0].Name != "stagepkg__BillingAssets" || registry.StaticResources[0].NamespacePrefix != "stagepkg" {
		t.Fatalf("static resources = %#v", registry.StaticResources)
	}
	if len(registry.ContentAssets) != 1 || registry.ContentAssets[0].Name != "stagepkg__BillingLogo" || registry.ContentAssets[0].URL != ContentAssetURL("stagepkg__BillingLogo") {
		t.Fatalf("content assets = %#v", registry.ContentAssets)
	}
	if len(registry.Tabs) != 1 || registry.Tabs[0].Name != "stagepkg__Billing__c" || registry.Tabs[0].SObjectName != "stagepkg__Billing__c" {
		t.Fatalf("tabs = %#v", registry.Tabs)
	}
	if len(registry.QuickActions) != 1 || registry.QuickActions[0].Name != "stagepkg__Billing__c.stagepkg__Create" || registry.QuickActions[0].TargetObject != "stagepkg__Billing__c" || len(registry.QuickActions[0].PredefinedFieldValues) != 1 || registry.QuickActions[0].PredefinedFieldValues[0].Field != "stagepkg__Code__c" {
		t.Fatalf("quick actions = %#v", registry.QuickActions)
	}
	if len(registry.DataCategoryGroups) != 1 || registry.DataCategoryGroups[0].SObjectName != "stagepkg__Billing__c" {
		t.Fatalf("data category groups = %#v", registry.DataCategoryGroups)
	}
	if len(registry.Endpoints) != 1 || registry.Endpoints[0].Name != "stagepkg__BillingEndpoint" {
		t.Fatalf("endpoints = %#v", registry.Endpoints)
	}
}

func TestApplyProjectReportsInvalidVisualforcePageMetaXML(t *testing.T) {
	root := t.TempDir()
	pagePath := filepath.Join(root, "force-app/main/default/pages/Broken.page")
	metaPath := pagePath + "-meta.xml"
	writeFile(t, pagePath, `<apex:page>Broken</apex:page>`)
	writeFile(t, metaPath, `<ApexPage><apiVersion>59.0</apiVersion>`)

	org := storage.NewOrgState()
	err := ApplyProject(&org, project.Project{
		Root:                 root,
		VisualforcePageFiles: []string{pagePath},
	})
	if err == nil {
		t.Fatal("ApplyProject err = nil, want invalid Visualforce page metadata error")
	}
	if !strings.Contains(err.Error(), "load Visualforce page metadata") || !strings.Contains(err.Error(), metaPath) {
		t.Fatalf("ApplyProject err = %v, want metadata path context", err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFieldSetDisplayedMembersPreserveOrderAndRequiredness(t *testing.T) {
	raw := fieldSetXML{
		DisplayedFields: []fieldSetMemberXML{{Field: " Email "}, {Field: "LastName", Required: true}},
		AvailableFields: []fieldSetMemberXML{{Field: "CreatedDate", Required: true}},
	}
	got := fieldSetFromXML(raw, "Contact", "Summary", "pkg", "source.xml")
	if len(got.Fields) != 2 || got.Fields[0].Field != "Email" || got.Fields[0].Required || got.Fields[1].Field != "LastName" || !got.Fields[1].Required {
		t.Fatalf("displayed fields = %#v", got.Fields)
	}
	raw.DisplayedFields = nil
	if fields := fieldSetFromXML(raw, "Contact", "Empty", "pkg", "source.xml").Fields; len(fields) != 0 {
		t.Fatalf("available-only fields = %#v", fields)
	}
}

func TestApplyProjectStoresHistoricalVisualforceAPIVersions(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"48.0"}`)
	sidecarPath := filepath.Join(root, "force-app/main/default/pages/Sidecar.page")
	writeFile(t, sidecarPath, `<apex:page/>`)
	writeFile(t, sidecarPath+"-meta.xml", `<ApexPage><apiVersion>49.0</apiVersion></ApexPage>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Fallback.page"), `<apex:page/>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	if err := ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	versions := make(map[string]string)
	for _, record := range org.Objects["ApexPage"].Records {
		versions[record.Fields["Name"].String] = record.Fields["ApiVersion"].Decimal
	}
	for name, want := range map[string]string{"Sidecar": "49.0", "Fallback": "48.0"} {
		if got := versions[name]; got != want {
			t.Errorf("%s API version = %q, want %s", name, got, want)
		}
	}
}

func TestPackageLabelRequiresOwner(t *testing.T) {
	for _, label := range []storage.LabelMetadata{
		{Namespace: "lib", Name: "Greeting", Value: "Hello"},
		{Name: "lib__Greeting", Value: "Hello"},
	} {
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{label}}
		for _, owner := range []string{"", "own"} {
			for _, prefix := range []string{"", "c", "other"} {
				if got, status := ResolveLabel(registry, owner, prefix, "Greeting"); status != LabelLookupMissing {
					t.Errorf("owner %q prefix %q got %q (%s)", owner, prefix, got, status)
				}
			}
			if got, status := ResolveLabel(registry, owner, "LIB", "Greeting"); status != LabelLookupResolved || got != "Hello" {
				t.Errorf("package got %q (%s)", got, status)
			}
		}
	}
}
