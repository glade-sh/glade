package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/lwcshell"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestLWCShellRootRendersHomeWithFormalTabsAndBuilderLink(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Glade LWC Shell",
		"data-glade-shell=\"workbench\"",
		"data-glade-workbench-home",
		"data-glade-home-tab",
		"data-glade-builder-link",
		"href=\"/lwc/builder\"",
		"Tabs",
		"LWC Probe",
		"/lwc/preview/tab/Lwc_Probe",
		"/lwc/preview/app/Sales_Dashboard",
		"/lwc/preview/component/c/contextProbe",
		"data-glade-context-panel",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{
		"data-glade-builder-active=\"true\"",
		"data-glade-workbench-builder",
	} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("home should not render builder chrome %q in:\n%s", unwanted, body)
		}
	}
	if !strings.Contains(body, `"routes":[`) || !strings.Contains(body, `"url":"/lwc/preview/tab/Lwc_Probe"`) {
		t.Fatalf("workbench model missing route catalog in:\n%s", body)
	}
}

func TestLWCShellBuilderRouteRendersBuilderNavigationLayoutAndSampleRecord(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.OrgState{}
	storage.EnsureStandardObject(&org, "Account")
	account := org.Objects["Account"]
	account.Records = map[storage.ID]storage.Record{
		"001LOCALACCT001": {ID: "001LOCALACCT001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Seeded Account")}},
	}
	org.Objects["Account"] = account
	handler := newLightningTestServer(t, &org, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/builder", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Glade LWC Shell",
		"data-glade-shell=\"workbench\"",
		"data-glade-builder-active=\"true\"",
		"data-glade-home-link",
		"href=\"/lwc\"",
		"data-glade-builder-link",
		"data-glade-workbench-builder",
		"glade-app-builder-shell",
		"class=\"glade-builder-app-header\"",
		"class=\"glade-builder-commandbar\"",
		"data-glade-layout-picker",
		"data-glade-page-layout",
		"data-glade-drag-component=\"c:contextProbe\"",
		"draggable=\"true\"",
		"glade-builder-palette",
		"class=\"glade-builder-canvas-shell\"",
		"class=\"glade-builder-properties\"",
		"class=\"glade-route-menu\"",
		"data-glade-component-catalog",
		"data-glade-catalog-count",
		"data-glade-page-canvas",
		"data-glade-region-drop=\"main\"",
		"data-glade-add-component=\"c:contextProbe\"",
		"value=\"001LOCALACCT001\"",
		"class=\"glade-shell-button\"",
		"/lwc/preview/record/Account/",
		"/lwc/preview/app/Sales_Dashboard",
		"/lwc/preview/home/Custom_Home",
		"/lwc/preview/tab/Lwc_Probe",
		"data-glade-route-link",
		"data-glade-context-panel",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{
		`class="glade-builder-help"`,
		`>Analyze</button>`,
		`>Activation</button>`,
		`>Save</button>`,
		`>Cut</button>`,
		`>Copy</button>`,
		`>Paste</button>`,
		`disabled>Fields</button>`,
	} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("builder should not render inert chrome %q in:\n%s", unwanted, body)
		}
	}
	if !strings.Contains(body, `"components":[`) || !strings.Contains(body, `"qualifiedName":"c:contextProbe"`) {
		t.Fatalf("workbench model missing component catalog in:\n%s", body)
	}
	if !strings.Contains(body, `"sampleRecordId":"001LOCALACCT001"`) {
		t.Fatalf("workbench model missing seeded sample record in:\n%s", body)
	}
	if !strings.Contains(body, `"target":"lightning__AppPage"`) || !strings.Contains(body, `"target":"lightning__RecordPage"`) {
		t.Fatalf("workbench model missing target support in:\n%s", body)
	}
}

func TestRenderLWCBuilderUsesSingleCanvasViewportControls(t *testing.T) {
	p := project.Project{
		Root:         "/tmp/project",
		LWCMetaFiles: []string{},
	}
	body := renderLWCShellDocument(p, lwcbrowser.PageConfig{}, lwcshell.ShellPage{}, "/lwc/builder", "001000000000001AAA")

	for _, want := range []string{
		`data-glade-workbench-builder`,
		`data-glade-form-factor-option="Large"`,
		`data-glade-form-factor-option="Medium"`,
		`data-glade-form-factor-option="Small"`,
		`data-glade-preview-canvas`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("builder shell missing %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, `data-glade-mobile-sidecar`) || strings.Contains(body, `glade-mobile-frame`) {
		t.Fatalf("builder must not reserve permanent side-by-side mobile preview space:\n%s", body)
	}
}

func TestLWCShellTabRouteIncludesPreviewRouteCatalog(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/Lwc_Probe", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"data-glade-builder-link",
		"href=\"/lwc\"",
		"data-glade-region=\"main\"",
		"data-glade-route",
		"class=\"glade-route-menu\"",
		"data-glade-route-link",
		"href=\"/lwc/preview/component/c/contextProbe\"",
		"href=\"/lwc/preview/tab/Lwc_Probe\"",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{
		"class=\"glade-route-picker\"",
		"glade-app-builder-shell",
		"data-glade-builder-active=\"true\"",
	} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("tab route should not include %q in:\n%s", unwanted, body)
		}
	}
}

func TestServerRootRendersLWCHomeWhenProjectHasLWCs(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Glade LWC Shell",
		"data-glade-workbench-home",
		"data-glade-home-tab",
		"data-glade-builder-link",
		"href=\"/lwc/builder\"",
		"/lwc/preview/tab/Lwc_Probe",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{
		"data-glade-builder-active=\"true\"",
		"glade-app-builder-shell",
		"data-glade-workbench-builder",
	} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("root home should not render builder chrome %q in:\n%s", unwanted, body)
		}
	}
}

func TestLWCShellRendersApplicationNavAndConsoleMode(t *testing.T) {
	root := t.TempDir()
	writeUtilityProbeBundle(t, root)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/applications/Support_Console.app-meta.xml", `<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Support Console</label>
	  <navType>Console</navType>
	  <tabs>standard-Case</tabs>
	  <tabs>Lwc_Probe</tabs>
	</CustomApplication>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Support_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <masterLabel>Support Page</masterLabel>
	  <type>AppPage</type>
	  <flexiPageRegions><name>main</name></flexiPageRegions>
	</FlexiPage>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Support_Utility.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <masterLabel>Support Utility</masterLabel>
	  <type>UtilityBar</type>
	  <flexiPageRegions>
	    <name>utilityItems</name>
	    <type>Region</type>
	    <itemInstances>
	      <componentInstance>
	        <componentName>c:utilityProbe</componentName>
	        <identifier>utilityProbe</identifier>
	      </componentInstance>
	    </itemInstances>
	  </flexiPageRegions>
	</FlexiPage>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/Lwc_Probe.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>LWC Probe</label>
	  <lwcComponent>c:contextProbe</lwcComponent>
	</CustomTab>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from "lwc"; export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>Context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets>
	    <target>lightning__Tab</target>
	  </targets>
	</LightningComponentBundle>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/app/Support_Page?app=Support_Console", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`data-glade-app-mode="console"`,
		`class="glade-console-rail"`,
		`Support Console`,
		`standard-Case`,
		`Lwc_Probe`,
		`class="glade-utility-dock"`,
		`data-glade-utility-bar`,
		`data-glade-utility-item="Support_Utility"`,
		`"utilities":[`,
		`GLADELWC072`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	if count := strings.Count(body, "GLADELWC072:"); count != 1 {
		t.Fatalf("visible GLADELWC072 count = %d in:\n%s", count, body)
	}
}

func TestLWCShellResolvesUtilityBarRouteAndRendersChrome(t *testing.T) {
	root := t.TempDir()
	writeUtilityProbeBundle(t, root)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Support_Utility.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <masterLabel>Support Utility</masterLabel>
	  <type>UtilityBar</type>
	  <flexiPageRegions>
	    <name>utilityItems</name>
	    <type>Region</type>
	    <itemInstances>
	      <componentInstance>
	        <componentName>c:utilityProbe</componentName>
	        <identifier>utilityProbe</identifier>
	      </componentInstance>
	    </itemInstances>
	  </flexiPageRegions>
	</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/utility/Support_Utility", nil), []string{"utility", "Support_Utility"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetUtilityBar || len(shell.Context.Workspace.Utilities) != 1 {
		t.Fatalf("context = %#v", shell.Context)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	for _, want := range []string{
		`class="glade-utility-dock"`,
		`data-glade-utility-bar`,
		`data-glade-utility-item="utilityProbe"`,
		`"utilities":[`,
		`c:utilityProbe`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestLightningRuntimeServesShellAndSLDSAssets(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", root)
	handler := New(&storage.OrgState{})
	cases := []struct {
		path string
		want string
	}{
		{path: "/lightning/runtime/shell/app.js", want: "bootGladeShell"},
		{path: "/lightning/runtime/shell/community-host.js", want: "applyCommunityHost"},
		{path: "/lightning/runtime/shell/workbench-lab.js", want: "bootComponentLab"},
		{path: "/lightning/runtime/shell/workspace-service.js", want: "configureWorkspace"},
		{path: "/lightning/runtime/shell/emp-service.js", want: "__gladePublish"},
		{path: "/lightning/runtime/shell/flow-service.js", want: "readFlowContext"},
		{path: "/lightning/runtime/shell/community-service.js", want: "readManagedContent"},
		{path: "/lightning/runtime/shims/community.js", want: "readCommunityValue"},
		{path: "/lightning/runtime/shims/site.js", want: "readSiteId"},
		{path: "/lightning/runtime/shims/user-permission.js", want: "readUserPermission"},
		{path: "/lightning/runtime/shims/user-permission.js", want: "readCustomPermission"},
		{path: "/lightning/runtime/shell/glade-shell.css", want: ".glade-shell"},
		{path: "/lightning/runtime/slds/slds-loader.js", want: "loadSLDS"},
		{path: "/lightning/runtime/slds/glade-slds.css", want: "slds2.cosmos.css"},
		{path: "/lightning/runtime/slds/design-system-2/dist/css/bundled/slds2.cosmos.css", want: "@layer"},
		{path: "/lightning/runtime/slds/design-system/assets/styles/salesforce-lightning-design-system.min.css", want: ".slds-button"},
		{path: "/lightning/runtime/slds/design-system-2/dist/public/profile_avatar_96.png", want: ""},
		{path: "/assets/icons/utility-sprite/svg/symbols.svg", want: `id="animal_and_nature"`},
		{path: "/lightning/runtime/lightning/source/badge/badge.js", want: "class LightningBadge"},
		{path: "/lightning/runtime/lightning/source/badge/badge.html.js", want: "api_dynamic_text"},
		{path: "/lightning/runtime/lightning/graphql.js", want: "export function gql"},
		{path: "/lightning/runtime/lightning/uiAppsApi.js", want: "export function getNavItems"},
		{path: "/lightning/runtime/lightning/recordPicker.js", want: "__gladeRecordPickerSearch"},
		{path: "/lightning/runtime/experience/blockBuilderApi.js", want: "export function getCurrentSelectedBlock"},
		{path: "/lightning/shims/core/apex.js", want: "refreshApex"},
		{path: "/lightning/shims/apexContinuation/GladeLwcOracleController.ping", want: "GladeLwcOracleController.ping"},
		{path: "/lightning/shims/lightning/actions.js", want: "CloseActionScreenEvent"},
		{path: "/lightning/shims/lightning/empApi.js", want: "subscribe"},
		{path: "/lightning/shims/lightning/flowSupport.js", want: "FlowAttributeChangeEvent"},
		{path: "/lightning/shims/lightning/refresh.js", want: "registerRefreshHandler"},
		{path: "/lightning/shims/lightning/uiListApi.js", want: "createFetchWireAdapter"},
		{path: "/lightning/shims/lightning/platformWorkspaceApi.js", want: "getFocusedTabInfo"},
		{path: "/lightning/shims/lightning/treeGrid.js", want: "lightning-tree-grid"},
		{path: "/lightning/shims/community/basePath.js", want: `readCommunityValue("basePath", "/s")`},
		{path: "/lightning/shims/community/Id.js", want: `readCommunityValue("networkId", "")`},
		{path: "/lightning/shims/site/Id.js", want: `readSiteId`},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", tc.path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s missing %q in %s", tc.path, tc.want, rec.Body.String())
		}
	}
}

func TestLightningRuntimeServesAllLightningBaseComponentsPackageExposeModules(t *testing.T) {
	handler := New(&storage.OrgState{})
	for _, name := range []string{
		"accordion",
		"accordionSection",
		"alert",
		"analyticsWaveApi",
		"ariaObserver",
		"avatar",
		"badge",
		"barcodeScanner",
		"baseFormattedText",
		"breadcrumb",
		"breadcrumbs",
		"button",
		"buttonGroup",
		"buttonIcon",
		"buttonIconStateful",
		"buttonMenu",
		"buttonStateful",
		"card",
		"carousel",
		"carouselImage",
		"checkboxGroup",
		"cmsDeliveryApi",
		"combobox",
		"configProvider",
		"confirm",
		"conversationToolkitApi",
		"context",
		"datatable",
		"datatableKeyboardMixins",
		"dialog",
		"dualListbox",
		"dynamicIcon",
		"f6Controller",
		"fileDownload",
		"focusTrap",
		"formattedAddress",
		"formattedDateTime",
		"formattedEmail",
		"formattedLocation",
		"formattedLookup",
		"formattedName",
		"formattedNumber",
		"formattedPhone",
		"formattedRichText",
		"formattedText",
		"formattedTime",
		"formattedUrl",
		"groupedCombobox",
		"helptext",
		"i18nCldrOptions",
		"i18nService",
		"icon",
		"iconSvgTemplates",
		"iconSvgTemplatesAction",
		"iconSvgTemplatesActionRtl",
		"iconSvgTemplatesCustom",
		"iconSvgTemplatesCustomRtl",
		"iconSvgTemplatesDoctype",
		"iconSvgTemplatesDoctypeRtl",
		"iconSvgTemplatesRtl",
		"iconSvgTemplatesStandard",
		"iconSvgTemplatesStandardRtl",
		"iconSvgTemplatesUtility",
		"iconSvgTemplatesUtilityRtl",
		"iconUtils",
		"input",
		"inputAddress",
		"inputLocation",
		"inputName",
		"industriesEducationPublicApi",
		"internalLocalizationService",
		"layout",
		"layoutItem",
		"lookupAddress",
		"mediaUtils",
		"menuDivider",
		"menuItem",
		"menuSubheader",
		"messageDispatcher",
		"modal",
		"modalBody",
		"modalFooter",
		"modalHeader",
		"mobileCapabilities",
		"multiColumnSortingModal",
		"navigation",
		"overlay",
		"overlayManager",
		"picklist",
		"pill",
		"pillContainer",
		"popup",
		"primitiveFigure",
		"progressBar",
		"progressIndicator",
		"progressRing",
		"progressStep",
		"prompt",
		"purifyLib",
		"radioGroup",
		"relativeDateTime",
		"routingService",
		"select",
		"serviceCloudVoiceToolkitApi",
		"serviceKnowledgeApi",
		"showToastEvent",
		"slider",
		"spinner",
		"stackedTab",
		"stackedTabset",
		"tab",
		"tabset",
		"textarea",
		"tile",
		"toast",
		"toastContainer",
		"tree",
		"treeGrid",
		"utils",
		"verticalNavigation",
		"verticalNavigationItem",
		"verticalNavigationItemBadge",
		"verticalNavigationItemIcon",
		"verticalNavigationOverflow",
		"verticalNavigationSection",
	} {
		path := "/lightning/shims/lightning/" + name + ".js"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "export") && !strings.Contains(body, "registerComponent") {
			t.Fatalf("%s returned a non-module body: %s", path, body)
		}
		if strings.Contains(body, "GLADELWC060") {
			t.Fatalf("%s returned unsupported component body: %s", path, body)
		}
	}
}

func TestLightningRuntimeAssetRejectsTraversal(t *testing.T) {
	if _, _, ok := lightningRuntimeAsset("../src/slds", "slds-loader.js"); ok {
		t.Fatalf("runtime asset lookup should reject traversal in asset kind")
	}
	if _, _, ok := lightningRuntimeAsset("slds", "../slds-loader.js"); ok {
		t.Fatalf("runtime asset lookup should reject traversal in asset name")
	}
}

func TestLightningRuntimeCSSKeepsShellControlsOutOfSLDS(t *testing.T) {
	handler := New(&storage.OrgState{})

	shellCSS := lightningRuntimeTestAsset(t, handler, "/lightning/runtime/shell/glade-shell.css")
	for _, selector := range []string{
		".glade-builder-toolbar button",
		".glade-component-actions button",
		".glade-draft-component button",
		".glade-draft-component header",
		".glade-draft-component strong",
		".glade-draft-component code",
		".glade-page-canvas h2",
	} {
		if strings.Contains(shellCSS, selector) {
			t.Fatalf("shell CSS should not target nested component markup with %q:\n%s", selector, shellCSS)
		}
	}
	if !strings.Contains(shellCSS, ".glade-shell-button") {
		t.Fatalf("shell CSS missing dedicated shell button class:\n%s", shellCSS)
	}
	builderJS := lightningRuntimeTestAsset(t, handler, "/lightning/runtime/shell/workbench-builder.js")
	if !strings.Contains(builderJS, "glade-shell-button") {
		t.Fatalf("shell builder JS missing dedicated shell button class:\n%s", builderJS)
	}

	sldsCSS := lightningRuntimeTestAsset(t, handler, "/lightning/runtime/slds/design-system-2/dist/css/bundled/slds2.cosmos.css")
	for _, want := range []string{
		"@layer",
		".slds-button",
		".slds-badge",
		".slds-theme_success",
		".slds-theme_error",
	} {
		if !strings.Contains(sldsCSS, want) {
			t.Fatalf("SLDS 2 CSS missing %q:\n%s", want, sldsCSS)
		}
	}
	slds1CSS := lightningRuntimeTestAsset(t, handler, "/lightning/runtime/slds/design-system/assets/styles/salesforce-lightning-design-system.min.css")
	if !strings.Contains(slds1CSS, ".slds-badge") || !strings.Contains(slds1CSS, ".slds-button") {
		t.Fatalf("SLDS 1 CSS missing expected selectors")
	}
}

func lightningRuntimeTestAsset(t *testing.T, handler http.Handler, path string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestLightningRuntimePrefersRepoAssetsForSourceCheckout(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", "")
	t.Setenv("GLADE_ROOT", root)
	dirs := lightningRuntimeAssetDirs("shell")
	if len(dirs) == 0 {
		t.Fatal("no shell runtime asset dirs")
	}
	want := filepath.Join(root, "lwcruntime", "src", "shell")
	if dirs[0] != want {
		t.Fatalf("first shell runtime asset dir = %q, want %q; dirs=%#v", dirs[0], want, dirs)
	}
}

func TestL11ShellNavigationUsesOrgMetadata(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(filepath.Join(root, "testdata", "local-tests", "lwc-shell"))
	if err != nil {
		t.Fatal(err)
	}
	// Native r_nav_* uses an LWC component tab. The shared Lwc_Probe tab
	// points at a FlexiPage, so retain it and add a separate owned input.
	tabPath := writeLWCShellServerTestFile(t, t.TempDir(), "tabs/L11_Component_Tab.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata"><label>L11 Component Tab</label><lwcComponent>contextProbe</lwcComponent><motif>Custom1: Heart</motif></CustomTab>`)
	p.TabFiles = append(p.TabFiles, tabPath)
	const identity = "0Rb000000000042"
	org := &storage.OrgState{Metadata: storage.MetadataRegistry{Tabs: []storage.TabMetadata{
		{Name: "L11_Component_Tab", NavigationIdentity: identity},
	}}}
	handler := newLightningTestServer(t, org, SourceMetadata{Project: p})
	for _, endpoint := range []string{"/lwc", "/lwc/preview/tab/L11_Component_Tab", "/lightning/local/context.json?url=/lwc"} {
		t.Run(endpoint, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, endpoint, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
			body := rec.Body.String()
			if strings.HasPrefix(endpoint, "/lwc") {
				_, rest, found := strings.Cut(body, `<script type="application/json" id="glade-lwc-workbench">`)
				if !found {
					t.Fatal("missing host workbench JSON")
				}
				body, _, _ = strings.Cut(rest, "</script>")
			}
			var got struct {
				Routes []lwcshell.ShellRoute `json:"routes"`
			}
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			for _, route := range got.Routes {
				if route.TabName == "L11_Component_Tab" {
					if route.ObjectName != identity || route.ItemType != "TabAura" {
						t.Fatalf("host navigation lost org metadata: %#v", route)
					}
					return
				}
			}
			t.Fatal("missing LWC tab")
		})
	}
}

func TestLightningLocalContextJSONReportsActiveShellState(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	activeRoute := "/lwc/preview/record/Account/001000000000001AAA?app=Sales&formFactor=Large&page=Account_Record_Page&state.c__mode=demo"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lightning/local/context.json?url="+url.QueryEscape(activeRoute), nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		ActiveRoute     string               `json:"activeRoute"`
		PageReference   map[string]any       `json:"pageReference"`
		Context         lwcshell.PageContext `json:"context"`
		Mounts          []lwcShellMount      `json:"mounts"`
		Apps            []map[string]any     `json:"apps"`
		Routes          []map[string]any     `json:"routes"`
		DefaultContext  string               `json:"defaultContext"`
		SelectedContext string               `json:"selectedContext"`
		Contexts        []struct {
			Name        string               `json:"name"`
			SelectedURL string               `json:"selectedUrl"`
			Context     lwcshell.PageContext `json:"context"`
		} `json:"contexts"`
		Services    map[string]string     `json:"services"`
		Diagnostics []lwcshell.Diagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if got.ActiveRoute != activeRoute {
		t.Fatalf("active route = %q", got.ActiveRoute)
	}
	if got.Context.Kind != lwcshell.RenderTargetRecordPage || got.Context.RecordID != "001000000000001AAA" || got.Context.ObjectAPIName != "Account" {
		t.Fatalf("context = %#v", got.Context)
	}
	if got.PageReference["type"] != "standard__recordPage" {
		t.Fatalf("page reference = %#v", got.PageReference)
	}
	if len(got.Mounts) == 0 {
		t.Fatalf("mounts = %#v", got.Mounts)
	}
	if len(got.Routes) == 0 {
		t.Fatalf("routes = %#v", got.Routes)
	}
	if len(got.Apps) == 0 {
		t.Fatalf("apps = %#v", got.Apps)
	}
	if got.DefaultContext != "accountRecord" {
		t.Fatalf("default context = %q", got.DefaultContext)
	}
	if got.SelectedContext != "accountRecord" {
		t.Fatalf("selected context = %q", got.SelectedContext)
	}
	foundRecordPreset := false
	for _, preset := range got.Contexts {
		if preset.Name != "accountRecord" {
			continue
		}
		foundRecordPreset = true
		if preset.SelectedURL != "/lwc/preview/record/Account/001000000000001AAA?app=Sales&formFactor=Large&page=Account_Record_Page&state.c__mode=demo" {
			t.Fatalf("accountRecord selected URL = %q", preset.SelectedURL)
		}
		if preset.Context.Kind != lwcshell.RenderTargetRecordPage || preset.Context.RecordID != "001000000000001AAA" {
			t.Fatalf("accountRecord context = %#v", preset.Context)
		}
	}
	if !foundRecordPreset {
		t.Fatalf("accountRecord preset not found in %#v", got.Contexts)
	}
	for service, want := range map[string]string{
		"apex":                   "supported",
		"apexWire":               "supported",
		"imperativeApex":         "supported",
		"lds":                    "supported",
		"uiRecordApi":            "supported",
		"uiObjectInfoApi":        "supported",
		"uiLayoutApi":            "supported",
		"uiRelatedListApi":       "supported",
		"navigation":             "supported",
		"labels":                 "supported",
		"resources":              "supported",
		"schema":                 "supported",
		"user":                   "supported",
		"i18n":                   "supported",
		"toast":                  "supported",
		"lms":                    "supported",
		"platformResourceLoader": "supported",
		"urlAddressable":         "supported-local",
		"quickActions":           "supported-local",
		"platformWorkspaceApi":   "partial",
		"baseComponents":         "supported-local",
		"slds":                   "supported-local",
		"visualforceHost":        "supported-local",
	} {
		if got.Services[service] != want {
			t.Fatalf("service %s = %q, want %q in %#v", service, got.Services[service], want, got.Services)
		}
	}
}

func TestLWCShellAppRouteFallsBackToApplicationDefaultTab(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/applications/Support_Console.app-meta.xml", `<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Support Console</label>
	  <navType>Console</navType>
	  <tabs>Lwc_Probe</tabs>
	</CustomApplication>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/Lwc_Probe.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>LWC Probe</label>
	  <lwcComponent>c:contextProbe</lwcComponent>
	</CustomTab>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from "lwc"; export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>Context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets>
	    <target>lightning__Tab</target>
	  </targets>
	</LightningComponentBundle>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/app/Support_Console", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`data-glade-app-mode="console"`,
		`Support Console`,
		`Lwc_Probe`,
		`c:contextProbe`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestLWCShellAppRouteFallsBackToFlexiPageDefaultTab(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/app/Lwc_Shell", nil), []string{"app", "Lwc_Shell"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) == 0 {
		t.Fatalf("mounts = %#v shell=%#v diagnostics=%#v", mounts, shell, diagnostics)
	}
	if shell.Context.TabName != "Lwc_Probe" || shell.Context.PageName != "Sales_Dashboard" {
		t.Fatalf("context = %#v", shell.Context)
	}
}

func TestResolveLWCShellRequestServesCommunityPageRouteFromContextPreset(t *testing.T) {
	root := t.TempDir()
	writeCommunityProbeBundle(t, root, "lightningCommunity__Page")
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/themeLayout/themeLayout.js", `import { LightningElement } from 'lwc';
export default class ThemeLayout extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/themeLayout/themeLayout.html", `<template><slot></slot></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/themeLayout/themeLayout.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightningCommunity__Theme_Layout</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
	  "contexts": {
	    "communityAccount": {
	      "target": "communityPage",
	      "component": "c:communityProbe",
	      "page": "Account",
	      "community": {
	        "site": "Partner_Portal",
	        "basePath": "/partners",
	        "siteId": "0DM000000000001",
	        "networkId": "0DB000000000001",
	        "guest": true,
	        "language": "en-US",
	        "routeParams": {"recordId": "001000000000001AAA"},
	        "menus": {
	          "main": [{"label": "Accounts", "target": "Account", "type": "comm__namedPage"}]
	        },
	        "managedContent": {
	          "welcome": {"contentKey": "welcome", "title": "Welcome", "body": "Local content"}
	        }
	      },
	      "pageReference": {
	        "type": "comm__namedPage",
	        "attributes": {"name": "Account"},
	        "state": {"c__view": "summary"}
	      }
	    }
	  }
	}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/community/Partner_Portal/Account", nil), []string{"community", "Partner_Portal", "Account"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetCommunityPage ||
		shell.Context.ComponentName != "c:communityProbe" ||
		shell.Context.PageName != "Account" ||
		shell.Context.Community.Site != "Partner_Portal" ||
		shell.Context.Community.BasePath != "/partners" ||
		!shell.Context.Community.Guest ||
		shell.Context.Community.RouteParams["recordId"] != "001000000000001AAA" ||
		shell.Context.Community.ManagedContent["welcome"].Title != "Welcome" {
		t.Fatalf("context = %#v", shell.Context)
	}
	if shell.ThemeLayout == nil || shell.ThemeLayout.ComponentName != "c:themeLayout" {
		t.Fatalf("theme layout = %#v", shell.ThemeLayout)
	}
	ref := lwcShellPageReference(shell)
	if ref["type"] != "comm__namedPage" {
		t.Fatalf("page reference = %#v", ref)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 2 || mounts[0].Qualified != "c:themeLayout" || mounts[1].Qualified != "c:communityProbe" {
		t.Fatalf("mounts = %#v", mounts)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	for _, want := range []string{
		`data-glade-community-shell`,
		`data-glade-community-site="Partner_Portal"`,
		`data-glade-community-guest="true"`,
		`c:themeLayout`,
		`c:communityProbe`,
		`"basePath":"/partners"`,
		`"routeParams":{"recordId":"001000000000001AAA"}`,
		`data-glade-community-menu`,
		`Welcome`,
		`"type":"comm__namedPage"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestResolveLWCShellRequestServesFlowScreenContext(t *testing.T) {
	root := t.TempDir()
	writeFlowProbeBundle(t, root)
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
	  "contexts": {
	    "membershipFlow": {
	      "target": "flowScreen",
	      "component": "c:flowProbe",
	      "flow": {
	        "apiName": "Membership_Flow",
	        "inputVariables": {"recordId": "001000000000001AAA"},
	        "availableActions": ["NEXT", "FINISH"]
	      }
	    }
	  }
	}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, diagnostics, err := handler.resolveLWCShellRoute("/lwc/preview/flow/Membership_Flow")
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetFlowScreen ||
		shell.Context.Flow.APIName != "Membership_Flow" ||
		shell.Context.Flow.InputVariables["recordId"] != "001000000000001AAA" {
		t.Fatalf("context = %#v", shell.Context)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	for _, want := range []string{
		`"apiName":"Membership_Flow"`,
		`data-glade-flow-events`,
		`c:flowProbe`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestLightningLocalContextJSONReportsCommunityContextAndDiagnostics(t *testing.T) {
	root := t.TempDir()
	writeCommunityProbeBundle(t, root, "lightningCommunity__Page")
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
	  "contexts": {
	    "communityAccount": {
	      "target": "communityPage",
	      "component": "c:communityProbe",
	      "page": "Account",
	      "community": {"site": "Partner_Portal", "guest": true}
	    }
	  }
	}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	activeRoute := "/lwc/preview/community/Partner_Portal/Account"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lightning/local/context.json?url="+url.QueryEscape(activeRoute), nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		PageReference map[string]any        `json:"pageReference"`
		Context       lwcshell.PageContext  `json:"context"`
		Mounts        []lwcShellMount       `json:"mounts"`
		Services      map[string]string     `json:"services"`
		Diagnostics   []lwcshell.Diagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if got.Context.Kind != lwcshell.RenderTargetCommunityPage ||
		got.Context.Community.Site != "Partner_Portal" ||
		got.Context.Community.BasePath != "/s" ||
		!got.Context.Community.Guest {
		t.Fatalf("context = %#v", got.Context)
	}
	if got.PageReference["type"] != "comm__namedPage" {
		t.Fatalf("page reference = %#v", got.PageReference)
	}
	if len(got.Mounts) != 1 || got.Mounts[0].Attrs["community"] == nil {
		t.Fatalf("mounts = %#v", got.Mounts)
	}
	if got.Services["community"] != "supported-local" {
		t.Fatalf("services = %#v", got.Services)
	}
	foundMissingIDs := false
	for _, diag := range got.Diagnostics {
		if diag.Code == "GLADELWC102" {
			foundMissingIDs = true
		}
	}
	if !foundMissingIDs {
		t.Fatalf("diagnostics = %#v", got.Diagnostics)
	}
}

func TestResolveLWCShellRequestServesDirectCommunityComponentRoute(t *testing.T) {
	root := t.TempDir()
	writeCommunityProbeBundle(t, root, "lightningCommunity__Default")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/community/Partner_Portal/cmp/c/communityProbe", nil), []string{"community", "Partner_Portal", "cmp", "c", "communityProbe"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetCommunityPage ||
		shell.Context.ComponentName != "c:communityProbe" ||
		shell.Context.Community.Site != "Partner_Portal" ||
		shell.Context.Community.BasePath != "/s" {
		t.Fatalf("context = %#v", shell.Context)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC102" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestReportsUnsupportedExperienceBuilderFeature(t *testing.T) {
	root := t.TempDir()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	_, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/community/Partner_Portal/managed-content/welcome", nil), []string{"community", "Partner_Portal", "managed-content", "welcome"})
	if err == nil {
		t.Fatal("expected unsupported Experience Builder feature error")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC101" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestLightningLocalContextJSONReportsDirectComponentContext(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	activeRoute := "/lwc/preview/component/c/recordProbe?app=Sales&formFactor=Large&objectApiName=Account&recordId=001000000000001AAA"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lightning/local/context.json?url="+url.QueryEscape(activeRoute), nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		Context lwcshell.PageContext `json:"context"`
		Mounts  []lwcShellMount      `json:"mounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if got.Context.Kind != lwcshell.RenderTargetComponent ||
		got.Context.ComponentName != "c:recordProbe" ||
		got.Context.AppName != "Sales" ||
		got.Context.FormFactor != "Large" ||
		got.Context.ObjectAPIName != "Account" ||
		got.Context.RecordID != "001000000000001AAA" {
		t.Fatalf("context = %#v", got.Context)
	}
	if len(got.Mounts) != 1 || got.Mounts[0].Attrs["recordId"] != "001000000000001AAA" || got.Mounts[0].Attrs["objectApiName"] != "Account" {
		t.Fatalf("mounts = %#v", got.Mounts)
	}
}

func TestLightningLocalSearchesObjectsAndRecordsFromOrgState(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	account := org.Objects["Account"]
	account.Records = map[storage.ID]storage.Record{
		"001LOCALACCT001": {
			ID:     "001LOCALACCT001",
			Object: "Account",
			Fields: map[string]storage.Value{
				"Name":     storage.StringValue("Local Preview Account"),
				"Industry": storage.StringValue("Technology"),
			},
		},
	}
	org.Objects["Account"] = account
	storage.EnsureStandardObject(&org, "Contact")
	contact := org.Objects["Contact"]
	contact.Records = map[storage.ID]storage.Record{
		"003LOCALCONT001": {
			ID:     "003LOCALCONT001",
			Object: "Contact",
			Fields: map[string]storage.Value{
				"Name": storage.StringValue("Local Contact"),
			},
		},
	}
	org.Objects["Contact"] = contact
	handler := newLightningTestServer(t, &org, SourceMetadata{})

	objectsRec := httptest.NewRecorder()
	handler.ServeHTTP(objectsRec, httptest.NewRequest(http.MethodGet, "/lightning/local/objects.json?q=acc", nil))
	if objectsRec.Code != http.StatusOK {
		t.Fatalf("objects status = %d body=%s", objectsRec.Code, objectsRec.Body.String())
	}
	var objectsPayload struct {
		Objects []struct {
			APIName     string `json:"apiName"`
			Label       string `json:"label"`
			RecordCount int    `json:"recordCount"`
		} `json:"objects"`
	}
	if err := json.Unmarshal(objectsRec.Body.Bytes(), &objectsPayload); err != nil {
		t.Fatalf("objects JSON: %v\n%s", err, objectsRec.Body.String())
	}
	if len(objectsPayload.Objects) != 1 || objectsPayload.Objects[0].APIName != "Account" || objectsPayload.Objects[0].RecordCount != 1 {
		t.Fatalf("objects = %#v", objectsPayload.Objects)
	}

	recordsRec := httptest.NewRecorder()
	handler.ServeHTTP(recordsRec, httptest.NewRequest(http.MethodGet, "/lightning/local/records.json?object=Account&q=preview", nil))
	if recordsRec.Code != http.StatusOK {
		t.Fatalf("records status = %d body=%s", recordsRec.Code, recordsRec.Body.String())
	}
	var recordsPayload struct {
		ObjectAPIName string `json:"objectApiName"`
		Records       []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"records"`
	}
	if err := json.Unmarshal(recordsRec.Body.Bytes(), &recordsPayload); err != nil {
		t.Fatalf("records JSON: %v\n%s", err, recordsRec.Body.String())
	}
	if recordsPayload.ObjectAPIName != "Account" || len(recordsPayload.Records) != 1 ||
		recordsPayload.Records[0].ID != "001LOCALACCT001" ||
		recordsPayload.Records[0].Title != "Local Preview Account" {
		t.Fatalf("records = %#v", recordsPayload)
	}
}

func TestLightningLocalRunsReportsRecordedDevRuns(t *testing.T) {
	handler := New(&storage.OrgState{})
	handler.RecordDevRun(DevRunEvent{
		ID:           "save-001",
		Status:       "running",
		Label:        "Saved 2 files",
		ChangedFiles: []string{"force-app/main/default/lwc/accountWorkspace/accountWorkspace.js", "force-app/main/default/classes/PreviewWorkflowController.cls"},
		StartedAt:    "2026-06-29T12:00:00Z",
	})
	handler.RecordDevRun(DevRunEvent{
		ID:         "save-001",
		Status:     "success",
		Label:      "Saved 2 files",
		DurationMS: 840,
		Reload:     true,
		FinishedAt: "2026-06-29T12:00:00.840Z",
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lightning/local/runs.json?since=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		LatestSequence int `json:"latestSequence"`
		Runs           []struct {
			Sequence     int      `json:"sequence"`
			ID           string   `json:"id"`
			Status       string   `json:"status"`
			Label        string   `json:"label"`
			ChangedFiles []string `json:"changedFiles"`
			DurationMS   int      `json:"durationMs"`
			Reload       bool     `json:"reload"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("runs JSON: %v\n%s", err, rec.Body.String())
	}
	if payload.LatestSequence != 2 {
		t.Fatalf("latest sequence = %d", payload.LatestSequence)
	}
	if len(payload.Runs) != 1 {
		t.Fatalf("runs = %#v", payload.Runs)
	}
	run := payload.Runs[0]
	if run.Sequence != 2 || run.ID != "save-001" || run.Status != "success" || run.Label != "Saved 2 files" || run.DurationMS != 840 || !run.Reload {
		t.Fatalf("run = %#v", run)
	}
	if len(run.ChangedFiles) != 2 || run.ChangedFiles[0] != "force-app/main/default/lwc/accountWorkspace/accountWorkspace.js" {
		t.Fatalf("changed files = %#v", run.ChangedFiles)
	}
}

func TestLightningLocalRunsCanPollWhileRunsAreRecorded(t *testing.T) {
	handler := New(&storage.OrgState{})
	errs := make(chan string, 40)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			handler.RecordDevRun(DevRunEvent{
				ID:     "save-001",
				Status: "running",
				Label:  "Saved files",
			})
		}()
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lightning/local/runs.json", nil))
			if rec.Code != http.StatusOK {
				errs <- rec.Body.String()
				return
			}
			var payload struct {
				LatestSequence int           `json:"latestSequence"`
				Runs           []DevRunEvent `json:"runs"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				errs <- err.Error()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestRenderLWCShellDocumentUsesWorkbenchConsoleForRecordPage(t *testing.T) {
	body := renderLWCShellDocument(project.Project{}, lwcbrowser.PageConfig{}, lwcshell.ShellPage{
		Context: lwcshell.PageContext{
			Kind:          lwcshell.RenderTargetRecordPage,
			PageName:      "Account_Record_Page",
			ObjectAPIName: "Account",
			RecordID:      "001000000000001AAA",
			AppName:       "Preview_Workspace",
			State:         map[string]string{"c__mode": "record"},
		},
		Regions: []lwcshell.PageRegion{{
			Name: "main",
			Components: []lwcshell.PageComponent{{
				ComponentName: "c:recordProbe",
			}},
		}},
	}, "/lwc/preview/record/Account/001000000000001AAA?page=Account_Record_Page", "001000000000001AAA")

	for _, want := range []string{
		`data-glade-workbench-console`,
		`data-glade-workbench-mode="recordPage"`,
		`data-glade-workbench-sidebar`,
		`data-glade-preview-canvas`,
		`data-glade-context-inspector`,
		`data-glade-debug-dock`,
		`data-glade-debug-tab="console"`,
		`data-glade-debug-tab="apex"`,
		`data-glade-debug-tab="lds"`,
		`data-glade-debug-tab="network"`,
		`data-glade-debug-tab="issues"`,
		`Account_Record_Page`,
		`001000000000001AAA`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("rendered shell missing %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, `data-glade-mobile-preview`) {
		t.Fatalf("mobile preview must not render as a permanent side panel:\n%s", body)
	}
}

func TestRenderLWCShellHTMLMountsDirectComponentWithContext(t *testing.T) {
	html := renderLWCShellHTML(lwcbrowser.PageConfig{}, lwcshell.ShellPage{
		Context: lwcshell.PageContext{
			Kind:          lwcshell.RenderTargetComponent,
			ComponentName: "c:contextProbe",
			RecordID:      "001000000000001AAA",
			ObjectAPIName: "Account",
			FormFactor:    "Large",
			UserPermissions: map[string]bool{
				"ViewSetup": true,
			},
			CustomPermissions: map[string]bool{
				"Glade_Lwc_Oracle": true,
			},
		},
	})

	for _, want := range []string{
		"glade-lightning-config",
		"glade-lwc-context",
		"c:contextProbe",
		`"recordId":"001000000000001AAA"`,
		`"objectApiName":"Account"`,
		`"userPermissions":{"ViewSetup":true}`,
		`"customPermissions":{"Glade_Lwc_Oracle":true}`,
		`"standard__component"`,
		`data-glade-region="main"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRenderLWCShellHTMLMountsFlexiPageRegions(t *testing.T) {
	shell := lwcshell.ShellPage{
		Context: lwcshell.PageContext{
			Kind:          lwcshell.RenderTargetRecordPage,
			PageName:      "Account_Record_Page",
			RecordID:      "001000000000001AAA",
			ObjectAPIName: "Account",
		},
		Regions: []lwcshell.PageRegion{{
			Name: "main",
			Components: []lwcshell.PageComponent{{
				ComponentName: "c:recordProbe",
				Properties:    map[string]string{"title": "From metadata", "recordId": "001000000000999AAA"},
			}},
		}},
	}
	html := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)

	for _, want := range []string{
		`data-glade-region="main"`,
		`c:recordProbe`,
		`"title":"From metadata"`,
		`"recordId":"001000000000001AAA"`,
		`"standard__recordPage"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 || mounts[0].Attrs["recordId"] != "001000000000001AAA" {
		t.Fatalf("mounts = %#v", mounts)
	}
	if mounts[0].Attrs["title"] != "From metadata" {
		t.Fatalf("metadata title missing from mounts = %#v", mounts)
	}
}

func TestResolveLWCShellRequestAppliesMetadataDefaultsAndDiagnostics(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
  <isExposed>true</isExposed>
  <targets><target>lightning__RecordPage</target></targets>
  <targetConfigs>
    <targetConfig targets="lightning__RecordPage">
      <property name="title" type="String" default="Metadata Title"/>
      <objects><object>Account</object></objects>
    </targetConfig>
  </targetConfigs>
</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Account_Record_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
  <sobjectType>Account</sobjectType>
  <type>RecordPage</type>
  <flexiPageRegions>
    <name>main</name>
    <componentInstances>
      <componentName>contextProbe</componentName>
    </componentInstances>
    <componentInstances>
      <componentName>missingProbe</componentName>
    </componentInstances>
  </flexiPageRegions>
</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/record/Account/001000000000001AAA?page=Account_Record_Page", nil), []string{"record", "Account", "001000000000001AAA"})
	if err != nil {
		t.Fatal(err)
	}
	if got := shell.Regions[0].Components[0].Properties["title"]; got != "Metadata Title" {
		t.Fatalf("metadata default title = %q", got)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC005" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestRejectsWrongSupportedObject(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
  <isExposed>true</isExposed>
  <targets><target>lightning__RecordPage</target></targets>
  <targetConfigs>
    <targetConfig targets="lightning__RecordPage">
      <objects><object>Contact</object></objects>
    </targetConfig>
  </targetConfigs>
</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Account_Record_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
  <sobjectType>Account</sobjectType>
  <type>RecordPage</type>
  <flexiPageRegions>
    <name>main</name>
    <componentInstances>
      <componentName>contextProbe</componentName>
    </componentInstances>
  </flexiPageRegions>
</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	_, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/record/Account/001000000000001AAA?page=Account_Record_Page", nil), []string{"record", "Account", "001000000000001AAA"})
	if err == nil {
		t.Fatal("expected supported object error")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC004" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestValidatesDirectComponentRoute(t *testing.T) {
	root := t.TempDir()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	_, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/component/c/missingProbe", nil), []string{"component", "c", "missingProbe"})
	if err == nil {
		t.Fatal("expected missing direct component error")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC005" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestAppliesDirectComponentMetadataDefaults(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__RecordPage</target></targets>
	  <targetConfigs>
	    <targetConfig targets="lightning__RecordPage">
	      <property name="title" type="String" default="Metadata Title"/>
	    </targetConfig>
	  </targetConfigs>
	</LightningComponentBundle>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/component/c/contextProbe", nil), []string{"component", "c", "contextProbe"})
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 {
		t.Fatalf("mounts = %#v", mounts)
	}
	if got := mounts[0].Attrs["title"]; got != "Metadata Title" {
		t.Fatalf("metadata title = %#v", got)
	}
}

func TestResolveLWCShellRequestServesUrlAddressableRoute(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/urlProbe/urlProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__UrlAddressable</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/urlProbe/urlProbe.js", `import { LightningElement } from 'lwc';
export default class UrlProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/urlProbe/urlProbe.html", `<template><p>url</p></template>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/cmp/c/urlProbe?app=Sales&c__name=value", nil), []string{"cmp", "c", "urlProbe"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if shell.Context.ComponentName != "c:urlProbe" || shell.Context.AppName != "Sales" || shell.Context.State["c__name"] != "value" {
		t.Fatalf("context = %#v", shell.Context)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	// NATIVE page reference org.tsv:navProbe60: the CurrentPageReference
	// delivered at /lightning/cmp/c__X names the component
	// `namespace__Component` (url_addressable_navigation rows).
	for _, want := range []string{
		`"componentName":"c__urlProbe"`,
		`"c__name":"value"`,
		`"standard__component"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestResolveLWCShellRequestRejectsInvalidUrlAddressableState(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/urlProbe/urlProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__UrlAddressable</target></targets>
	</LightningComponentBundle>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	_, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/cmp/c/urlProbe?name=value", nil), []string{"cmp", "c", "urlProbe"})
	if err == nil {
		t.Fatalf("resolve error = nil, want invalid URL-addressable state")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC071" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestServesRecordQuickAction(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/quickActions/Account.Update_Status.quickAction-meta.xml", `<QuickAction xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Update Status</label>
	  <type>LightningComponent</type>
	  <targetObject>Account</targetObject>
	  <lightningComponent>c:actionProbe</lightningComponent>
	</QuickAction>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/actionProbe/actionProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__RecordAction</target></targets>
	  <targetConfigs>
	    <targetConfig targets="lightning__RecordAction">
	      <actionType>ScreenAction</actionType>
	    </targetConfig>
	  </targetConfigs>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/actionProbe/actionProbe.js", `import { LightningElement } from 'lwc';
export default class ActionProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/actionProbe/actionProbe.html", `<template><p>action</p></template>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/action/Account/001000000000001AAA/Update_Status", nil), []string{"action", "Account", "001000000000001AAA", "Update_Status"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 {
		t.Fatalf("mounts = %#v", mounts)
	}
	attrs := mounts[0].Attrs
	for key, want := range map[string]any{
		"recordId":      "001000000000001AAA",
		"objectApiName": "Account",
		"actionName":    "Account.Update_Status",
		"actionType":    "ScreenAction",
	} {
		if attrs[key] != want {
			t.Fatalf("attr %s = %#v, want %#v in %#v", key, attrs[key], want, attrs)
		}
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	if !strings.Contains(body, `"standard__quickAction"`) || !strings.Contains(body, `"actionName":"Account.Update_Status"`) {
		t.Fatalf("quick action context missing in:\n%s", body)
	}
}

func TestResolveLWCShellRequestServesFlowAction(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/quickActions/Account.Start_Flow.quickAction-meta.xml", `<QuickAction xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Start Flow</label>
	  <type>LightningComponent</type>
	  <targetObject>Account</targetObject>
	  <actionSubtype>FlowAction</actionSubtype>
	  <lightningComponent>c:flowActionProbe</lightningComponent>
	</QuickAction>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowActionProbe/flowActionProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__FlowAction</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowActionProbe/flowActionProbe.js", `import { LightningElement } from 'lwc';
export default class FlowActionProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowActionProbe/flowActionProbe.html", `<template><p>flow action</p></template>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/action/Account/001000000000001AAA/Start_Flow", nil), []string{"action", "Account", "001000000000001AAA", "Start_Flow"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetFlowAction || shell.Context.ActionType != "FlowAction" {
		t.Fatalf("context = %#v", shell.Context)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 || mounts[0].Qualified != "c:flowActionProbe" {
		t.Fatalf("mounts = %#v", mounts)
	}
	if mounts[0].Attrs["actionType"] != "FlowAction" {
		t.Fatalf("attrs = %#v", mounts[0].Attrs)
	}
}

func TestResolveLWCShellRequestServesGlobalQuickAction(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/quickActions/Global_Status.quickAction-meta.xml", `<QuickAction xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Global Status</label>
	  <type>LightningComponent</type>
	  <lightningComponent>c:actionProbe</lightningComponent>
	</QuickAction>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/actionProbe/actionProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__RecordAction</target></targets>
	  <targetConfigs>
	    <targetConfig targets="lightning__RecordAction">
	      <actionType>Action</actionType>
	    </targetConfig>
	  </targetConfigs>
	</LightningComponentBundle>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/action/global/Global_Status", nil), []string{"action", "global", "Global_Status"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 {
		t.Fatalf("mounts = %#v", mounts)
	}
	if mounts[0].Attrs["actionName"] != "Global_Status" || mounts[0].Attrs["actionType"] != "Action" {
		t.Fatalf("attrs = %#v", mounts[0].Attrs)
	}
}

func TestResolveLWCShellRequestAddsConsoleApproximationDiagnostic(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/applications/Support_Console.app-meta.xml", `<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>Support Console</label>
	  <navType>Console</navType>
	  <tabs>Support_Page</tabs>
	</CustomApplication>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Support_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <type>AppPage</type>
	  <flexiPageRegions><name>main</name></flexiPageRegions>
	</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/app/Support_Page?app=Support_Console", nil), []string{"app", "Support_Page"})
	if err != nil {
		t.Fatalf("resolve error = %v diagnostics=%#v", err, diagnostics)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC072" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	if !strings.Contains(body, "GLADELWC072") {
		t.Fatalf("console diagnostic missing in:\n%s", body)
	}
}

func TestLWCShellDiagnosticsTreatConsoleApproximationAsNonFatal(t *testing.T) {
	if lwcShellDiagnosticsBlockEmptyMounts([]lwcshell.Diagnostic{{Code: "GLADELWC072"}}) {
		t.Fatalf("GLADELWC072 blocked an empty-mount console approximation")
	}
	if !lwcShellDiagnosticsBlockEmptyMounts([]lwcshell.Diagnostic{{Code: "GLADELWC005"}}) {
		t.Fatalf("missing component diagnostic did not block empty mounts")
	}
}

func TestResolveLWCShellRequestKeepsLWCTabPageReference(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__Tab</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/Lwc_Probe.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>LWC Probe</label>
	  <lwcComponent>c:contextProbe</lwcComponent>
	</CustomTab>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/Lwc_Probe", nil), []string{"tab", "Lwc_Probe"})
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetTab || shell.Context.ComponentName != "c:contextProbe" {
		t.Fatalf("context = %#v", shell.Context)
	}
	ref := lwcShellPageReference(shell)
	if ref["type"] != "standard__navItemPage" {
		t.Fatalf("page reference = %#v", ref)
	}
	attrs, ok := ref["attributes"].(map[string]any)
	if !ok || attrs["apiName"] != "Lwc_Probe" {
		t.Fatalf("page reference attrs = %#v", ref["attributes"])
	}
	mounts := lwcShellMounts(shell)
	if len(mounts) != 1 || mounts[0].Qualified != "c:contextProbe" {
		t.Fatalf("mounts = %#v", mounts)
	}
}

func TestResolveLWCShellRequestRejectsLWCTabWithoutTabTarget(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__RecordPage</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from 'lwc';
export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/Lwc_Probe.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>LWC Probe</label>
	  <lwcComponent>c:contextProbe</lwcComponent>
	</CustomTab>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	_, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/Lwc_Probe", nil), []string{"tab", "Lwc_Probe"})
	if err == nil {
		t.Fatal("expected unsupported LWC tab target error")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "GLADELWC005" || !strings.Contains(diagnostics[0].Message, "lightning__Tab") {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestResolveLWCShellRequestRendersFlexiPageTabUsingTargetPageType(t *testing.T) {
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/Lwc_Probe", nil), []string{"tab", "Lwc_Probe"})
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if shell.Context.Kind != lwcshell.RenderTargetTab || shell.Context.TabName != "Lwc_Probe" {
		t.Fatalf("context = %#v", shell.Context)
	}
	if shell.Page.Type != "AppPage" {
		t.Fatalf("page type = %q", shell.Page.Type)
	}
	ref := lwcShellPageReference(shell)
	if ref["type"] != "standard__navItemPage" {
		t.Fatalf("page reference = %#v", ref)
	}
	if mounts := lwcShellMounts(shell); len(mounts) != 2 {
		t.Fatalf("mounts = %#v", mounts)
	}
}

func TestResolveLWCShellRequestUsesHomePageReference(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <isExposed>true</isExposed>
	  <targets><target>lightning__HomePage</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Custom_Home.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <type>HomePage</type>
	  <flexiPageRegions>
	    <name>main</name>
	    <componentInstances>
	      <componentName>contextProbe</componentName>
	    </componentInstances>
	  </flexiPageRegions>
	</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/home/Custom_Home", nil), []string{"home", "Custom_Home"})
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	ref := lwcShellPageReference(shell)
	if ref["type"] != "standard__namedPage" {
		t.Fatalf("page reference = %#v", ref)
	}
	attrs, ok := ref["attributes"].(map[string]any)
	if !ok || attrs["pageName"] != "home" {
		t.Fatalf("page reference attrs = %#v", ref["attributes"])
	}
}

func TestLWCShellUnsupportedCustomTabReturnsDiagnostic(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/External.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
	  <label>External</label>
	  <url>https://example.com</url>
	</CustomTab>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/External", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Fatalf("content-type = %q body=%s", got, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "GLADELWC007") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestLWCShellUnsupportedComponentReturnsDiagnostics(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Account_Record_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
  <sobjectType>Account</sobjectType>
  <type>RecordPage</type>
  <flexiPageRegions>
    <name>main</name>
    <componentInstances>
      <componentName>missingProbe</componentName>
    </componentInstances>
  </flexiPageRegions>
</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/record/Account/001000000000001AAA?page=Account_Record_Page", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "GLADELWC005") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestLWCShellMixedPageDiagnosticsStillRendersValidComponents(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__RecordPage</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from 'lwc';
export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/Account_Record_Page.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <sobjectType>Account</sobjectType>
	  <type>RecordPage</type>
	  <flexiPageRegions>
	    <name>main</name>
	    <componentInstances>
	      <componentName>contextProbe</componentName>
	    </componentInstances>
	    <componentInstances>
	      <componentName>missingProbe</componentName>
	    </componentInstances>
	  </flexiPageRegions>
	</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, source)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/record/Account/001000000000001AAA?page=Account_Record_Page", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{"c:contextProbe", "GLADELWC005", "missingProbe"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestLWCShellKeepsAuraAndPlatformComponentsAsPlaceholders(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"PKG","sourceApiVersion":"65.0"}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__AppPage</target></targets>
	</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from 'lwc';
export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/aura/BusinessEventManager/BusinessEventManager.cmp", `<aura:component/>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/flexipages/BusinessEvents.flexipage-meta.xml", `<FlexiPage xmlns="http://soap.sforce.com/2006/04/metadata">
	  <type>AppPage</type>
	  <flexiPageRegions>
	    <name>main</name>
	    <itemInstances><componentInstance><componentName>BusinessEventManager</componentName></componentInstance></itemInstances>
	    <itemInstances><componentInstance><componentName>flexipage:richText</componentName></componentInstance></itemInstances>
	    <itemInstances><componentInstance><componentName>contextProbe</componentName></componentInstance></itemInstances>
	  </flexiPageRegions>
	</FlexiPage>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, source)

	shell, _, diagnostics, err := handler.resolveLWCShellRequest(httptest.NewRequest(http.MethodGet, "/lwc/preview/app/BusinessEvents", nil), []string{"app", "BusinessEvents"})
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if len(shell.Regions) != 1 || len(shell.Regions[0].Components) != 3 {
		t.Fatalf("regions = %#v", shell.Regions)
	}
	if got := shell.Regions[0].Components[0]; got.Kind != "aura" || !strings.Contains(got.UnsupportedReason, "Aura") {
		t.Fatalf("aura placeholder = %#v", got)
	}
	if got := shell.Regions[0].Components[1]; got.Kind != "platform" || !strings.Contains(got.UnsupportedReason, "Salesforce") {
		t.Fatalf("platform placeholder = %#v", got)
	}
	if got := shell.Regions[0].Components[2]; got.ComponentName != "PKG:contextProbe" || got.Kind != "" {
		t.Fatalf("lwc component = %#v", got)
	}
	if mounts := lwcShellMounts(shell); len(mounts) != 1 || mounts[0].Qualified != "PKG:contextProbe" {
		t.Fatalf("mounts = %#v", mounts)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	for _, want := range []string{"glade-placeholder", "PKG:BusinessEventManager", "flexipage:richText", "PKG:contextProbe"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	if strings.Contains(body, "GLADELWC005") {
		t.Fatalf("placeholder page leaked missing-component diagnostic:\n%s", body)
	}
}

func TestLWCShellPlaceholderOnlyPageRendersEmptyMountList(t *testing.T) {
	shell := lwcshell.ShellPage{
		Context: lwcshell.PageContext{Kind: lwcshell.RenderTargetAppPage, PageName: "BusinessEvents"},
		Regions: []lwcshell.PageRegion{{
			Name: "main",
			Components: []lwcshell.PageComponent{{
				ComponentName:     "PKG:BusinessEventManager",
				Kind:              "aura",
				UnsupportedReason: "Aura component is shown as a local placeholder in LWC preview.",
			}},
		}},
	}
	if mounts := lwcShellMounts(shell); len(mounts) != 0 {
		t.Fatalf("mounts = %#v", mounts)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	if !strings.Contains(body, `var mounts=[]`) {
		t.Fatalf("mount script did not render an empty list:\n%s", body)
	}
}

func TestLWCShellComponentRouteServesHTML(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "third_party", "lwc", "node_modules")); err != nil {
		t.Skip("npm install required in third_party/lwc")
	}
	root, err := lightningTestRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "testdata", "local-tests", "lwc-shell")
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	handler := newLightningTestServer(t, &org, source)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lwc/preview/component/c/contextProbe?recordId=001000000000001AAA&objectApiName=Account", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Glade LWC Shell",
		"c:contextProbe",
		"001000000000001AAA",
		"/lightning/glade.out.js",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
}

func TestLightningLocalContextJSONAppliesDefaultComponentPermissionPreset(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js", `import { LightningElement } from 'lwc';
export default class ContextProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.html", `<template><p>context</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/contextProbe/contextProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
  <apiVersion>61.0</apiVersion>
  <isExposed>true</isExposed>
  <targets><target>lightning__AppPage</target></targets>
</LightningComponentBundle>`)
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
  "defaultContext": "permissionOracle",
  "contexts": {
    "permissionOracle": {
      "target": "component",
      "component": "c:contextProbe",
      "app": "PresetApp",
      "formFactor": "Large",
      "recordId": "001000000000002AAA",
      "objectApiName": "Contact",
      "state": {"c__mode": "preset"},
      "userPermissions": {"ViewSetup": true, "ModifyAllData": false},
      "customPermissions": {"Glade_Lwc_Oracle": true, "Glade_Lwc_Denied": false}
    }
  }
}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	activeRoute := "/lwc/preview/component/c/contextProbe?app=RouteApp&formFactor=Small&recordId=001000000000001AAA&objectApiName=Account&state.c__mode=route"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lightning/local/context.json?url="+url.QueryEscape(activeRoute), nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		Context lwcshell.PageContext `json:"context"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
	}
	if got.Context.Kind != lwcshell.RenderTargetComponent || got.Context.ComponentName != "c:contextProbe" {
		t.Fatalf("context target = %#v", got.Context)
	}
	if got.Context.AppName != "RouteApp" || got.Context.FormFactor != "Small" ||
		got.Context.RecordID != "001000000000001AAA" || got.Context.ObjectAPIName != "Account" ||
		got.Context.State["c__mode"] != "route" {
		t.Fatalf("route query context was overridden: %#v", got.Context)
	}
	if enabled, ok := got.Context.UserPermissions["ViewSetup"]; !ok || !enabled {
		t.Fatalf("user permission grant missing: %#v", got.Context.UserPermissions)
	}
	if enabled, ok := got.Context.UserPermissions["ModifyAllData"]; !ok || enabled {
		t.Fatalf("explicit user permission denial was not preserved: %#v", got.Context.UserPermissions)
	}
	if _, ok := got.Context.UserPermissions["UnspecifiedPermission"]; ok {
		t.Fatalf("unspecified user permission was synthesized: %#v", got.Context.UserPermissions)
	}
	if enabled, ok := got.Context.CustomPermissions["Glade_Lwc_Oracle"]; !ok || !enabled {
		t.Fatalf("custom permission grant missing: %#v", got.Context.CustomPermissions)
	}
	if enabled, ok := got.Context.CustomPermissions["Glade_Lwc_Denied"]; !ok || enabled {
		t.Fatalf("explicit custom permission denial was not preserved: %#v", got.Context.CustomPermissions)
	}
	if _, ok := got.Context.CustomPermissions["UnspecifiedPermission"]; ok {
		t.Fatalf("unspecified custom permission was synthesized: %#v", got.Context.CustomPermissions)
	}

	selectedRoute := "/lwc/preview/component/c/contextProbe?app=PresetApp&formFactor=Large&objectApiName=Contact&recordId=001000000000002AAA&state.c__mode=preset"
	shell, diagnostics, err := handler.resolveLWCShellRoute(selectedRoute)
	if err != nil {
		t.Fatalf("resolve selected route: %v diagnostics=%#v", err, diagnostics)
	}
	body := renderLWCShellHTML(lwcbrowser.PageConfig{}, shell)
	for _, want := range []string{
		`id="glade-lwc-context"`,
		`"userPermissions":{"ModifyAllData":false,"ViewSetup":true}`,
		`"customPermissions":{"Glade_Lwc_Denied":false,"Glade_Lwc_Oracle":true}`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("selected route context missing %q in:\n%s", want, body)
		}
	}
}

func TestDirectComponentContextPresetSelectsUnqualifiedSelectedContext(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
  "defaultContext": "default",
  "contexts": {
    "default": {
      "target": "component",
      "component": "c:contextProbe",
      "app": "DefaultApp",
      "formFactor": "Large",
      "recordId": "001000000000001AAA",
      "objectApiName": "Account",
      "state": {"c__mode": "default"},
      "userPermissions": {"FromDefault": true}
    },
    "selected": {
      "target": "component",
      "component": "contextProbe",
      "app": "SelectedApp",
      "formFactor": "Small",
      "recordId": "001000000000002AAA",
      "objectApiName": "Contact",
      "state": {"c__mode": "selected"},
      "userPermissions": {"FromSelected": true}
    }
  }
}`)
	handler := &Server{Source: SourceMetadata{Project: project.Project{Root: root}}}
	activeRoute := "/lwc/preview/component/c/contextProbe?app=SelectedApp&formFactor=Small&objectApiName=Contact&recordId=001000000000002AAA&state.c__mode=selected"

	got, ok := handler.directComponentContextPreset(activeRoute, "c:contextProbe")
	if !ok || !got.UserPermissions["FromSelected"] || got.UserPermissions["FromDefault"] {
		t.Fatalf("selected context permissions = %#v, matched = %v", got.UserPermissions, ok)
	}
}

func TestDirectComponentContextPresetMatchesReorderedSelectedQuery(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
  "defaultContext": "default",
  "contexts": {
    "default": {
      "target": "component",
      "component": "c:contextProbe",
      "app": "DefaultApp",
      "formFactor": "Large",
      "recordId": "001000000000001AAA",
      "objectApiName": "Account",
      "state": {"c__mode": "default"},
      "userPermissions": {"FromDefault": true}
    },
    "selected": {
      "target": "component",
      "component": "c:contextProbe",
      "app": "SelectedApp",
      "formFactor": "Large",
      "recordId": "001000000000002AAA",
      "objectApiName": "Contact",
      "state": {"c__mode": "selected"},
      "userPermissions": {"FromSelected": true}
    }
  }
}`)
	handler := &Server{Source: SourceMetadata{Project: project.Project{Root: root}}}
	activeRoute := "/lwc/preview/component/c/contextProbe?state.c__mode=selected&recordId=001000000000002AAA&objectApiName=Contact&formFactor=Large&app=SelectedApp"

	got, ok := handler.directComponentContextPreset(activeRoute, "c:contextProbe")
	if !ok || !got.UserPermissions["FromSelected"] || got.UserPermissions["FromDefault"] {
		t.Fatalf("selected context permissions = %#v, matched = %v", got.UserPermissions, ok)
	}
}

func TestDirectComponentContextPresetNormalizesDefaultAndIsolatesComponent(t *testing.T) {
	root := t.TempDir()
	writeLWCShellServerTestFile(t, root, "glade.lwc.json", `{
  "defaultContext": "default",
  "contexts": {
    "default": {
      "target": "component",
      "component": "contextProbe",
      "app": "DefaultApp",
      "formFactor": "Large",
      "recordId": "001000000000001AAA",
      "objectApiName": "Account",
      "userPermissions": {"FromDefault": true}
    }
  }
}`)
	handler := &Server{Source: SourceMetadata{Project: project.Project{Root: root}}}

	got, ok := handler.directComponentContextPreset("/lwc/preview/component/c/contextProbe?app=RouteApp", "c:contextProbe")
	if !ok || !got.UserPermissions["FromDefault"] {
		t.Fatalf("unqualified default context permissions = %#v, matched = %v", got.UserPermissions, ok)
	}
	if other, ok := handler.directComponentContextPreset("/lwc/preview/component/c/otherProbe?app=RouteApp", "c:otherProbe"); ok {
		t.Fatalf("default context leaked to other component: %#v", other.UserPermissions)
	}
}

func TestDirectComponentContextPresetMatchesSelectedURLComponentNames(t *testing.T) {
	for _, name := range []string{"contextProbe", "c:contextProbe", ":contextProbe", "c: contextProbe", " c : contextProbe "} {
		for _, fallback := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/fallback=%v", name, fallback), func(t *testing.T) {
				root := t.TempDir()
				defaultName := ""
				if fallback {
					defaultName = "preset"
				}
				writeLWCShellServerTestFile(t, root, "glade.lwc.json", fmt.Sprintf(`{
  "defaultContext": %q,
  "contexts": {"preset": {"target": "component", "component": %q,
    "app": "PresetApp", "customPermissions": {"Granted": true}}}
}`, defaultName, name))
				handler := &Server{Source: SourceMetadata{Project: project.Project{Root: root}}}
				route := localLWCSelectedRoute(lwcshell.PageContext{
					Kind: lwcshell.RenderTargetComponent, ComponentName: name, AppName: "PresetApp",
				})
				if fallback {
					route = "/lwc/preview/component/c/contextProbe?app=DifferentApp"
				}
				got, ok := handler.directComponentContextPreset(route, "c:contextProbe")
				if !ok || !got.CustomPermissions["Granted"] {
					t.Fatalf("permissions = %#v, matched = %v, route = %q", got.CustomPermissions, ok, route)
				}
			})
		}
	}
}

func TestLWCShellVisualforceTabRedirectsToApexPage(t *testing.T) {
	root := t.TempDir()
	tabPath := writeLWCShellServerTestFile(t, root, "force-app/main/default/tabs/Legacy_VF.tab-meta.xml", `<CustomTab xmlns="http://soap.sforce.com/2006/04/metadata">
  <label>Legacy VF</label>
  <page>LegacyPage</page>
</CustomTab>`)
	p := project.Project{Root: root, TabFiles: []string{tabPath}}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lwc/preview/tab/Legacy_VF", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/apex/LegacyPage" {
		t.Fatalf("Location = %q", got)
	}
}

func writeLWCShellServerTestFile(t *testing.T, root string, rel string, body string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeCommunityProbeBundle(t *testing.T, root, target string) {
	t.Helper()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/communityProbe/communityProbe.js", `import { LightningElement } from 'lwc';
export default class CommunityProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/communityProbe/communityProbe.html", `<template><p>community</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/communityProbe/communityProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>`+target+`</target></targets>
	</LightningComponentBundle>`)
}

func writeUtilityProbeBundle(t *testing.T, root string) {
	t.Helper()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/utilityProbe/utilityProbe.js", `import { LightningElement } from 'lwc';
export default class UtilityProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/utilityProbe/utilityProbe.html", `<template><p>utility</p></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/utilityProbe/utilityProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__UtilityBar</target></targets>
	</LightningComponentBundle>`)
}

func writeFlowProbeBundle(t *testing.T, root string) {
	t.Helper()
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowProbe/flowProbe.js", `import { LightningElement } from 'lwc';
export default class FlowProbe extends LightningElement {}`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowProbe/flowProbe.html", `<template><lightning-flow flow-api-name="Membership_Flow"></lightning-flow></template>`)
	writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/flowProbe/flowProbe.js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>65.0</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__FlowScreen</target></targets>
	</LightningComponentBundle>`)
}
