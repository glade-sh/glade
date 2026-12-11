package storage

import (
	"maps"
	"net/url"
	"slices"
)

// SiteDetailReadView derives details from the current Visualforce Sites.
// Saved details keep their supplied fields and replace the derived row for
// their Site.
func SiteDetailReadView(org *OrgState) *OrgState {
	if org == nil || org.siteDetailMaterialized {
		return org
	}
	const targetName = "SiteDetail"
	target, exists := org.Objects[targetName]
	siteRows := org.Objects["Site"].Records
	sites := make(map[ID]ID)
	for id, site := range siteRows {
		key := IDIdentityKey(id)
		previous, found := sites[key]
		if site.Fields["SiteType"].String == "Visualforce" && (!found ||
			siteRows[previous].System.IsDeleted && !site.System.IsDeleted ||
			siteRows[previous].System.IsDeleted == site.System.IsDeleted && id < previous) {
			sites[key] = id
		}
	}
	if len(sites) == 0 && (exists || !org.HasFeatureReadOnly("Sites")) {
		return org
	}
	if !exists {
		// A project can contain deployed Sites without a stored SiteDetail table.
		completeStandardObjectDefinition(&target.Definition, targetName, org.ResolvedFeaturesReadOnly())
	}
	records := cloneRecordMap(target.Records)
	if records == nil {
		records = make(map[ID]Record, len(sites))
	}
	usedIDs := make(map[ID]bool, len(records))
	covered := make(map[ID]bool, len(sites))
	for id, detail := range records {
		usedIDs[IDIdentityKey(id)] = true
		key := siteDetailKey(detail)
		siteID, deployed := sites[key]
		if !deployed || detail.System.IsDeleted && !siteRows[siteID].System.IsDeleted {
			continue
		}
		covered[key] = true
		for field, value := range siteDetailFields(key, siteRows[siteID]) {
			if _, supplied := detail.Fields[field]; !supplied && !detail.HasExplicitNull(field) {
				detail.Fields[field] = value
			}
		}
	}
	// Derived record IDs follow the Site so repeated reads agree.
	for _, key := range slices.Sorted(maps.Keys(sites)) {
		if covered[key] {
			continue
		}
		site := siteRows[sites[key]]
		var id ID
		if len(key) == 15 {
			id = ID(ID18(target.Definition.KeyPrefix + string(key[3:])))
		}
		for sequence := uint64(1); id == "" || usedIDs[IDIdentityKey(id)]; sequence++ {
			id = ID(ID18(target.Definition.KeyPrefix + leftPadBase36(sequence, 12)))
		}
		usedIDs[IDIdentityKey(id)] = true
		records[id] = Record{ID: id, Object: targetName, System: site.System, Fields: siteDetailFields(key, site)}
	}
	out := *org
	out.siteDetailMaterialized = true
	out.Objects = make(map[string]ObjectState, len(org.Objects)+1)
	maps.Copy(out.Objects, org.Objects)
	target.SetRecords(records)
	target.Indexes = nil
	target.RecordsShared, target.IndexesShared = false, false
	out.Objects[targetName] = target
	return &out
}

// Imports can store the durable key as text or as an ID.
func siteDetailKey(detail Record) ID {
	key := detail.Fields["DurableId"]
	if key.Kind == ValueID {
		return IDIdentityKey(key.ID)
	}
	return IDIdentityKey(ID(key.String))
}

func siteDetailFields(key ID, site Record) map[string]Value {
	prefix := site.Fields["UrlPathPrefix"].String
	if site.HasExplicitNull("UrlPathPrefix") {
		prefix = ""
	}
	return map[string]Value{
		"DurableId":             StringValue(string(key)),
		"SecureUrl":             projectSiteSecureURL(prefix),
		"IsRegistrationEnabled": BooleanValue(false),
	}
}

func projectSiteSecureURL(pathPrefix string) Value {
	secureURL := url.URL{Scheme: "https", Host: "local.glade.example", Path: "/" + pathPrefix}
	return StringValue(secureURL.String())
}
