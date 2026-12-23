package apextest

import (
	"testing"
)

func TestSavedLookupSetupInventoryNative(t *testing.T) {
	testHistoricalLookupTraces(t, "setup-inventory/org.tsv", []string{
		"CalendarView_ListViewFilterId",
		"CalendarView_PublisherId",
		"UserAppInfo_AppDefinitionId",
	}, 62, 67, 68)
}
