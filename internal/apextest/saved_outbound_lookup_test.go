package apextest

import (
	"fmt"
	"testing"
)

func TestSavedOutboundTemplateParentNative(t *testing.T) {
	testHistoricalLookupTraces(t, "outbound-template-parent/org.tsv", []string{
		"OutboundEngmtContentRsrc_ResourceReferenceRecordId",
		"OutboundEngmtContentRsrc_TargetReferenceRecordId",
	}, 62, 67, 68)
}

// A SeeAllData test reads the stock templates with ORDER BY; an isolated
// test, also under runAs and with an AccessLevel argument, reads none.
//
// NATIVE stock template order by outbound_template_stock_view/org.tsv:14 istest 68.0
// NATIVE stock template isolated order runAs access outbound_template_stock_view/org.tsv:23 istest 68.0
func TestSavedOutboundRouteBoundary(t *testing.T) {
	const ordered = `System.assertEquals(%d, Database.query('SELECT Id FROM OutboundEngagementTmplView ORDER BY Id LIMIT 1').size());`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", fmt.Sprintf(ordered, 15))
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){"+fmt.Sprintf(ordered, 0)+"}")
}

// NATIVE stock template isolated order runAs access outbound_template_stock_view/org.tsv:23 istest 68.0
func TestSavedOutboundAccessBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  System.assertEquals(0, Database.query('SELECT Id FROM OutboundEngagementTmplView ORDER BY Id LIMIT 1',AccessLevel.SYSTEM_MODE).size());
 `)
}
