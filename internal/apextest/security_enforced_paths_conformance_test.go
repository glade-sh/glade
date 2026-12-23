package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// securityEnforcedOpenPaths are captured differences that Glade does not
// answer like Salesforce yet, as "class user path", with or without the form.
var securityEnforcedOpenPaths = []string{
	// The reader profile cannot open these setup objects in Glade.
	"Ag7Rt reader GroupMember.Group.Name", "Ag7Rt reader GroupMember.Group.DeveloperName",
	"Ag7Rt reader QueueSobject.Queue.Name", "Ag7Rt reader QueueSobject.Queue.DeveloperName",
	"Ag7Rt reader AccountShare.Account.Name", "Ag7Rt reader Attachment.Owner.Name",
	// Glade does not take GROUP BY of a relationship's Id when the Id is also
	// selected, in any access mode; the exception hides the method's other path.
	"Ag7Rc reader V35Ia__c.Parent__r.Id", "Ag7Rc reader V35Ia__c.Parent__r.PD1__c",
	"Ag7Rc reader V35Ia__c.Owner.Id", "Ag7Rc reader V35Ia__c.Owner.Type",
	"Ag7Rc admin V35Ia__c.Owner.Id", "Ag7Rc admin V35Ia__c.Owner.Type",
	// Grouping by an auto number is uncatchable in Salesforce.
	"Ag7Rc admin V35Ia__c.Parent__r.Auto__c grp", "Ag7Rc admin V35Ia__c.Parent__r.Auto__c grpsel",
	"Ag7Rc standard V35Ia__c.Parent__r.Auto__c grp", "Ag7Rc standard V35Ia__c.Parent__r.Auto__c grpsel",
	"Ag7Rc reader V35Ia__c.Parent__r.Auto__c grp", "Ag7Rc reader V35Ia__c.Parent__r.Auto__c grpsel",
	// toLabel of a standard text or currency field.
	"Ag7Lk admin Account.Name", "Ag7Lk admin Account.AnnualRevenue", "Ag7Lk admin User.Name", "Ag7Lk admin User.Profile.Name", "Ag7Lk admin V35IaK__c.KAcc__r.Name",
	"Ag7Lk standard Account.Name", "Ag7Lk standard Account.AnnualRevenue", "Ag7Lk standard User.Name", "Ag7Lk standard User.Profile.Name", "Ag7Lk standard V35IaK__c.KAcc__r.Name",
}

// Relationship paths in SELECT, WHERE, ORDER BY and GROUP BY of a
// SECURITY_ENFORCED query, and an aliased toLabel of every captured column
// kind, for an administrator, a Standard User and a Minimum Access user. See
// testdata/conformance/security_enforced_paths/RUN-FACTS.txt.
func TestSecurityEnforcedPathsNativeConformance(t *testing.T) {
	compareSecurityEnforced(t, "security_enforced_paths", []string{"Ag7Rt", "Ag7Rc", "Ag7Lk"}, 2800, securityEnforcedOpenPaths)
}

// securityEnforcedOpenLookups are captured differences of
// security_enforced_lookups, as "class user path".
var securityEnforcedOpenLookups = []string{
	// An administrator reads custom User fields without a grant in Glade.
	"Ag7Ow admin Account.Owner.Open__c sel", "Ag7Ow admin Account.Owner.Open__c max",
	"Ag7Ow runas Account.Owner.Open__c sel", "Ag7Ow runas Account.Owner.Open__c max",
	"Ag7Ow admin Account.Owner.Secret__c sel", "Ag7Ow admin Account.Owner.Secret__c max",
	"Ag7Ow runas Account.Owner.Secret__c sel", "Ag7Ow runas Account.Owner.Secret__c max",
	"Ag7Ow admin Opportunity.Account.Owner.Secret__c sel", "Ag7Ow admin Opportunity.Account.Owner.Secret__c max",
	"Ag7Ow runas Opportunity.Account.Owner.Secret__c sel", "Ag7Ow runas Opportunity.Account.Owner.Secret__c max",
	"Ag7Ow admin V35Ia__c.CreatedBy.Open__c sel", "Ag7Ow admin V35Ia__c.CreatedBy.Open__c max",
	"Ag7Ow runas V35Ia__c.CreatedBy.Open__c sel", "Ag7Ow runas V35Ia__c.CreatedBy.Open__c max",
	"Ag7Ow admin V35Ia__c.CreatedBy.Secret__c sel", "Ag7Ow admin V35Ia__c.CreatedBy.Secret__c max",
	"Ag7Ow runas V35Ia__c.CreatedBy.Secret__c sel", "Ag7Ow runas V35Ia__c.CreatedBy.Secret__c max",
	"Ag7Ow admin V35Ia__c.LastModifiedBy.Secret__c sel", "Ag7Ow admin V35Ia__c.LastModifiedBy.Secret__c max",
	"Ag7Ow runas V35Ia__c.LastModifiedBy.Secret__c sel", "Ag7Ow runas V35Ia__c.LastModifiedBy.Secret__c max",
	// Glade hides these setup objects and their owners from the reader profile.
	"Ag7Ow reader Dashboard.Folder.Name", "Ag7Ow reader Dashboard.Folder.DeveloperName",
	"Ag7Ow reader EmailTemplate.Folder.Name", "Ag7Ow reader EmailTemplate.Folder.DeveloperName",
	"Ag7Ow reader Group.Owner.Name",
	"Ag7Or reader q50", "Ag7Or reader q51",
	// Glade does not check the lookup of a child query's relationship.
	"Ag7Or reader q22", "Ag7Or reader q23",
	// Grouped and selected Owner.Id is an uncatchable error in Glade.
	"Ag7Or admin q44", "Ag7Or runas q44", "Ag7Or standard q44", "Ag7Or reader q44",
	// Refused in both with another text: Salesforce checks these objects first.
	"Ag7Ow admin ContentDocumentLink.LinkedEntity.Name", "Ag7Ow runas ContentDocumentLink.LinkedEntity.Name",
	"Ag7Ow standard ContentDocumentLink.LinkedEntity.Name", "Ag7Ow reader ContentDocumentLink.LinkedEntity.Name",
	"Ag7Ow admin TaskRelation.Relation.Name", "Ag7Ow runas TaskRelation.Relation.Name",
	"Ag7Ow standard TaskRelation.Relation.Name", "Ag7Ow reader TaskRelation.Relation.Name",
	"Ag7Ow admin EntitySubscription.Parent.Name ord", "Ag7Ow runas EntitySubscription.Parent.Name ord",
	"Ag7Ow standard EntitySubscription.Parent.Name ord", "Ag7Ow reader EntitySubscription.Parent.Name ord",
	"Ag7Ow admin FeedItem.Parent.Name ord", "Ag7Ow runas FeedItem.Parent.Name ord",
	"Ag7Ow standard FeedItem.Parent.Name ord", "Ag7Ow reader FeedItem.Parent.Name ord",
	"Ag7Ow admin FeedItem.Parent.Name grp", "Ag7Ow runas FeedItem.Parent.Name grp",
	"Ag7Ow standard FeedItem.Parent.Name grp", "Ag7Ow reader FeedItem.Parent.Name grp",
	"Ag7Ow admin FeedItem.Parent.Name max", "Ag7Ow runas FeedItem.Parent.Name max",
	"Ag7Ow standard FeedItem.Parent.Name max", "Ag7Ow reader FeedItem.Parent.Name max",
	// The describe flags of RecordTypeId on standard objects.
	"Ag7Ow admin Lead.RecordTypeId isPermissionable", "Ag7Ow runas Lead.RecordTypeId isPermissionable",
	"Ag7Ow standard Lead.RecordTypeId isPermissionable", "Ag7Ow reader Lead.RecordTypeId isPermissionable",
	"Ag7Ow newadmin Lead.RecordTypeId isPermissionable", "Ag7Ow bare Lead.RecordTypeId isPermissionable",
	"Ag7Ow admin Task.RecordTypeId isPermissionable", "Ag7Ow runas Task.RecordTypeId isPermissionable",
	"Ag7Ow standard Task.RecordTypeId isPermissionable", "Ag7Ow reader Task.RecordTypeId isPermissionable",
	"Ag7Ow newadmin Task.RecordTypeId isPermissionable", "Ag7Ow bare Task.RecordTypeId isPermissionable",
	"Ag7Ow admin Product2.RecordTypeId isPermissionable", "Ag7Ow runas Product2.RecordTypeId isPermissionable",
	"Ag7Ow standard Product2.RecordTypeId isPermissionable", "Ag7Ow reader Product2.RecordTypeId isPermissionable",
	"Ag7Ow newadmin Product2.RecordTypeId isPermissionable", "Ag7Ow bare Product2.RecordTypeId isPermissionable",
	"Ag7Ow runas Lead.RecordTypeId isAccessible", "Ag7Ow newadmin Lead.RecordTypeId isAccessible",
	"Ag7Ow runas Task.RecordTypeId isAccessible", "Ag7Ow newadmin Task.RecordTypeId isAccessible",
	"Ag7Ow runas Product2.RecordTypeId isAccessible", "Ag7Ow newadmin Product2.RecordTypeId isAccessible",
	"Ag7Nm reader V35Ia__c.Owner.RecordType.Name",
	// These keep the answers of Glade 0.4.3.
	"Ag7Px admin AIInsightValue.SobjectLookupValue.Name", "Ag7Px runas AIInsightValue.SobjectLookupValue.Name",
	"Ag7Px standard AIInsightValue.SobjectLookupValue.Name", "Ag7Px reader AIInsightValue.SobjectLookupValue.Name",
	"Ag7Px admin AIRecordInsight.Target.Name", "Ag7Px runas AIRecordInsight.Target.Name",
	"Ag7Px standard AIRecordInsight.Target.Name", "Ag7Px reader AIRecordInsight.Target.Name",
	"Ag7Px admin FlowRecordRelation.RelatedRecord.Name", "Ag7Px runas FlowRecordRelation.RelatedRecord.Name",
	"Ag7Px standard FlowRecordRelation.RelatedRecord.Name", "Ag7Px reader FlowRecordRelation.RelatedRecord.Name",
	"Ag7Px admin GroupMember.UserOrGroup.Type", "Ag7Px runas GroupMember.UserOrGroup.Type",
	"Ag7Px standard GroupMember.UserOrGroup.Type", "Ag7Px reader GroupMember.UserOrGroup.Type",
	"Ag7Px reader GroupMember.UserOrGroup.Name", "Ag7Px reader GroupMember.UserOrGroup.Id",
	// Glade's owner has no NameOrAlias; at 68.0 it says so before the clause.
	"Ag7Nm admin V35Ia__c.Owner.NameOrAlias", "Ag7Nm runas V35Ia__c.Owner.NameOrAlias",
	"Ag7Nm standard V35Ia__c.Owner.NameOrAlias", "Ag7Nm reader V35Ia__c.Owner.NameOrAlias",
}

// Record types, owners with hidden User fields, Folder and Actor paths, and 66
// ordinary queries of public projects. See
// testdata/conformance/security_enforced_lookups/RUN-FACTS.txt.
func TestSecurityEnforcedLookupsNativeConformance(t *testing.T) {
	compareSecurityEnforced(t, "security_enforced_lookups", []string{"Ag7Ow", "Ag7Or", "Ag7Nm", "Ag7Px"}, 2600, securityEnforcedOpenLookups)
}

// compareSecurityEnforced runs the captured classes and compares every row
// that open does not list. A query that Glade 0.4.3 answered may only be
// refused when a row refuses it, listed or not.
func compareSecurityEnforced(t *testing.T, name string, classes []string, least int, open []string) {
	dir := filepath.Join("testdata", "conformance", name)
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "apis,class,user,observation,cases")
	answered := readReleaseGateTSV(t, filepath.Join(dir, "answered-v0.4.3.tsv"), "apis,class,user,cases")
	runConformanceAPIVersions(t, []string{"50.0", "62.0", "68.0"}, func(t *testing.T, api string) {
		major := strings.TrimSuffix(api, ".0")
		want := map[string]string{}
		for _, row := range rows {
			if !slices.Contains(strings.Fields(row[0]), major) {
				continue
			}
			for _, name := range strings.Split(row[4], ";") {
				want[row[1]+" "+row[2]+" "+name] = row[3]
			}
		}
		if len(want) < least {
			t.Fatalf("%d native rows", len(want))
		}
		index := loadTestIndex(t, inaccessibleShapesProject(t, dir, api))
		if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
			t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
		}
		report := Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
		users := map[string]string{"ras": "reader", "std": "standard", "nor": "admin", "ada": "runas", "adn": "newadmin", "bar": "bare"}
		got := map[string]string{}
		for _, suite := range report.Suites {
			for _, c := range suite.Cases {
				if c.Problem == nil {
					t.Fatalf("%s: missing capture assertion", c.MethodName)
				}
				_, body, found := strings.Cut(c.Problem.Message, "CAPTURE\n")
				// Grouping by an auto number is uncatchable in Salesforce too, and
				// see securityEnforcedOpenPaths for a relationship's Id.
				if strings.HasSuffix(c.Problem.Message, ": Parent__r.Id") || strings.HasSuffix(c.Problem.Message, ": Owner.Id") ||
					strings.HasPrefix(c.Problem.Message, "field 'Parent__r.Auto__c' can not be grouped") || strings.HasPrefix(c.Problem.Message, "field 'Auto__c' can not be grouped") {
					continue
				}
				if !found {
					t.Errorf("%s: %s: %s", c.MethodName, c.Problem.Type, c.Problem.Message)
				}
				for _, line := range strings.Split(body, "\n") {
					if key, value, ok := strings.Cut(line, "="); ok {
						got[suite.Name+" "+users[c.MethodName[:3]]+" "+key] = value
					}
				}
			}
		}
		var diff []string
		for name, value := range want {
			if got[name] != value && !slices.Contains(open, name) && !slices.Contains(open, name[:strings.LastIndex(name, " ")]) {
				diff = append(diff, fmt.Sprintf("%s\n  native=%s\n  Glade =%s", name, value, got[name]))
			}
		}
		for _, row := range answered {
			if !slices.Contains(strings.Fields(row[0]), major) {
				continue
			}
			for _, query := range strings.Split(row[3], ";") {
				name := row[1] + " " + row[2] + " " + query
				native, captured := want[name]
				if value, ran := got[name]; ran && !strings.HasPrefix(value, "ok") && (!captured || strings.HasPrefix(native, "ok")) {
					diff = append(diff, fmt.Sprintf("%s\n  answered by Glade 0.4.3, Salesforce %q\n  Glade =%s", name, native, value))
				}
			}
		}
		if len(diff) != 0 {
			slices.Sort(diff)
			t.Fatalf("%d of %d differ:\n%s", len(diff), len(want), strings.Join(diff, "\n"))
		}
	})
}
