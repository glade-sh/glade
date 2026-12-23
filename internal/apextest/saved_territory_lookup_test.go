package apextest

import (
	"strings"
	"testing"
)

func TestSavedTerritoryMemberLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "territory-member-parent/org.tsv", []string{
		"ServiceTerritoryMember_OperatingHoursId",
	}, 62, 67, 68)
}

func TestSavedTerritoryRouteBoundary(t *testing.T) {
	const outside = `OperatingHours hours=new OperatingHours(Name='Hours',TimeZone='America/Los_Angeles');
insert hours;
ServiceTerritory territory=new ServiceTerritory(Name='Territory',OperatingHoursId=hours.Id);
insert territory;
List<ServiceTerritoryMember> members=new List<ServiceTerritoryMember>{new ServiceTerritoryMember(ServiceTerritoryId=territory.Id,EffectiveStartDate=System.now())};
try {insert members;}catch(DmlException e){System.assertNotEquals('INVALID_FIELD',String.valueOf(e.getDmlStatusCode(0)));}`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", outside)
	// NATIVE territory-member-route-edges internal/apextest/testdata/conformance/saved_territory_member_route_edges/org.tsv:4 istest 68
	runAs := strings.Replace(outside, "try {insert members;}catch(DmlException e){System.assertNotEquals('INVALID_FIELD'",
		"try {insert members;System.assert(false,'Unexpected success');}catch(DmlException e){System.assertEquals('INVALID_FIELD'", 1)
	if runAs == outside {
		t.Fatal("runAs source was not rewritten")
	}
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){"+runAs+"}")
}
