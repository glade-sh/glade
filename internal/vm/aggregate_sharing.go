package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Sharing restricts the contributing records before grouping, HAVING and LIMIT.
// AggregateResult has no owner on which the later row filter could operate.
// Keep the existing COUNT recount and live query-handle paths separate.
// Record queries with LIMIT or OFFSET get the same treatment: native applies
// sharing before the row window, so a hidden first row cannot consume LIMIT 1.
func (vm *VM) orgWithVisibleAggregateInputs(org *storage.OrgState, query soql.Query, links *contentDocumentLinkLookup) *storage.OrgState {
	if org == nil || len(query.Aggregates) == 0 && len(query.GroupBy) == 0 && !soqlHasRowWindow(query) || soqlSharingCountQuery(query) {
		return org
	}
	if strings.EqualFold(query.Object, "Lead") {
		defer vm.beginPartnerLeadReadPass()()
	}
	userID := vm.soqlSharingUserID(query)
	if userID == "" {
		return org
	}
	if strings.EqualFold(query.Object, "SiteDetail") {
		org = storage.SiteDetailReadView(org)
	}
	objectName, ok := storage.ResolveObjectName(*org, query.Object)
	if !ok {
		return org
	}
	state := org.Objects[objectName]
	allowRecordFileLinks := contentDocumentQueryAllowsRecordLinks(query)
	visible := make(map[storage.ID]storage.Record, len(state.Records))
	for id, record := range state.Records {
		if vm.userModeRecordVisibleWithFileLinks(objectName, record, userID, allowRecordFileLinks, links) {
			visible[id] = record
		}
	}
	if len(visible) == len(state.Records) {
		return org
	}
	filtered := *org
	filtered.Objects = maps.Clone(org.Objects)
	state.SetRecords(visible)
	filtered.Objects[objectName] = state
	return &filtered
}

func soqlHasRowWindow(query soql.Query) bool {
	return query.HasLimit || query.Limit != 0 || query.LimitBind != "" || query.HasOffset || query.Offset != 0 || query.OffsetBind != ""
}
