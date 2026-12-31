package apextest

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

// projectReaderFixture holds one file of every kind that a project lists.
var projectReaderFixture = map[string]string{
	"applications/Kind.app-meta.xml":                          `<CustomApplication><label>Kind</label><uiType>Lightning</uiType></CustomApplication>`,
	"approvalProcesses/Account.Kind.approvalProcess-meta.xml": `<ApprovalProcess><active>false</active><label>Kind</label></ApprovalProcess>`,
	"assignmentRules/Case.assignmentRules-meta.xml":           `<AssignmentRules/>`,
	"aura/Kind/Kind.cmp":                                      `<aura:component/>`,
	"autoResponseRules/Case.autoResponseRules-meta.xml":       `<AutoResponseRules/>`,
	"cachePartitions/Kind.cachePartition-meta.xml":            `<PlatformCachePartition><isDefaultPartition>false</isDefaultPartition><masterLabel>Kind</masterLabel></PlatformCachePartition>`,
	"classes/StageMail.cls":                                   statusValueSetEmailClass,
	"classes/Kind.cls":                                        `public class Kind {}`,
	"classes/Kind.cls-meta.xml":                               `<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`,
	"components/Kind.component":                               `<apex:component/>`,
	"contentassets/Kind.asset":                                `kind`,
	"contentassets/Kind.asset-meta.xml":                       `<ContentAsset><masterLabel>Kind</masterLabel></ContentAsset>`,
	"customMetadata/Kind.One.md-meta.xml":                     `<CustomMetadata><label>One</label></CustomMetadata>`,
	"customPermissions/Kind.customPermission-meta.xml":        `<CustomPermission><label>Kind</label></CustomPermission>`,
	"dashboards/Kind/Kind.dashboard":                          `<Dashboard><title>Kind</title></Dashboard>`,
	"datacategorygroups/Kind.datacategorygroup-meta.xml":      `<DataCategoryGroup><active>true</active><label>Kind</label><dataCategory><name>All</name><label>All</label></dataCategory></DataCategoryGroup>`,
	"duplicateRules/Account.Kind.duplicateRule-meta.xml":      `<DuplicateRule><isActive>false</isActive><masterLabel>Kind</masterLabel></DuplicateRule>`,
	"dw/Kind.dwl":                                                                     "%dw 2.0\n---\n1",
	"dw/Kind.dwl-meta.xml":                                                            `<DataWeaveResource><apiVersion>62.0</apiVersion></DataWeaveResource>`,
	"email/Kind.emailFolder-meta.xml":                                                 `<EmailFolder><name>Kind</name></EmailFolder>`,
	"email/Kind/Kind.email":                                                           `kind`,
	"email/Kind/Kind.email-meta.xml":                                                  `<EmailTemplate><available>true</available><name>Kind</name><subject>Kind</subject><type>text</type></EmailTemplate>`,
	"emailservices/StageMail.xml":                                                     statusValueSetEmailService,
	"experiences/Kind.site-meta.xml":                                                  `<ExperienceBundle><label>Kind</label><type>Site</type></ExperienceBundle>`,
	"featureParameters/Kind.featureParameterBoolean-meta.xml":                         `<FeatureParameterBoolean><dataflowDirection>LmoToSubscriber</dataflowDirection><masterLabel>Kind</masterLabel><value>true</value></FeatureParameterBoolean>`,
	"flexipages/Kind.flexipage-meta.xml":                                              `<FlexiPage><masterLabel>Kind</masterLabel><type>AppPage</type></FlexiPage>`,
	"flows/Kind.flow-meta.xml":                                                        `<Flow><apiVersion>62.0</apiVersion><label>Kind</label><processType>AutoLaunchedFlow</processType><status>Active</status></Flow>`,
	"globalValueSets/Kind.globalValueSet-meta.xml":                                    `<GlobalValueSet><masterLabel>Kind</masterLabel></GlobalValueSet>`,
	"groups/Kind.group-meta.xml":                                                      `<Group><name>Kind</name></Group>`,
	"labels/CustomLabels.labels-meta.xml":                                             `<CustomLabels/>`,
	"layouts/Account-Kind.layout-meta.xml":                                            `<Layout/>`,
	"lwc/kind/kind.css":                                                               ` `,
	"lwc/kind/kind.html":                                                              `<template></template>`,
	"lwc/kind/kind.js":                                                                `export default 1;`,
	"lwc/kind/kind.js-meta.xml":                                                       `<LightningComponentBundle><apiVersion>62.0</apiVersion></LightningComponentBundle>`,
	"matchingRules/Account.matchingRule-meta.xml":                                     `<MatchingRules/>`,
	"messageChannels/Kind.messageChannel-meta.xml":                                    `<LightningMessageChannel><masterLabel>Kind</masterLabel><isExposed>true</isExposed></LightningMessageChannel>`,
	"mutingpermissionsets/Kind.mutingpermissionset-meta.xml":                          `<MutingPermissionSet><label>Kind</label></MutingPermissionSet>`,
	"namedCredentials/Kind.namedCredential-meta.xml":                                  `<NamedCredential><label>Kind</label><endpoint>https://example.com</endpoint></NamedCredential>`,
	"networks/Kind.network-meta.xml":                                                  `<Network><status>Live</status></Network>`,
	"objects/Account/compactLayouts/Kind.compactLayout-meta.xml":                      `<CompactLayout><fullName>Kind</fullName><fields>Name</fields><label>Kind</label></CompactLayout>`,
	"objects/Account/fields/Kind__c.field-meta.xml":                                   `<CustomField><fullName>Kind__c</fullName><label>Kind</label><type>Checkbox</type><defaultValue>false</defaultValue></CustomField>`,
	"objects/Account/fieldSets/Kind.fieldSet-meta.xml":                                `<FieldSet><fullName>Kind</fullName><label>Kind</label></FieldSet>`,
	"objects/Account/listViews/Kind.listView-meta.xml":                                `<ListView><fullName>Kind</fullName><filterScope>Everything</filterScope><label>Kind</label></ListView>`,
	"objects/Account/recordTypes/Kind.recordType-meta.xml":                            `<RecordType><fullName>Kind</fullName><active>true</active><label>Kind</label></RecordType>`,
	"objects/Account/validationRules/Kind.validationRule-meta.xml":                    `<ValidationRule><fullName>Kind</fullName><active>false</active><errorConditionFormula>false</errorConditionFormula><errorMessage>Kind</errorMessage></ValidationRule>`,
	"objects/Account/webLinks/Kind.webLink-meta.xml":                                  `<WebLink><fullName>Kind</fullName><masterLabel>Kind</masterLabel></WebLink>`,
	"objects/Kind__mdt/Kind__mdt.object-meta.xml":                                     `<CustomObject><label>Kind</label><pluralLabel>Kinds</pluralLabel></CustomObject>`,
	"pages/Kind.page":                                                                 `<apex:page/>`,
	"pages/Kind.page-meta.xml":                                                        `<ApexPage><apiVersion>62.0</apiVersion><label>Kind</label></ApexPage>`,
	"paymentGatewayProviders/Kind.paymentGatewayProvider-meta.xml":                    `<PaymentGatewayProvider><apexAdapter>Kind</apexAdapter><masterLabel>Kind</masterLabel></PaymentGatewayProvider>`,
	"permissionsetassignments/Kind.permissionsetassignment-meta.xml":                  `<PermissionSetAssignment/>`,
	"permissionsetgroups/Kind.permissionsetgroup-meta.xml":                            `<PermissionSetGroup><label>Kind</label></PermissionSetGroup>`,
	"permissionsets/Kind.permissionset-meta.xml":                                      `<PermissionSet><label>Kind</label></PermissionSet>`,
	"platformEventChannelMembers/Kind.platformEventChannelMember-meta.xml":            `<PlatformEventChannelMember><eventChannel>ChangeEvents</eventChannel><selectedEntity>AccountChangeEvent</selectedEntity></PlatformEventChannelMember>`,
	"profiles/Admin.profile-meta.xml":                                                 `<Profile/>`,
	"queues/Kind.queue-meta.xml":                                                      `<Queue><name>Kind</name></Queue>`,
	"quickActions/Account.Kind.quickAction-meta.xml":                                  `<QuickAction><label>Kind</label><type>Create</type><targetObject>Contact</targetObject><targetParentField>AccountId</targetParentField></QuickAction>`,
	"remoteSiteSettings/Kind.remoteSite-meta.xml":                                     `<RemoteSiteSetting><isActive>true</isActive><url>https://example.com</url></RemoteSiteSetting>`,
	"reports/Kind/Kind.report":                                                        `<Report><name>Kind</name></Report>`,
	"roles/Kind.role-meta.xml":                                                        `<Role><name>Kind</name></Role>`,
	"settings/BusinessHours.settings-meta.xml":                                        `<BusinessHoursSettings/>`,
	"settings/Sharing.settings-meta.xml":                                              `<SharingSettings/>`,
	"sharingRules/Account.sharingRules-meta.xml":                                      `<SharingRules/>`,
	"sharingSets/Kind.sharingSet-meta.xml":                                            `<SharingSet><name>Kind</name></SharingSet>`,
	"sites/Kind.site-meta.xml":                                                        `<CustomSite><active>true</active><masterLabel>Kind</masterLabel><siteType>Visualforce</siteType><urlPathPrefix>kind</urlPathPrefix></CustomSite>`,
	"slackapps/Kind.slackapp":                                                         `kind`,
	"slackapps/Kind.slackapp-meta.xml":                                                `<SlackApp/>`,
	"viewdefinitions/Kind.view":                                                       `kind`,
	"viewdefinitions/Kind.view-meta.xml":                                              `<ViewDefinition/>`,
	"standardValueSets/CaseStatus.standardValueSet-meta.xml":                          `<StandardValueSet/>`,
	"standardValueSets/LeadSource.standardValueSet-meta.xml":                          `<StandardValueSet/>`,
	"standardValueSets/OpportunityStage.standardValueSet-meta.xml":                    `<StandardValueSet/>`,
	"standardValueSets/TaskStatus.standardValueSet-meta.xml":                          `<StandardValueSet/>`,
	"standardValueSetTranslations/CaseStatus-de.standardValueSetTranslation-meta.xml": `<StandardValueSetTranslation/>`,
	"staticresources/Kind.resource":                                                   `kind`,
	"staticresources/Kind.resource-meta.xml":                                          `<StaticResource><contentType>text/plain</contentType></StaticResource>`,
	"tabs/Kind.tab-meta.xml":                                                          `<CustomTab><label>Kind</label><page>Kind</page></CustomTab>`,
	"translations/de.translation-meta.xml":                                            `<Translations/>`,
	"workflows/Account.workflow-meta.xml":                                             `<Workflow/>`,
}

// readersOutsideTheKey are the kinds that the org build reads from disk although the
// captured files do not hold them. v0.5.5 read all of them so. The index brings the schema
// kinds into the runtime key, and the cache on disk lists every file in its manifest. Do
// not add a kind here: capture it in captureProjectRuntimeMetadata.
var readersOutsideTheKey = []string{
	// The schema.
	"CustomMetadataFiles", "FieldFiles", "FieldSetFiles", "GlobalValueSetFiles", "ObjectFiles", "RecordTypeFiles", "ValidationRuleFiles",
	// Not in the key.
	"CachePartitionFiles", "ContentAssetFiles", "ContentAssetMetas", "CustomPermissionFiles", "DataCategoryGroupFiles",
	"DataWeaveFiles", "DataWeaveMetas", "GroupFiles", "MessageChannelFiles", "QueueFiles", "RemoteSiteFiles",
	"RoleFiles", "StaticResourceFiles", "StaticResourceMetas", "TabFiles", "WorkflowFiles",
}

// A reader of project files that is added to the org build must have its files in the
// captured generation, which is also the identity of the runtime caches.
func TestEveryProjectReaderIsCaptured(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for path, body := range projectReaderFixture {
		writeFile(t, filepath.Join(root, "force-app/main/default", path), body)
	}
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	kinds := make(map[string]string)
	fields := reflect.ValueOf(loaded)
	for i := range fields.NumField() {
		name := fields.Type().Field(i).Name
		files, ok := fields.Field(i).Interface, strings.HasSuffix(name, "Files") || strings.HasSuffix(name, "Metas")
		if !ok || !fields.Type().Field(i).IsExported() {
			continue
		}
		paths, ok := files().([]string)
		if ok && len(paths) == 0 {
			t.Errorf("projectReaderFixture has no file for project.%s", name)
		}
		for _, path := range paths {
			kinds[path] = name
		}
	}
	// A project with pages holds more files in its key. Most projects have none.
	loaded.VisualforcePageFiles = nil
	index := loadTestIndex(t, root)
	captured := newSourceCache()
	captured.seedProjectSnapshot(&loaded)
	generation := runtimeMetadataGeneration{inputs: map[string]typesys.ApexMetadataInput{}}
	if err := captured.captureProjectRuntimeMetadata(index, &generation); err != nil {
		t.Fatal(err)
	}
	if _, err := orgFromIndexWithError(index, captured); err != nil {
		t.Errorf("org from the captured files: %v", err)
	}
	// Without a captured generation every reader goes to the view.
	view := inputview.New()
	watched := loaded.WithInputs(view)
	live := newSourceCache()
	live.seedProjectSnapshot(&watched)
	if _, err := orgFromIndexWithError(index, live); err != nil {
		t.Fatal(err)
	}
	outside := make(map[string]bool)
	for _, path := range view.Files() {
		kind, listed := kinds[path]
		if listed && !generation.inputs[path].Present && kind != "ApexFiles" {
			outside[kind] = true
		}
	}
	for kind := range outside {
		if !slices.Contains(readersOutsideTheKey, kind) {
			t.Errorf("the org build reads project.%s, which captureProjectRuntimeMetadata does not capture", kind)
		}
	}
	for _, kind := range readersOutsideTheKey {
		if !outside[kind] {
			t.Errorf("project.%s is captured or not read now; remove it from readersOutsideTheKey", kind)
		}
	}
}
