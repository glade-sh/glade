package storage

import (
	"cmp"
	"slices"
	"strings"
)

// standardProfileCreationOrder is the order in which Salesforce creates the
// standard profiles of a Developer scratch org. A Profile query without
// ORDER BY, and the ties of one with it, read them in this order at every API,
// whatever the selected fields, filter or LIMIT; profiles deployed later
// follow. Older orgs created them in another order
// (standard_profile_account/org.tsv).
//
// NATIVE profile_creation_order/org.tsv:2-20 istest 50.0-68.0
// NATIVE profile_default_order_variability/org.tsv:2-20 istest 50.0-68.0
var standardProfileCreationOrder = []string{
	"System Administrator",
	"Analytics Cloud Integration User",
	"Analytics Cloud Security User",
	"Chatter Free User",
	"Authenticated Website",
	"Company Communities User",
	"Standard Platform User",
	"Customer Community Login User",
	"Cross Org Data Proxy User",
	"Authenticated Website",
	"Work.com Only User",
	"Customer Portal Manager Custom",
	"Identity User",
	"Customer Community Plus User",
	"Silver Partner User",
	"High Volume Customer Portal",
	"Gold Partner User",
	"Customer Portal Manager Standard",
	"Force.com - App Subscription User",
	"Customer Community Plus Login User",
	"Partner App Subscription User",
	"External Identity User",
	"Partner Community User",
	"Partner Community Login User",
	"Customer Community User",
	"Force.com - Free User",
	"Chatter Moderator User",
	"Chatter External User",
	"High Volume Customer Portal User",
	"Solution Manager",
	"Marketing User",
	"Contract Manager",
	"Standard User",
	"CPQ Integration User",
	"Minimum Access - Salesforce",
	"External Apps Login User",
	"Minimum Access - API Only Integrations",
	"B2B Reordering Portal Buyer Profile",
}

// locallySeededID reports an ID this package gives a seeded row: a counter
// body or seededInventoryID. IDs imported from an org are neither.
func locallySeededID(id string) bool {
	return len(id) >= 15 && (strings.HasPrefix(id[3:], "00000000") || strings.HasPrefix(id[3:], "0j0000G"))
}

// SortProfileScan orders the ascending Profile ids of a table scan as the org
// created the rows. Seeded profile IDs are fixed for saved fixtures and do
// not follow the creation order, so the seeded standard profiles sort by
// name position; every other profile keeps its Id order after them.
func SortProfileScan(ids []string, record func(ID) Record) {
	positions := make(map[string][]int, len(standardProfileCreationOrder))
	for i, name := range standardProfileCreationOrder {
		positions[name] = append(positions[name], i)
	}
	order := make(map[string]int, len(ids))
	for _, id := range ids {
		order[id] = len(standardProfileCreationOrder)
		if !locallySeededID(id) {
			continue
		}
		name := ProfileName(record(ID(id)))
		if free := positions[name]; len(free) != 0 {
			order[id], positions[name] = free[0], free[1:]
		}
	}
	slices.SortStableFunc(ids, func(a, b string) int { return cmp.Compare(order[a], order[b]) })
}
