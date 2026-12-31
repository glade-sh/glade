package storage

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// spreadCoreScanPackages are the packages that read or write standard objects
// by name on the way to a test run. The scan identifies literal references
// so the generated inventory covers direct reads as well as deferred schema
// dependencies.
var spreadCoreScanPackages = []string{
	"storage", "vm", "dml", "soql", "resource", "automation", "apextest", "sobject",
	"profile", "startupcache", "sema", "server", "dbmanager", "visualforce", "testdaemon",
}

// spreadCoreComparisonOnly names catalog objects whose literals only compare
// an already resolved name or check a feature; no code reads org.Objects
// by these literals. Installing them up front would
// advertise them in GET /sobjects where the native inventories omit them:
// OutboundEngmtContentRsrc in Developer P0 at API 62.0, AssignedResource and
// WorkType in Enterprise P11 at API 67.0, and PrivacyRTBFRequest in P11
// at APIs 62.0 and 67.0 (standard_describe_profiles
// global.json). The Scorecard child names are matched against catalog
// relationship rows that REST describe can return without loading the children.
// PendingServiceRoutingInteractionInfo is compared only to omit its edge
// from the captured P0 and PU Scorecard REST describes. These objects are
// installed on first use like the rest of the catalog.
// ProcessExceptionEvent is an unnamed custom-parent describe edge. It
// is reported only when the event is already loaded and available.
var spreadCoreComparisonOnly = map[string]bool{
	"AttachedContentNote":                  true, // Installed where Enhanced Notes is turned on.
	"PayGroup":                             true, // A field overlay on the object being defined.
	"Workload":                             true, // A field overlay and the insert rule of a record of it.
	"AIInsightValue":                       true,
	"AIRecordInsight":                      true,
	"AssignedResource":                     true,
	"Division":                             true, // Feature toggle for describe visibility.
	"FlowExecutionErrorEvent":              true,
	"FlowRecordRelation":                   true,
	"KnowledgeArticleVersionHistory":       true, // Names left out of the global describe.
	"KnowledgeArticleViewStat":             true,
	"KnowledgeArticleVoteStat":             true,
	"LoginEvent":                           true, // Publish diagnostics for an already resolved argument.
	"OutgoingEmailRelation":                true, // Database.query checks the name for the RelationId = null exception.
	"OutboundEngmtContentRsrc":             true,
	"PendingServiceRoutingInteractionInfo": true,
	"PrivacyRTBFRequest":                   true,
	"ProcessExceptionEvent":                true,
	"Promotion":                            true, // Availability and permission checks for an already resolved object.
	"ScorecardAssociation":                 true,
	"TimeSheetEntry":                       true, // Its unnamed child relationship compares an already resolved name.
	"ScorecardMetric":                      true,
	"ScorecardShare":                       true,
	"UserPermissionAccess":                 true, // Key of the field introduction table.
	"WorkType":                             true,
}

// Some literal references read catalog metadata or dispatch on an already
// resolved object. They belong in the dependency inventory, but preloading
// them would add objects to REST discovery.
var spreadCoreDeferred = map[string]bool{
	"ConsumptionScheduleShare": true, // Field provenance and RowCause describe use the resolved definition.

	// Children of a custom object's feed, described only with feeds enabled.
	"FeedLike":          true,
	"FeedPollChoice":    true,
	"FeedPollVote":      true,
	"FeedSignal":        true,
	"FeedTrackedChange": true,

	// SOSL labels, change-event labels and search ordering.
	"AccountContactRole":               true,
	"ContactFeed":                      true,
	"ContactHistory":                   true,
	"ContentVersionHistory":            true,
	"ContractContactRole":              true,
	"ContractFeed":                     true,
	"ContractHistory":                  true,
	"Product2Feed":                     true,
	"Product2History":                  true,
	"ProductEntitlementTemplate":       true,
	"ProductServiceCampaignItemStatus": true,
	"ProductServiceCampaignStatus":     true,
	"feedSignal":                       true, // A reference-only ContextRecordId target, resolved on demand.
	"WorkAccess":                       true,

	"AssessmentTask":         true, // DML dispatch.
	"AssetAttribute":         true, // DML dispatch and change-event label.
	"AttributePicklistValue": true, // Commerce rule and change-event label.
	"OrderDeliveryMethod":    true, // Cart feature availability.
	"ServiceReportLayout":    true, // Initialized by the plain Developer Apex test org.
	"SignatureTask":          true, // TaskType picklist value.
	"SiteDetail":             true, // The read view derives rows for deployed Sites.
	"TabDefinition":          true, // The runAs query builds a private view.

	// Lookup targets named by captured describes.
	"ChangeRequest":        true,
	"FulfillmentOrder":     true,
	"OpportunityPartner":   true,
	"OrderItemSummary":     true,
	"OrderPaymentSummary":  true,
	"OrderSummary":         true,
	"PaymentAuthorization": true,
	"ReturnOrder":          true,

	// DML rules read rows of a reference that is already stored.
	"ApptBundleAggrPolicy":        true,
	"ApptBundleConfig":            true,
	"ApptBundlePolicy":            true,
	"CaseTeamMember":              true, // Sharing asks only whether the org has rows.
	"CaseTeamRole":                true, // Sharing asks for the role of such a row by its Id.
	"PartnerRole":                 true,
	"RecordsetFilterCriteriaRule": true,
	"RecordsetFltrCritMonitor":    true,
	"ServiceTerritory":            true,
	"TimeSlot":                    true,
}

// The AssessmentTaskDefinition describe in standard_describe_catalog.json.gz
// supplies the schema in standard_describe_catalog_v2.pack. The linked task
// lookup in the assessment_task_definition_type native fixture uses this
// definition with EinsteinVisits enabled.
var spreadCoreObjectFeatures = map[string]string{
	"AssessmentTaskDefinition": "EinsteinVisits",
}

func scanSpreadCoreLiterals(t *testing.T) []string {
	t.Helper()
	known := make(map[string]bool)
	for _, name := range KnownStandardObjectNames() {
		known[name] = true
	}
	// Scorecard appears in the captured P0 and P11 REST inventories at
	// APIs 62.0 and 67.0, even though it has no literal preload dependency.
	found := map[string]bool{"Scorecard": true}
	for _, pkg := range spreadCoreScanPackages {
		files, err := filepath.Glob(filepath.Join("..", pkg, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(data[:min(len(data), 400)], []byte("Code generated")) {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, data, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			local := spreadCoreLiteralReferences(parsed, known)
			// A file that names a large part of the catalog is data, not code.
			if len(local) > 150 {
				continue
			}
			for name := range local {
				found[name] = true
			}
		}
	}
	names := make([]string, 0, len(found))
	for name := range found {
		if spreadCoreComparisonOnly[name] {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func picklistEntryValue(literal *ast.CompositeLit) (value *ast.BasicLit, labelled bool) {
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := pair.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Value":
			value, _ = pair.Value.(*ast.BasicLit)
		case "Label":
			labelled = true
		}
	}
	return value, labelled && value != nil
}

func spreadCoreLiteralReferences(parsed *ast.File, known map[string]bool) map[string]bool {
	nonDependencies := make(map[*ast.BasicLit]bool)
	for _, decl := range parsed.Decls {
		if constants, ok := decl.(*ast.GenDecl); ok && constants.Tok == token.CONST {
			for _, spec := range constants.Specs {
				value := spec.(*ast.ValueSpec)
				if isMaterializedDMLObjectType(value.Type) ||
					value.Comment != nil && strings.TrimSpace(value.Comment.Text()) == "Picklist API value." {
					for _, expression := range value.Values {
						if lit, ok := expression.(*ast.BasicLit); ok {
							nonDependencies[lit] = true
						}
					}
				}
			}
		}
		// Picklist entries can coincide with a standard object name.
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "plainDeveloperPicklist" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				return true
			}
			name, ok := assign.Lhs[0].(*ast.Ident)
			if !ok || name.Name != "entries" {
				return true
			}
			if values, ok := assign.Rhs[0].(*ast.CompositeLit); ok {
				for _, value := range values.Elts {
					if lit, ok := value.(*ast.BasicLit); ok {
						nonDependencies[lit] = true
					}
				}
			}
			return true
		})
	}
	local := make(map[string]bool)
	ast.Inspect(parsed, func(n ast.Node) bool {
		switch expr := n.(type) {
		case *ast.CompositeLit:
			// The Value beside a Label is a picklist entry.
			if value, labelled := picklistEntryValue(expr); labelled {
				nonDependencies[value] = true
			}
			// These DML maps dispatch on the object already resolved for
			// a record. Their keys don't need to be installed up front.
			if mapType, ok := expr.Type.(*ast.MapType); ok && isMaterializedDMLObjectType(mapType.Key) {
				for _, element := range expr.Elts {
					if pair, ok := element.(*ast.KeyValueExpr); ok {
						if key, ok := pair.Key.(*ast.BasicLit); ok {
							nonDependencies[key] = true
						}
					}
				}
			}
		case *ast.BasicLit:
			if expr.Kind == token.STRING && !nonDependencies[expr] {
				if name, err := strconv.Unquote(expr.Value); err == nil && known[name] {
					local[name] = true
				}
			}
		}
		return true
	})
	return local
}

func isMaterializedDMLObjectType(expr ast.Expr) bool {
	name, ok := expr.(*ast.Ident)
	return ok && (name.Name == "materializedDMLObject" || name.Name == "comparedObjectName")
}

func TestStandardSpreadCoreScansDMLRuleDependencies(t *testing.T) {
	source := `package dml
		type materializedDMLObject string
		const assignedResource materializedDMLObject = "AssignedResource"
		var rules = map[materializedDMLObject]string{
			"ContractLineOutcome": "WorkPlan",
			"ProductItem": "ServiceResource",
		}
		func lookup() { _ = org.Objects["ProductItem"] }
	`
	parsed, err := parser.ParseFile(token.NewFileSet(), "dispatch.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{
		"AssignedResource":    true,
		"ContractLineOutcome": true,
		"ProductItem":         true,
		"ServiceResource":     true,
		"WorkPlan":            true,
	}
	got := spreadCoreLiteralReferences(parsed, known)
	if len(got) != 3 || !got["WorkPlan"] || !got["ProductItem"] || !got["ServiceResource"] {
		t.Fatalf("literal dependencies = %v, want ProductItem, ServiceResource, and WorkPlan", got)
	}
}

// The core list must name every catalog object that hand-written code refers
// to by literal. Regenerate it with GLADE_UPDATE_SPREAD_CORE=1.
func TestStandardSpreadCoreCoversLiteralReferences(t *testing.T) {
	want := scanSpreadCoreLiterals(t)
	// Keep every scanned name in the generated dependency inventory. Only
	// the preloaded prefix of that inventory creates physical org objects.
	var preload, deferred []string
	for _, name := range want {
		if spreadCoreDeferred[name] || spreadCoreObjectFeatures[name] != "" {
			deferred = append(deferred, name)
		} else {
			preload = append(preload, name)
		}
	}
	if os.Getenv("GLADE_UPDATE_SPREAD_CORE") != "" {
		var out bytes.Buffer
		out.WriteString("// Code generated by TestStandardSpreadCoreCoversLiteralReferences with GLADE_UPDATE_SPREAD_CORE=1; DO NOT EDIT.\n\npackage storage\n\n")
		out.WriteString("// standardSpreadCoreObjects are the catalog objects referenced by hand-written code.\n")
		out.WriteString("var standardSpreadCoreObjects = []string{\n")
		for _, name := range preload {
			fmt.Fprintf(&out, "\t%q,\n", name)
		}
		out.WriteString("\n\t// Catalog and feature references that stay lazy.\n")
		for _, name := range deferred {
			fmt.Fprintf(&out, "\t%q,\n", name)
		}
		out.WriteString("}\n\n")
		fmt.Fprintf(&out, "var standardSpreadPreloadObjects = standardSpreadCoreObjects[:%d:%d]\n", len(preload), len(preload))
		out.WriteString("\n")
		out.WriteString("// standardSpreadFeatureCoreObjects provide schema to DML without installing inventory rows.\n")
		out.WriteString("var standardSpreadFeatureCoreObjects = map[string]string{\n")
		for _, name := range want {
			if feature := spreadCoreObjectFeatures[name]; feature != "" {
				fmt.Fprintf(&out, "\t%q: %q,\n", name, feature)
			}
		}
		out.WriteString("}\n")
		if err := os.WriteFile("standard_spread_core_generated.go", out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !slices.Equal(standardSpreadPreloadObjects, preload) {
		t.Error("generated preload objects differ from source dependencies")
	}
	have := make(map[string]bool, len(standardSpreadCoreObjects))
	for _, name := range standardSpreadCoreObjects {
		have[name] = true
	}
	if !maps.Equal(standardSpreadFeatureCoreObjects, spreadCoreObjectFeatures) {
		t.Errorf("feature dependencies = %v, want %v", standardSpreadFeatureCoreObjects, spreadCoreObjectFeatures)
	}
	for name := range standardSpreadFeatureCoreObjects {
		if slices.Contains(standardSpreadPreloadObjects, name) {
			t.Errorf("feature dependency %s is also installed unconditionally", name)
		}
	}
	for name := range spreadCoreComparisonOnly {
		if have[name] {
			t.Errorf("standardSpreadCoreObjects preloads comparison-only object %s", name)
		}
	}
	var missing []string
	for _, name := range want {
		if !have[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("standardSpreadCoreObjects lacks %d literal-referenced objects (run with GLADE_UPDATE_SPREAD_CORE=1): %v", len(missing), missing)
	}
}
