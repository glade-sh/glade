package storage

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// ProjectPermissionFiles distinguishes a project's grants from the platform seed.
const ProjectPermissionFiles = "gladeProjectPermissionFiles"

//go:embed seeddata/permission_inventory.json
var standardPermissionInventoryJSON []byte

type capturedPermissionInventory struct {
	Licenses []struct {
		Kind, Name, Key string
	} `json:"licenses"`
	PermissionSets []struct {
		Name, Label, Type, Namespace, Profile string
		UserType                              string
		Custom, APIOnly, ModifyAll, ViewAll   bool
		License                               int
		// Enabled lists the other true checkboxes of a set, when captured.
		Enabled []string
	} `json:"permissionSets"`
	profileSets map[string][]ID
}

var loadStandardPermissionInventory = sync.OnceValue(func() capturedPermissionInventory {
	var inventory capturedPermissionInventory
	if err := json.Unmarshal(standardPermissionInventoryJSON, &inventory); err != nil {
		panic("invalid embedded permission inventory: " + err.Error())
	}
	inventory.profileSets = make(map[string][]ID)
	for i, set := range inventory.PermissionSets {
		if set.Profile != "" {
			inventory.profileSets[set.Profile] = append(inventory.profileSets[set.Profile], seededInventoryID("0PS", i+1))
		}
	}
	return inventory
})

// IsSeededProfile reports whether the seed ships a permission set for this exact profile name.
func IsSeededProfile(name string) bool {
	return len(loadStandardPermissionInventory().profileSets[name]) != 0
}

// seededInventoryID names a row of the captured standard inventory. The body
// "0j0000G" sorts after counter-style fixture IDs (body 0000...) and before
// runtime IDs (body offset 36^11, first digit 1, uppercase base36), so the
// unordered Id order matches native: standard rows precede rows a test
// creates. The lowercase j never occurs in a generated ID, so it cannot
// collide with either.
func seededInventoryID(prefix string, n int) ID {
	return ID(fmt.Sprintf("%s0j0000G%05d", prefix, n))
}

// ApplyProfilePermissionSetNameLabels selects the later Developer inventory
// on a private test org. Only the differing stock labels are replaced.
func ApplyProfilePermissionSetNameLabels(org *OrgState) {
	sets, _ := EnsureMutableObjectRecords(org, "PermissionSet")
	if sets == nil {
		return
	}
	for i, seed := range loadStandardPermissionInventory().PermissionSets {
		label, ok := strings.CutPrefix(seed.Name, "X")
		if seed.Profile == "" || !ok || label == seed.Label {
			continue
		}
		id := seededInventoryID("0PS", i+1)
		set := sets.Records[id]
		if set.Fields["Name"].String == seed.Name && set.Fields["Label"].String == seed.Label && set.Fields["IsOwnedByProfile"].Boolean {
			set = set.Clone()
			set.Fields["Label"] = StringValue(label)
			sets.PutRecord(id, set)
		}
	}
	RebuildObjectIndexes(org, "PermissionSet")
}

// seedStandardPermissionInventory installs the captured Developer Edition
// inventory. License and profile relationships are local, not captured IDs.
func seedStandardPermissionInventory(org *OrgState) map[string]ID {
	inventory := loadStandardPermissionInventory()
	// ensureDefaultPackageLicenses installs the PermissionSetLicense object.
	// Default setup licenses and profiles keep their counter-style identities.
	ensureDefaultCommunityLicense(org)
	ensureDefaultPackageLicenses(org)
	licenseIDs := make([]ID, len(inventory.Licenses))
	usedLicenses := map[ID]bool{}
	for i, license := range inventory.Licenses {
		state := org.Objects[license.Kind]
		nameField, keyField := "Name", "LicenseDefinitionKey"
		prefix := "100"
		if license.Kind == "PermissionSetLicense" {
			nameField, keyField, prefix = "MasterLabel", "DeveloperName", "0PL"
		}
		ids := make([]ID, 0, len(state.Records))
		for id := range state.Records {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			record := state.Records[id]
			key, _ := record.GetField(keyField)
			if !usedLicenses[id] && strings.EqualFold(key.String, license.Key) {
				licenseIDs[i] = id
				break
			}
		}
		if licenseIDs[i] == "" {
			licenseIDs[i] = ID(seededInventoryID(prefix, i+1))
			putSeedRecord(org, license.Kind, Record{ID: licenseIDs[i], Object: license.Kind, Fields: map[string]Value{nameField: StringValue(license.Name), keyField: StringValue(license.Key)}})
		}
		usedLicenses[licenseIDs[i]] = true
	}
	profileSets := map[string]ID{}
	usedProfiles := map[ID]bool{}
	profileRecordsChanged := false
	for i, seed := range inventory.PermissionSets {
		id := ID(seededInventoryID("0PS", i+1))
		fields := map[string]Value{
			"Name": StringValue(seed.Name), "Label": StringValue(seed.Label), "Type": StringValue(seed.Type),
			"IsCustom": BooleanValue(seed.Custom), "IsOwnedByProfile": BooleanValue(seed.Profile != ""),
			"PermissionsApiUserOnly": BooleanValue(seed.APIOnly), "PermissionsModifyAllData": BooleanValue(seed.ModifyAll),
			"PermissionsViewAllData": BooleanValue(seed.ViewAll), "LicenseId": IDValue(licenseIDs[seed.License]),
			"NamespacePrefix": NullValue(), "PermissionSetGroupId": NullValue(),
		}
		for _, field := range seed.Enabled {
			fields[field] = BooleanValue(true)
		}
		if seed.Namespace != "" {
			fields["NamespacePrefix"] = StringValue(seed.Namespace)
		}
		if seed.Profile == "" {
			// An existing standard set (for example one imported from an org)
			// keeps its own identity; seeding never adds a second row.
			if existing, ok := findNamedPermissionSet(org, seed.Name, seed.Namespace); ok {
				id = existing
			}
		}
		if seed.Profile != "" {
			profiles := org.Objects["Profile"].Records
			ids := make([]ID, 0, len(profiles))
			for profileID := range profiles {
				ids = append(ids, profileID)
			}
			sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
			var profileID ID
			for _, candidate := range ids {
				if !usedProfiles[candidate] && ProfileName(profiles[candidate]) == seed.Profile {
					profileID = candidate
					break
				}
			}
			if profileID == "" {
				profileID = ID(seededInventoryID("00e", i+1))
				putSeedRecord(org, "Profile", Record{ID: profileID, Object: "Profile", Fields: map[string]Value{"Name": StringValue(seed.Profile), "UserLicenseId": IDValue(licenseIDs[seed.License])}})
				profileRecordsChanged = true
			} else if CapturedProfileInventoryShape(org.Features) {
				profile := profiles[profileID]
				if untouchedBootstrapProfile(profileID, profile) && !IDsEqual(profile.Fields["UserLicenseId"].ID, licenseIDs[seed.License]) {
					// Repair only an untouched reserved bootstrap profile. User edits
					// and profiles outside the captured shapes keep their license.
					mutable, _ := EnsureMutableObjectRecords(org, "Profile")
					profile = mutable.Records[profileID].Clone()
					profile.Fields["UserLicenseId"] = IDValue(licenseIDs[seed.License])
					mutable.PutRecord(profileID, profile)
					profileRecordsChanged = true
				}
			}
			// Imported profiles can supply or explicitly clear their own UserType.
			profile := org.Objects["Profile"].Records[profileID]
			if _, supplied := profile.GetField("UserType"); seed.UserType != "" && !supplied && !profile.HasExplicitNull("UserType") {
				putSeedRecord(org, "Profile", Record{ID: profileID, Object: "Profile", Fields: map[string]Value{"UserType": StringValue(seed.UserType)}})
				profileRecordsChanged = true
			}
			usedProfiles[profileID] = true
			fields["ProfileId"] = IDValue(profileID)
			if seed.Name == "" {
				fields["Name"], fields["Label"] = StringValue("X"+ID18(string(profileID))), StringValue(ID18(string(profileID)))
			}
			applyCapturedProfilePermissions(fields, seed.Profile)
			if seed.Profile == "System Administrator" {
				fields["PermissionsInstallPackaging"] = BooleanValue(true)
				profile := org.Objects["Profile"].Records[profileID]
				if len(profile.ExplicitNulls) == 0 {
					defaults := make(map[string]Value)
					for _, field := range developerAdditionalAdministratorPermissions {
						if _, present := profile.GetField(field); !present {
							defaults[field] = BooleanValue(true)
						}
					}
					if len(defaults) != 0 && matchesAdministratorSeed(profile, bootstrapProfileSeedFields(profileID)) {
						putSeedRecord(org, "Profile", Record{ID: profileID, Object: "Profile", Fields: defaults})
						profileRecordsChanged = true
					}
				}
				set, exists := org.Objects["PermissionSet"].Records[id]
				if !exists || matchesAdministratorSeed(set, fields) {
					for _, field := range developerAdditionalAdministratorPermissions {
						fields[field] = BooleanValue(true)
					}
				}
				fields = administratorSeedFields(org, "PermissionSet", id, fields)
			}
			profileSets[seed.Profile] = id
		}
		putSeedRecord(org, "PermissionSet", Record{ID: id, Object: "PermissionSet", Fields: fields})
	}
	pruneUncapturedBootstrapProfiles(org)
	if profileRecordsChanged && len(org.Objects["Profile"].Definition.Indexes) != 0 {
		RebuildObjectIndexes(org, "Profile")
	}
	return profileSets
}

// Upgrade just the two reserved records. The ordinary bootstrap seed predates
// the shape-specific grants and supplies the original values for comparison.
func restoreAdministratorGrants(record *Record) bool {
	switch record.Object {
	case "Profile":
		if record.ID != DefaultProfileID {
			return false
		}
	case "PermissionSet":
		profile, _ := record.GetField("ProfileId")
		if !IDsEqual(profile.ID, DefaultProfileID) {
			return false
		}
	default:
		return false
	}
	changed := false
	for _, field := range developerAdditionalAdministratorPermissions {
		if _, present := record.GetField(field); present {
			continue
		}
		if !changed {
			original := seededPlatformOrg().Objects[record.Object].Records[record.ID]
			if !matchesAdministratorSeed(*record, original.Fields) {
				return false
			}
		}
		record.Fields[field] = BooleanValue(true)
		changed = true
	}
	return changed
}

// Preserve stored administrator settings during permission inventory migration.
// Permission readers use canonical keys for profile ownership. Move only a
// unique stored alias and leave explicit nulls and ambiguous keys alone.
func administratorSeedFields(org *OrgState, object string, id ID, defaults map[string]Value) map[string]Value {
	stored, exists := org.Objects[object].Records[id]
	if !exists {
		return defaults
	}
	var migrated bool
	for field := range defaults {
		if _, exact := stored.Fields[field]; exact {
			continue
		}
		if stored.HasExplicitNull(field) {
			delete(defaults, field)
			continue
		}
		alias, ambiguous := uniqueStoredFieldAlias(stored, field)
		if ambiguous {
			// Preserve the stored spellings. Only the reserved profile's
			// identity has a canonical fallback independent of those values.
			if object != "Profile" || field != "Name" {
				delete(defaults, field)
			}
			continue
		}
		if alias != "" {
			if !migrated {
				stored = stored.Clone()
				migrated = true
			}
			stored.Fields[field] = stored.Fields[alias]
			delete(stored.Fields, alias)
		}
	}
	if migrated {
		state, _ := EnsureMutableObjectRecords(org, object)
		state.PutRecord(id, stored)
	}
	return defaults
}

// ProfileName resolves the identity used for profile-owned permission sets and
// user permission checks. Imported rows may have a single legacy spelling.
func ProfileName(profile Record) string {
	value, exact := profile.Fields["Name"]
	if !exact {
		key, _ := uniqueStoredFieldAlias(profile, "Name")
		if key == "" || profile.HasExplicitNull("Name") {
			return ""
		}
		value = profile.Fields[key]
	}
	if value.Kind == ValueString {
		return value.String
	}
	return ""
}

func uniqueStoredFieldAlias(record Record, field string) (alias string, ambiguous bool) {
	for key := range record.Fields {
		if strings.EqualFold(key, field) {
			if alias != "" {
				return "", true
			}
			alias = key
		}
	}
	return alias, false
}

// A legacy administrator can lack newer defaults. Compare the original fields
// by Apex field name and count every stored key so ambiguous or edited records
// cannot qualify for additional grants.
func matchesAdministratorSeed(stored Record, defaults map[string]Value) bool {
	if defaults == nil || stored.System.IsDeleted || len(stored.ExplicitNulls) != 0 {
		return false
	}
	matched := 0
	for field, expected := range defaults {
		if slices.Contains(developerAdditionalAdministratorPermissions, field) {
			continue // counted below, where a missing one is allowed
		}
		value, present := stored.GetField(field)
		if !present && stored.Object == "PermissionSet" && field == fieldServiceAccessPermission {
			continue
		}
		if !present || !reflect.DeepEqual(value, expected) {
			return false
		}
		matched++
	}
	for _, field := range developerAdditionalAdministratorPermissions {
		if value, present := stored.GetField(field); present && value.Kind == ValueBoolean && value.Boolean {
			matched++
		}
	}
	return matched == len(stored.Fields)
}

// Describes show default restrictions even where the profile inventory has
// no FieldPermissions row. Keep them separate from queryable junctions.
// NATIVE restricted_user_routes/org.tsv, base and assigned states.
//
//go:embed seeddata/profile_field_defaults.json
var profileFieldDefaultsJSON []byte

type profileFieldKey struct{ profile, object, field string }

var profileFieldReadOnly = func() map[profileFieldKey]bool {
	var rows []struct {
		Profiles         []string
		Object           string
		Hidden, ReadOnly []string
	}
	if err := json.Unmarshal(profileFieldDefaultsJSON, &rows); err != nil {
		panic("invalid embedded profile field defaults: " + err.Error())
	}
	defaults := make(map[profileFieldKey]bool)
	for _, row := range rows {
		for _, profile := range row.Profiles {
			key := profileFieldKey{profile: profile, object: strings.ToLower(row.Object)}
			for _, field := range row.Hidden {
				key.field = strings.ToLower(field)
				defaults[key] = false
			}
			for _, field := range row.ReadOnly {
				key.field = strings.ToLower(field)
				defaults[key] = true
			}
		}
	}
	return defaults
}()

// ProfileFieldNeedsGrant reports when access requires an explicit live grant.
func ProfileFieldNeedsGrant(profile, object, field string, write bool) bool {
	readOnly, restricted := profileFieldReadOnly[profileFieldKey{profile, strings.ToLower(object), strings.ToLower(field)}]
	return restricted && (write || !readOnly)
}

//go:embed seeddata/profile_field_permissions.json
var standardProfileFieldPermissionsJSON []byte

type capturedProfileFieldPermission struct {
	Profile, Object, Field string
	Read, Edit             bool
}

var loadStandardProfileFieldPermissions = sync.OnceValue(func() []capturedProfileFieldPermission {
	var rows []capturedProfileFieldPermission
	if err := json.Unmarshal(standardProfileFieldPermissionsJSON, &rows); err != nil {
		panic("invalid embedded profile field permissions: " + err.Error())
	}
	return rows
})

// seedStandardProfileFieldPermissions materializes the queried default field
// junctions for the two captured built-in profiles.
//
// On a reseed, a Standard User row this seed put earlier that is now missing
// stays missing while the org still holds any other Standard User row of this
// seed: a deployed Standard User entry that is neither readable nor editable
// removes the row, whatever rows of the object remain. Native rows, APIs
// 50.0, 62.0 and 68.0: standard_user_unreadable_field_reseed (Account.Phone,
// Lead.Title), standard_profile_field_reseed_edges (Contact.Fax,
// Contact.HomePhone, all eight seeded Product2 fields). A removed System
// Administrator row, and every Standard User row of an org that holds none of
// them, are seeded again as before; no native row covers those.
func seedStandardProfileFieldPermissions(org *OrgState, parents map[string]ID) {
	rows := loadStandardProfileFieldPermissions()
	existing := org.Objects["FieldPermissions"].Records
	seededProfiles := map[string]bool{}
	for i, row := range rows {
		if row.Profile != "Standard User" {
			continue
		}
		if _, present := existing[ID(seededInventoryID("0FP", i+1))]; present {
			seededProfiles[row.Profile] = true
		}
	}
	for i, row := range rows {
		id := ID(seededInventoryID("0FP", i+1))
		if seededProfiles[row.Profile] {
			if _, present := existing[id]; !present {
				continue
			}
		}
		putSeedRecord(org, "FieldPermissions", Record{ID: id, Object: "FieldPermissions", Fields: map[string]Value{
			"ParentId": IDValue(parents[row.Profile]), "SobjectType": StringValue(row.Object), "Field": StringValue(row.Field),
			"PermissionsRead": BooleanValue(row.Read), "PermissionsEdit": BooleanValue(row.Edit),
		}})
	}
}

type seededProfileFieldRowKey struct{ profile, field string }

var seededProfileFieldRowIndex = sync.OnceValue(func() map[seededProfileFieldRowKey]ID {
	index := map[seededProfileFieldRowKey]ID{}
	for i, row := range loadStandardProfileFieldPermissions() {
		index[seededProfileFieldRowKey{row.Profile, strings.ToLower(row.Field)}] = ID(seededInventoryID("0FP", i+1))
	}
	return index
})

// StandardProfileSeededFieldRowRemoved reports that the org no longer holds
// the seed's field row for profile and object.field although it holds another
// row of that profile's seed: a deployed profile entry that is neither
// readable nor editable removed it (see seedStandardProfileFieldPermissions).
// Fields the seed does not list, and orgs without the profile's seed, report
// false.
func StandardProfileSeededFieldRowRemoved(org *OrgState, profile, object, field string) bool {
	if org == nil {
		return false
	}
	index := seededProfileFieldRowIndex()
	id, seeded := index[seededProfileFieldRowKey{profile, strings.ToLower(object + "." + field)}]
	if !seeded {
		return false
	}
	records := org.Objects["FieldPermissions"].Records
	if _, present := records[id]; present {
		return false
	}
	for key, other := range index {
		if key.profile != profile {
			continue
		}
		if _, present := records[other]; present {
			return true
		}
	}
	return false
}

// deployedProfileFieldDenials is the FieldPermissions definition metadata key
// that lists "profile|object.field" entries, lower case and comma separated.
const deployedProfileFieldDenials = "__glade_deployed_profile_field_denials"

func deployedProfileFieldDenialEntry(profile, object, field string) string {
	return strings.ToLower(profile + "|" + object + "." + field)
}

// RecordDeployedProfileFieldDenial records that a deployed profile file lists
// object.field neither readable nor editable while the profile-owned set
// keeps its row. See DeployedProfileFieldDenied.
func RecordDeployedProfileFieldDenial(org *OrgState, profile, object, field string) {
	if org == nil || DeployedProfileFieldDenied(org, profile, object, field) {
		return
	}
	if _, ok := EnsureMutableObjectDefinition(org, "FieldPermissions"); !ok {
		return
	}
	state := org.Objects["FieldPermissions"]
	// Clone shares the metadata map; copy it before writing.
	state.Definition.Metadata = maps.Clone(state.Definition.Metadata)
	if state.Definition.Metadata == nil {
		state.Definition.Metadata = make(map[string]string)
	}
	entries := state.Definition.Metadata[deployedProfileFieldDenials]
	if entries != "" {
		entries += ","
	}
	state.Definition.Metadata[deployedProfileFieldDenials] = entries + deployedProfileFieldDenialEntry(profile, object, field)
	org.Objects["FieldPermissions"] = state
}

// DeployedProfileFieldDenied reports a denial RecordDeployedProfileFieldDenial
// recorded for profile and object.field.
func DeployedProfileFieldDenied(org *OrgState, profile, object, field string) bool {
	if org == nil {
		return false
	}
	entries := org.Objects["FieldPermissions"].Definition.Metadata[deployedProfileFieldDenials]
	if entries == "" {
		return false
	}
	want := deployedProfileFieldDenialEntry(profile, object, field)
	for _, entry := range strings.Split(entries, ",") {
		if entry == want {
			return true
		}
	}
	return false
}

// deployedProfileFieldObjects is the FieldPermissions definition metadata key
// that lists "set/object" entries, comma separated.
const deployedProfileFieldObjects = "__glade_deployed_profile_field_objects"

// RecordDeployedProfileFields records that a deployed profile file lists a field
// of object that has a stock row in set.
func RecordDeployedProfileFields(org *OrgState, set ID, object string) {
	if org == nil || DeployedProfileListsFields(org, set, object) {
		return
	}
	if _, ok := EnsureMutableObjectDefinition(org, "FieldPermissions"); !ok {
		return
	}
	state := org.Objects["FieldPermissions"]
	// Clone shares the metadata map; copy it before writing.
	state.Definition.Metadata = maps.Clone(state.Definition.Metadata)
	if state.Definition.Metadata == nil {
		state.Definition.Metadata = make(map[string]string)
	}
	entry := string(set) + "/" + strings.ToLower(object)
	if held := state.Definition.Metadata[deployedProfileFieldObjects]; held != "" {
		entry = held + "," + entry
	}
	state.Definition.Metadata[deployedProfileFieldObjects] = entry
	org.Objects["FieldPermissions"] = state
}

// DeployedProfileListsFields reports what RecordDeployedProfileFields recorded.
func DeployedProfileListsFields(org *OrgState, set ID, object string) bool {
	entries := org.Objects["FieldPermissions"].Definition.Metadata[deployedProfileFieldObjects]
	return entries != "" && slices.Contains(strings.Split(entries, ","), string(set)+"/"+strings.ToLower(object))
}

// LaterStockFieldRow reports a row of seedStandardPermissionSetRows, which
// Glade 0.4.3 did not hold.
func LaterStockFieldRow(id ID) bool {
	return len(id) == 15 && id >= seededInventoryID("0FP", firstStandardSetRow) && id <= seededInventoryID("0FP", 99999)
}

// deployedProfileObjects is the ObjectPermissions definition metadata key that
// lists what deployed profile files gave the sets of shipped profiles in place
// of stock rows: "set/index=flags" entries, comma separated, where index is the
// place of the stock row in the inventory and flags has one digit a flag.
const deployedProfileObjects = "__glade_deployed_profile_objects"

type deployedProfileObject struct {
	set   ID
	stock int
}

func deployedProfileObjectFlags(org *OrgState) map[deployedProfileObject][6]bool {
	listed := map[deployedProfileObject][6]bool{}
	text := org.Objects["ObjectPermissions"].Definition.Metadata[deployedProfileObjects]
	for text != "" {
		var entry string
		entry, text, _ = strings.Cut(text, ",")
		key, digits, _ := strings.Cut(entry, "=")
		set, index, _ := strings.Cut(key, "/")
		stock, err := strconv.Atoi(index)
		if err != nil || stock < 0 || stock >= len(loadStandardProfileObjectPermissions()) {
			continue
		}
		var flags [6]bool
		for i := range min(len(digits), len(flags)) {
			flags[i] = digits[i] == '1'
		}
		listed[deployedProfileObject{ID(set), stock}] = flags
	}
	return listed
}

// DeployProfileObjectPermission gives the set of a shipped profile the
// permissions a deployed file lists for an object, in place of the stock row,
// and records them, so that every later seed keeps them. The row is the stock
// row with the deployed flags; without read access there is none.
//
// It reports false, and changes nothing, for an object without a stock row and
// where Glade 0.4.3 let the stock row win over the file and no capture says
// otherwise: with a namespace, and for the administrator.
//
// NATIVE deployed_profile_object_access/org.tsv o0 to o2 istest 50.0-68.0
func DeployProfileObjectPermission(org *OrgState, profile string, set ID, object string, flags [6]bool) bool {
	if org == nil || set == "" {
		return false
	}
	stock := slices.IndexFunc(loadStandardProfileObjectPermissions(), func(row capturedProfileObjectPermission) bool {
		return row.Profile == profile && strings.EqualFold(row.Object, object)
	})
	if stock < 0 || loadStandardProfileObjectPermissions()[stock].earlier() && !deployedProfileCaptured(org, profile) {
		return false
	}
	if _, ok := EnsureMutableObjectDefinition(org, "ObjectPermissions"); !ok {
		return false
	}
	listed := deployedProfileObjectFlags(org)
	listed[deployedProfileObject{set, stock}] = flags
	entries := make([]string, 0, len(listed))
	for key, held := range listed {
		digits := []byte("000000")
		for i, flag := range held {
			if flag {
				digits[i] = '1'
			}
		}
		entries = append(entries, fmt.Sprintf("%s/%d=%s", key.set, key.stock, digits))
	}
	sort.Strings(entries)
	state, _ := EnsureMutableObjectRecords(org, "ObjectPermissions")
	// Clone shares the metadata map; copy it before writing.
	state.Definition.Metadata = maps.Clone(state.Definition.Metadata)
	if state.Definition.Metadata == nil {
		state.Definition.Metadata = make(map[string]string)
	}
	state.Definition.Metadata[deployedProfileObjects] = strings.Join(entries, ",")
	for id, record := range state.Records {
		if record.Fields["ParentId"].ID == set && strings.EqualFold(record.Fields["SobjectType"].String, object) {
			state.DeleteRecord(id)
		}
	}
	org.Objects["ObjectPermissions"] = *state
	seedStandardProfileObjectPermissions(org, map[string]ID{profile: set})
	return true
}

// deployedProfileCaptured reports whether the native rows of deployed profile
// files cover the profile: a project without a namespace, any shipped profile
// but the administrator, whose access its file does not reduce.
func deployedProfileCaptured(org *OrgState, profile string) bool {
	return org.Namespace == "" && profile != "System Administrator"
}

// ObjectPermissionView says which callers an object permission counts for, and
// with which flags.
type ObjectPermissionView struct {
	// Access names the callers a stock row was captured for, when not all.
	Access string
	// Deployed marks what a deployed file gave in place of a stock row, and
	// Denied an object it lists without read access, which has no row.
	Deployed, Denied bool
	// Earlier holds the stock flags Glade 0.4.3 kept against the file. Callers
	// no capture covers still have them.
	Earlier map[string]Value
}

func deployedObjectPermissionView(stock int, flags [6]bool) ObjectPermissionView {
	view := ObjectPermissionView{Deployed: true, Denied: !flags[0]}
	if row := loadStandardProfileObjectPermissions()[stock]; row.earlier() {
		view.Earlier = objectPermissionFlagFields(row.Flags)
	}
	return view
}

// ObjectPermissionViewOf returns the view of a row of the org. A row that is
// not a stock row, or has other flags than the seed or the deployed file gave
// it, counts as it is for every caller.
func ObjectPermissionViewOf(org *OrgState, record Record) ObjectPermissionView {
	stock, ok := stockObjectPermissionsByID()[record.ID]
	if !ok {
		return ObjectPermissionView{}
	}
	row := loadStandardProfileObjectPermissions()[stock]
	parent, _ := record.GetField("ParentId")
	if flags, deployed := deployedProfileObjectFlags(org)[deployedProfileObject{parent.ID, stock}]; deployed {
		if !objectPermissionHasFlags(record, flags) {
			return ObjectPermissionView{}
		}
		view := deployedObjectPermissionView(stock, flags)
		view.Denied = false // The row itself says so.
		return view
	}
	if row.Access == "" || !objectPermissionHasFlags(record, row.Flags) {
		return ObjectPermissionView{}
	}
	return ObjectPermissionView{Access: row.Access}
}

// DeniedProfileObject is an object a deployed profile file lists without read
// access.
type DeniedProfileObject struct {
	Set    ID
	Object string
	View   ObjectPermissionView
}

// DeniedProfileObjects lists the denied objects the sets hold no stock row for.
func DeniedProfileObjects(org *OrgState) []DeniedProfileObject {
	var denied []DeniedProfileObject
	state := org.Objects["ObjectPermissions"]
	if state.Definition.Metadata[deployedProfileObjects] == "" {
		return nil
	}
	for key, flags := range deployedProfileObjectFlags(org) {
		if _, held := state.Records[stockObjectPermissionID(key.stock)]; !held && !flags[0] {
			denied = append(denied, DeniedProfileObject{key.set, loadStandardProfileObjectPermissions()[key.stock].Object, deployedObjectPermissionView(key.stock, flags)})
		}
	}
	return denied
}

func findNamedPermissionSet(org *OrgState, name, namespace string) (ID, bool) {
	var found ID
	for id, record := range org.Objects["PermissionSet"].Records {
		if record.Fields["IsOwnedByProfile"].Boolean || record.Fields["Name"].String != name || record.Fields["NamespacePrefix"].String != namespace {
			continue
		}
		if found == "" || id < found {
			found = id
		}
	}
	return found, found != ""
}

// migrateLegacyPermissionInventory repoints rows persisted by earlier builds,
// which seeded counter-style permission set IDs, to the captured inventory.
// Only rows whose ID and identity both match the former seed are migrated.
// Every field in the org that references PermissionSet is repointed. The two
// synthetic sets (GladeBaseline, Proving_With_User_Mode_Works) have no native
// equivalent: they are dropped when nothing references them and kept otherwise,
// so assignments and setup-entity grants a user created on them survive.
func migrateLegacyPermissionInventory(org *OrgState, profileSets map[string]ID) {
	permissionSets := org.Objects["PermissionSet"]
	sets := permissionSets.Records
	remap := map[ID]ID{}
	synthetic := map[ID]bool{}
	for i := 1; i <= 11; i++ {
		legacy := ID(fmt.Sprintf("0PS%012d", i))
		record, ok := sets[legacy]
		if !ok {
			continue
		}
		name := record.Fields["Name"].String
		switch {
		case i == 1 && name == "GladeBaseline", i == 2 && name == "Proving_With_User_Mode_Works":
			synthetic[legacy] = true
		case i == 11 && name == "CommerceUser" && record.Fields["NamespacePrefix"].String == "":
			if target, ok := findNamedPermissionSet(org, "CommerceUser", "force"); ok {
				remap[legacy] = target
			}
		case i >= 3 && i <= 10 && record.Fields["IsOwnedByProfile"].Boolean:
			profile := org.Objects["Profile"].Records[record.Fields["ProfileId"].ID]
			if target, ok := profileSets[profile.Fields["Name"].String]; ok && name == "X"+string(record.Fields["ProfileId"].ID) {
				remap[legacy] = target
			}
		}
	}
	if len(remap) == 0 && len(synthetic) == 0 {
		return
	}
	references := permissionSetReferenceFields(org)
	referenced := map[ID]bool{}
	for _, reference := range references {
		for _, record := range org.Objects[reference.object].Records {
			if parent, ok := legacyPermissionSetID(record.Fields[reference.field], synthetic); ok {
				referenced[parent] = true
			}
		}
	}
	permissionSets = mutableSeedObject(org, "PermissionSet")
	for legacy := range synthetic {
		if !referenced[legacy] {
			permissionSets.DeleteRecord(legacy)
		}
	}
	for legacy := range remap {
		permissionSets.DeleteRecord(legacy)
	}
	for _, reference := range references {
		state := org.Objects[reference.object]
		touched := false
		for _, record := range state.Records {
			if _, ok := legacyPermissionSetID(record.Fields[reference.field], remap); ok {
				touched = true
				break
			}
		}
		if !touched {
			continue
		}
		// Runtime clones share these rows; copy them before the rewrite.
		state = mutableSeedObject(org, reference.object)
		assigned := map[string]bool{}
		if reference.object == "PermissionSetAssignment" {
			for _, record := range state.Records {
				assigned[string(record.Fields["AssigneeId"].ID)+"/"+string(record.Fields["PermissionSetId"].ID)] = true
			}
		}
		for id, record := range state.Records {
			legacy, ok := legacyPermissionSetID(record.Fields[reference.field], remap)
			if !ok {
				continue
			}
			target := remap[legacy]
			if reference.object == "PermissionSetAssignment" && assigned[string(record.Fields["AssigneeId"].ID)+"/"+string(target)] {
				state.DeleteRecord(id)
				continue
			}
			record.Fields[reference.field] = IDValue(target)
			state.PutRecord(id, record)
		}
	}
	// The former seed gave the Marketing User Account row PermissionsDelete
	// false. The native profile_account_contact_rows capture says true.
	if record, ok := org.Objects["ObjectPermissions"].Records["110000000000006"]; ok {
		marketing, seeded := profileSets["Marketing User"]
		if seeded && !ObjectPermissionViewOf(org, record).Deployed && IDsEqual(record.Fields["ParentId"].ID, marketing) && strings.EqualFold(record.Fields["SobjectType"].String, "Account") {
			if value, ok := record.Fields["PermissionsDelete"]; ok && value.Kind == ValueBoolean && !value.Boolean {
				objectPermissions := mutableSeedObject(org, "ObjectPermissions")
				record = objectPermissions.Records["110000000000006"]
				record.Fields["PermissionsDelete"] = BooleanValue(true)
				objectPermissions.PutRecord("110000000000006", record)
			}
		}
	}
}

type permissionSetReference struct {
	object, field string
}

// permissionSetReferenceFields lists every field of the org whose lookup
// targets PermissionSet (PermissionSetAssignment.PermissionSetId, the ParentId
// of ObjectPermissions, FieldPermissions, SetupEntityAccess and
// PermissionSetTabSetting, PermissionSetGroupComponent.PermissionSetId, ...).
func permissionSetReferenceFields(org *OrgState) []permissionSetReference {
	var references []permissionSetReference
	for objectName, state := range org.Objects {
		if len(state.Records) == 0 || strings.EqualFold(objectName, "PermissionSet") {
			continue
		}
		for fieldName, field := range state.Definition.Fields {
			if field.Type != FieldReference || !referencesObject(field.ReferenceTo, "PermissionSet") {
				continue
			}
			references = append(references, permissionSetReference{object: objectName, field: fieldName})
		}
	}
	sort.Slice(references, func(i, j int) bool {
		if references[i].object != references[j].object {
			return references[i].object < references[j].object
		}
		return references[i].field < references[j].field
	})
	return references
}

// legacyPermissionSetID returns the legacy key a reference value names, for
// 15- or 18-character forms.
func legacyPermissionSetID[T any](value Value, legacy map[ID]T) (ID, bool) {
	if value.Kind != ValueID && value.Kind != ValueString {
		return "", false
	}
	text := string(value.ID)
	if text == "" {
		text = value.String
	}
	if len(text) > 15 {
		text = text[:15]
	}
	if _, ok := legacy[ID(text)]; ok {
		return ID(text), true
	}
	return "", false
}

//go:embed seeddata/profile_object_permissions.json
var standardProfileObjectPermissionsJSON []byte

//go:embed seeddata/object_permission_requirements.json
var objectPermissionRequirementsJSON []byte

type capturedObjectPermissionRequirement struct {
	Object    string
	Method    string
	UserField string
}

var loadObjectPermissionRequirements = sync.OnceValue(func() []capturedObjectPermissionRequirement {
	var rows []capturedObjectPermissionRequirement
	if err := json.Unmarshal(objectPermissionRequirementsJSON, &rows); err != nil {
		panic("invalid embedded object permission requirements: " + err.Error())
	}
	return rows
})

// ObjectPermissionUserField returns a captured user-field prerequisite for an
// object operation, or an empty string when no prerequisite was captured.
func ObjectPermissionUserField(object, method string) string {
	for _, row := range loadObjectPermissionRequirements() {
		if strings.EqualFold(row.Object, object) && strings.EqualFold(row.Method, method) {
			return row.UserField
		}
	}
	return ""
}

type capturedProfileObjectPermission struct {
	Profile, Object string
	// Access names the captured callers whose access follows the row: every
	// caller (empty), the shapes of the istest rows (istest, PfObj), or none,
	// because only the stored row was captured (stored).
	Access string
	// Read, Create, Edit, Delete, ViewAllRecords, ModifyAllRecords.
	Flags [6]bool
}

// earlier reports a row Glade 0.4.3 already held.
func (row capturedProfileObjectPermission) earlier() bool { return row.Access == "" }

func objectPermissionFlagFields(flags [6]bool) map[string]Value {
	return map[string]Value{
		"PermissionsRead": BooleanValue(flags[0]), "PermissionsCreate": BooleanValue(flags[1]),
		"PermissionsEdit": BooleanValue(flags[2]), "PermissionsDelete": BooleanValue(flags[3]),
		"PermissionsViewAllRecords": BooleanValue(flags[4]), "PermissionsModifyAllRecords": BooleanValue(flags[5]),
	}
}

func objectPermissionHasFlags(record Record, flags [6]bool) bool {
	for name, want := range objectPermissionFlagFields(flags) {
		if got, ok := record.GetField(name); !ok || got.Kind != want.Kind || got.Boolean != want.Boolean {
			return false
		}
	}
	return true
}

// firstObjectPermissionIDs are the rows that had an ID before the inventory.
var firstObjectPermissionIDs = map[[2]string]ID{
	{"System Administrator", "Account"}:   "110000000000003",
	{"Standard Platform User", "Account"}: "110000000000004",
	{"Standard User", "Account"}:          "110000000000005",
	{"Marketing User", "Account"}:         "110000000000006",
	{"System Administrator", "Contact"}:   "110000000000007",
	{"Standard User", "Contact"}:          "110000000000008",
}

func stockObjectPermissionID(stock int) ID {
	row := loadStandardProfileObjectPermissions()[stock]
	if id, ok := firstObjectPermissionIDs[[2]string{row.Profile, row.Object}]; ok {
		return id
	}
	return seededInventoryID("110", stock+1)
}

var stockObjectPermissionsByID = sync.OnceValue(func() map[ID]int {
	byID := map[ID]int{}
	for stock := range loadStandardProfileObjectPermissions() {
		byID[stockObjectPermissionID(stock)] = stock
	}
	return byID
})

var loadStandardProfileObjectPermissions = sync.OnceValue(func() []capturedProfileObjectPermission {
	var rows []capturedProfileObjectPermission
	if err := json.Unmarshal(standardProfileObjectPermissionsJSON, &rows); err != nil {
		panic("invalid embedded profile object permissions: " + err.Error())
	}
	return rows
})

// seedStandardProfileObjectPermissions is the one place that creates the rows
// of the profile-owned sets for the objects PermissionableStandardObject names.
// A row holds the captured flags, or those of the deployed profile file that
// lists the object. Append new rows: a row's position gives its ID. Rows already
// seeded for the same parent and object keep their IDs and gain any missing
// flag.
func seedStandardProfileObjectPermissions(org *OrgState, parents map[string]ID) {
	existing := map[string]ID{}
	for id, record := range org.Objects["ObjectPermissions"].Records {
		existing[string(record.Fields["ParentId"].ID)+"/"+record.Fields["SobjectType"].String] = id
	}
	deployed := deployedProfileObjectFlags(org)
	for stock, row := range loadStandardProfileObjectPermissions() {
		parent, ok := parents[row.Profile]
		if !ok {
			continue
		}
		flags, listed := deployed[deployedProfileObject{parent, stock}]
		if !listed {
			flags = row.Flags
		} else if !flags[0] && deployedProfileCaptured(org, row.Profile) {
			continue
		}
		id, found := existing[string(parent)+"/"+row.Object]
		if !found {
			id = stockObjectPermissionID(stock)
		}
		fields := objectPermissionFlagFields(flags)
		fields["ParentId"], fields["SobjectType"] = IDValue(parent), StringValue(row.Object)
		putSeedRecord(org, "ObjectPermissions", Record{ID: id, Object: "ObjectPermissions", Fields: fields})
	}
}

//go:embed seeddata/standard_permission_set_rows.json
var standardPermissionSetRowsJSON []byte

type capturedStandardPermissionSetRows struct {
	Objects []struct {
		Set, Namespace, Object string
		// Read, Create, Edit, Delete, ViewAllRecords, ModifyAllRecords.
		Flags [6]bool
	}
	// LicenseObjects are the rows whose parent is a permission set license
	// (Kind PermissionSetLicense, Key its DeveloperName) or a user license
	// (Kind UserLicense, Key its LicenseDefinitionKey). SOQL lists them from
	// API 63.0.
	LicenseObjects []struct {
		Kind, Key, Name, Object string
		Flags                   [6]bool
	} `json:"licenseObjects"`
	Fields []struct {
		// Set and Namespace name a standard set; Profile names every
		// profile-owned set of that profile instead.
		Set, Namespace, Profile, Object, Field string
		Read, Edit                             bool
	}
}

var loadStandardPermissionSetRows = sync.OnceValue(func() capturedStandardPermissionSetRows {
	var rows capturedStandardPermissionSetRows
	if err := json.Unmarshal(standardPermissionSetRowsJSON, &rows); err != nil {
		panic("invalid embedded standard permission set rows: " + err.Error())
	}
	return rows
})

// firstStandardSetRow numbers the IDs of the rows below, after the inventory's.
const firstStandardSetRow = 1001

// seedStandardPermissionSetRows materializes the captured Account and Contact
// ObjectPermissions and FieldPermissions rows of the standard permission sets,
// and the field rows of the profile-owned sets that the two-profile field seed
// does not cover (standard_permission_set_rows, APIs 50.0 through 68.0). A
// parent and object, or parent and field, that already has a row keeps it. Once
// this seed has put any field row of an object on a profile-owned set, a later
// reseed adds no row for that set and object: a deployed profile removes the
// rows of fields it makes unreadable (deployed_profile_field_permissions).
func seedStandardPermissionSetRows(org *OrgState) {
	rows := loadStandardPermissionSetRows()
	profileSets := loadStandardPermissionInventory().profileSets
	existingObjects := map[string]bool{}
	for _, record := range org.Objects["ObjectPermissions"].Records {
		parent, _ := record.GetField("ParentId")
		object, _ := record.GetField("SobjectType")
		existingObjects[strings.ToLower(string(parent.ID)+"/"+object.String)] = true
	}
	for i, row := range rows.Objects {
		parent, ok := findNamedPermissionSet(org, row.Set, row.Namespace)
		if !ok || existingObjects[strings.ToLower(string(parent)+"/"+row.Object)] {
			continue
		}
		putSeedRecord(org, "ObjectPermissions", Record{ID: seededInventoryID("110", firstStandardSetRow+i), Object: "ObjectPermissions", Fields: map[string]Value{
			"ParentId": IDValue(parent), "SobjectType": StringValue(row.Object),
			"PermissionsRead": BooleanValue(row.Flags[0]), "PermissionsCreate": BooleanValue(row.Flags[1]),
			"PermissionsEdit": BooleanValue(row.Flags[2]), "PermissionsDelete": BooleanValue(row.Flags[3]),
			"PermissionsViewAllRecords": BooleanValue(row.Flags[4]), "PermissionsModifyAllRecords": BooleanValue(row.Flags[5]),
		}})
	}
	seedLicenseObjectPermissions(org, rows, existingObjects)
	existingFields := map[string]bool{}
	fieldRecords := org.Objects["FieldPermissions"].Records
	for _, record := range fieldRecords {
		parent, _ := record.GetField("ParentId")
		field, _ := record.GetField("Field")
		existingFields[strings.ToLower(string(parent.ID)+"/"+field.String)] = true
	}
	type plannedField struct {
		id, parent          ID
		object, field       string
		profile, read, edit bool
	}
	var planned []plannedField
	// seededProfileObjects holds each profile-owned set and object for which
	// a row this seed put earlier is still present.
	seededProfileObjects := map[string]bool{}
	standardSets := map[string]ID{}
	n := firstStandardSetRow
	for _, row := range rows.Fields {
		parents := profileSets[row.Profile]
		if row.Profile == "" {
			key := row.Namespace + "__" + row.Set
			parent, ok := standardSets[key]
			if !ok {
				parent, _ = findNamedPermissionSet(org, row.Set, row.Namespace)
				standardSets[key] = parent
			}
			parents = nil
			if parent != "" {
				parents = []ID{parent}
			}
		}
		for _, parent := range parents {
			id := seededInventoryID("0FP", n)
			n++
			if row.Profile != "" {
				if _, present := fieldRecords[id]; present {
					seededProfileObjects[strings.ToLower(string(parent)+"/"+row.Object)] = true
				}
			}
			if existingFields[strings.ToLower(string(parent)+"/"+row.Field)] {
				continue
			}
			planned = append(planned, plannedField{id: id, parent: parent, object: row.Object, field: row.Field, profile: row.Profile != "", read: row.Read, edit: row.Edit})
		}
	}
	for _, field := range planned {
		if field.profile && seededProfileObjects[strings.ToLower(string(field.parent)+"/"+field.object)] {
			continue
		}
		putSeedRecord(org, "FieldPermissions", Record{ID: field.id, Object: "FieldPermissions", Fields: map[string]Value{
			"ParentId": IDValue(field.parent), "SobjectType": StringValue(field.object), "Field": StringValue(field.field),
			"PermissionsRead": BooleanValue(field.read), "PermissionsEdit": BooleanValue(field.edit),
		}})
	}
}

// seedLicenseObjectPermissions puts the captured license-parented rows. Each
// row finds its license by key; a license the inventory does not hold is put
// with its captured label. A license and object that already has a row keeps
// it.
func seedLicenseObjectPermissions(org *OrgState, rows capturedStandardPermissionSetRows, existingObjects map[string]bool) {
	licenses := map[string]ID{}
	added := 0
	ensured := map[string]bool{}
	for i, row := range rows.LicenseObjects {
		nameField, keyField := "Name", "LicenseDefinitionKey"
		if row.Kind == "PermissionSetLicense" {
			nameField, keyField = "MasterLabel", "DeveloperName"
		}
		lookup := row.Kind + "/" + strings.ToLower(row.Key)
		parent, ok := licenses[lookup]
		if !ok {
			if !ensured[row.Kind] {
				EnsureStandardObject(org, row.Kind)
				ensured[row.Kind] = true
			}
			for id, record := range org.Objects[row.Kind].Records {
				if key, _ := record.GetField(keyField); strings.EqualFold(key.String, row.Key) && (parent == "" || id < parent) {
					parent = id
				}
			}
			for parent == "" {
				// A persisted record with another key may hold the ID; take the next.
				added++
				candidate := seededInventoryID(StandardKeyPrefix(row.Kind), 500+added)
				if _, taken := org.Objects[row.Kind].Records[candidate]; !taken {
					parent = candidate
				}
			}
			if _, seeded := org.Objects[row.Kind].Records[parent]; !seeded {
				putSeedRecord(org, row.Kind, Record{ID: parent, Object: row.Kind, Fields: map[string]Value{
					nameField: StringValue(row.Name), keyField: StringValue(row.Key),
				}})
			}
			licenses[lookup] = parent
		}
		if existingObjects[strings.ToLower(string(parent)+"/"+row.Object)] {
			continue
		}
		putSeedRecord(org, "ObjectPermissions", Record{ID: seededInventoryID("110", 3001+i), Object: "ObjectPermissions", Fields: map[string]Value{
			"ParentId": IDValue(parent), "SobjectType": StringValue(row.Object),
			"PermissionsRead": BooleanValue(row.Flags[0]), "PermissionsCreate": BooleanValue(row.Flags[1]),
			"PermissionsEdit": BooleanValue(row.Flags[2]), "PermissionsDelete": BooleanValue(row.Flags[3]),
			"PermissionsViewAllRecords": BooleanValue(row.Flags[4]), "PermissionsModifyAllRecords": BooleanValue(row.Flags[5]),
		}})
	}
}

func referencesObject(targets []string, want string) bool {
	for _, target := range targets {
		if strings.EqualFold(target, want) {
			return true
		}
	}
	return false
}

// ProfilePermissionSeed is what the deterministic seed gives one standard
// profile: its profile-owned permission set and the ObjectPermissions and
// FieldPermissions rows whose parent is that set or the profile itself.
// ObjectPermissions is keyed by lower-case SobjectType, FieldPermissions by
// lower-case Field.
type ProfilePermissionSeed struct {
	Set               Record
	ObjectPermissions map[string]Record
	FieldPermissions  map[string]Record
}

var seededPlatformOrg = sync.OnceValue(func() *OrgState {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	return &org
})

// SeededProfilePermissions returns the untouched seed state of the named
// standard profile, so a runtime can tell a project override from the seed.
func SeededProfilePermissions(profileName string) (ProfilePermissionSeed, bool) {
	org := seededPlatformOrg()
	var profileID ID
	for id, record := range org.Objects["Profile"].Records {
		if record.Fields["Name"].String == profileName && (profileID == "" || id < profileID) {
			profileID = id
		}
	}
	if profileID == "" {
		return ProfilePermissionSeed{}, false
	}
	var setID ID
	seed := ProfilePermissionSeed{ObjectPermissions: map[string]Record{}, FieldPermissions: map[string]Record{}}
	for id, record := range org.Objects["PermissionSet"].Records {
		if record.Fields["IsOwnedByProfile"].Boolean && IDsEqual(record.Fields["ProfileId"].ID, profileID) {
			setID, seed.Set = id, record.Clone()
			break
		}
	}
	if setID == "" {
		return ProfilePermissionSeed{}, false
	}
	owned := func(record Record) bool {
		parent, ok := record.GetField("ParentId")
		return ok && (IDsEqual(parent.ID, setID) || IDsEqual(parent.ID, profileID))
	}
	for _, record := range org.Objects["ObjectPermissions"].Records {
		if owned(record) {
			object, _ := record.GetField("SobjectType")
			seed.ObjectPermissions[strings.ToLower(object.String)] = record.Clone()
		}
	}
	for _, record := range org.Objects["FieldPermissions"].Records {
		if owned(record) {
			field, _ := record.GetField("Field")
			seed.FieldPermissions[strings.ToLower(field.String)] = record.Clone()
		}
	}
	return seed, true
}

var platformUserSeed = sync.OnceValue(func() ProfilePermissionSeed {
	seed, _ := SeededProfilePermissions("Standard Platform User")
	return seed
})

// PlatformLicenseDefaultFieldAccess returns the field access a Salesforce
// Platform profile has on an object its license opens, where the profile lists
// no field: that of the shipped Standard Platform User.
//
// NATIVE L2Desc.p1 L2Desc.p8 custom_profile_access/org.tsv istest 50.0-68.0
func PlatformLicenseDefaultFieldAccess(object, field string) (read, edit bool) {
	row, ok := platformUserSeed().FieldPermissions[strings.ToLower(object+"."+field)]
	if !ok {
		return false, false
	}
	readable, _ := row.GetField("PermissionsRead")
	editable, _ := row.GetField("PermissionsEdit")
	return readable.Boolean, editable.Boolean
}

// inventoryUserLicenseSeedID is the ID ensureInventoryUserLicense gives the
// captured UserLicense with this key when no persisted record occupies it.
func inventoryUserLicenseSeedID(key string) ID {
	for i, license := range loadStandardPermissionInventory().Licenses {
		if license.Kind == "UserLicense" && strings.EqualFold(license.Key, key) {
			return seededInventoryID("100", i+1)
		}
	}
	panic("captured permission inventory has no UserLicense " + key)
}

// ensureInventoryUserLicense returns the UserLicense with the given key,
// seeding it at the ID the captured inventory assigns to that key, so the
// inventory pass reuses the same row.
func ensureInventoryUserLicense(org *OrgState, name, key string) ID {
	EnsureStandardObject(org, "UserLicense")
	ids := make([]ID, 0, len(org.Objects["UserLicense"].Records))
	for id := range org.Objects["UserLicense"].Records {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if stored, _ := org.Objects["UserLicense"].Records[id].GetField("LicenseDefinitionKey"); strings.EqualFold(stored.String, key) {
			return id
		}
	}
	id := inventoryUserLicenseSeedID(key)
	// A persisted license with another key may occupy the inventory ID; take
	// the next free one. The inventory pass finds the license by key.
	for n := 1; ; n++ {
		if _, taken := org.Objects["UserLicense"].Records[id]; !taken {
			break
		}
		id = seededInventoryID("100", 50000+n)
	}
	putSeedRecord(org, "UserLicense", Record{ID: id, Object: "UserLicense", Fields: map[string]Value{
		"Name": StringValue(name), "LicenseDefinitionKey": StringValue(key),
	}})
	return id
}

// migrateLegacyLicenseSeeds repairs orgs persisted by builds that named the
// PID_Customer_Community_Login license "Chatter External", linked Chatter
// External User and Standard Platform User to the wrong license, and seeded a
// "Customer Community Guest User" profile the fresh org does not have
// (profile_usertype). Only rows that still carry the former seed are changed;
// the guest profile is kept while a User references it.
func migrateLegacyLicenseSeeds(org *OrgState, salesforceLicenseID, communityLoginLicenseID, chatterExternalLicenseID, platformLicenseID ID) {
	licenses := org.Objects["UserLicense"]
	if license, ok := licenses.Records[communityLoginLicenseID]; ok &&
		license.Fields["Name"].String == "Chatter External" && license.Fields["LicenseDefinitionKey"].String == "PID_Customer_Community_Login" {
		if licenses.RecordsShared || licenses.IndexesShared {
			mutable, _ := EnsureMutableObjectRecords(org, "UserLicense")
			licenses = *mutable
			license = licenses.Records[communityLoginLicenseID]
		}
		license.Fields["Name"] = StringValue("Customer Community Login")
		licenses.PutRecord(communityLoginLicenseID, license)
	}
	profiles := org.Objects["Profile"]
	for _, legacy := range []struct {
		id         ID
		name       string
		from, into ID
	}{
		{ID("00e000000000003"), "Chatter External User", communityLoginLicenseID, chatterExternalLicenseID},
		{ID("00e000000000004"), "Standard Platform User", salesforceLicenseID, platformLicenseID},
	} {
		if profile, ok := profiles.Records[legacy.id]; ok && profile.Fields["Name"].String == legacy.name && IDsEqual(profile.Fields["UserLicenseId"].ID, legacy.from) {
			profiles = mutableSeedObject(org, "Profile")
			profile = profiles.Records[legacy.id]
			profile.Fields["UserLicenseId"] = IDValue(legacy.into)
			profiles.PutRecord(legacy.id, profile)
		}
	}
	guestID := ID("00e000000000007")
	if profile, ok := profiles.Records[guestID]; ok && legacyGuestProfileUntouched(org, profile, communityLoginLicenseID) {
		permissionSets := mutableSeedObject(org, "PermissionSet")
		for id, set := range permissionSets.Records {
			if IDsEqual(set.Fields["ProfileId"].ID, guestID) {
				permissionSets.DeleteRecord(id)
			}
		}
		profiles = mutableSeedObject(org, "Profile")
		profiles.DeleteRecord(guestID)
	}
}

// legacyGuestProfileUntouched reports whether the former seeded guest profile
// still holds exactly its seeded data and nothing else refers to it. A changed
// license or permission field, or a reference from any record other than its
// own profile-owned permission set, keeps the profile.
func legacyGuestProfileUntouched(org *OrgState, profile Record, seededLicenseID ID) bool {
	if profile.Fields["Name"].String != "Customer Community Guest User" ||
		profile.Fields["UserType"].String != "Guest" ||
		!IDsEqual(profile.Fields["UserLicenseId"].ID, seededLicenseID) {
		return false
	}
	for field, value := range profile.Fields {
		if strings.HasPrefix(field, "Permissions") && value.Boolean {
			return false
		}
	}
	for objectName, object := range org.Objects {
		for id, record := range object.Records {
			if objectName == "Profile" && IDsEqual(id, profile.ID) {
				continue
			}
			owned := objectName == "PermissionSet" && IDsEqual(record.Fields["ProfileId"].ID, profile.ID) && record.Fields["IsOwnedByProfile"].Boolean
			for field, value := range record.Fields {
				if owned && strings.HasPrefix(field, "Permissions") && value.Boolean {
					return false
				}
				if IDsEqual(value.ID, profile.ID) && !(owned && field == "ProfileId") {
					return false
				}
			}
		}
	}
	return true
}

// mutableSeedObject returns the named object with rows and indexes owned by
// org. Runtime clones share the rows of metadata and setup objects with their
// template, so a seed or migration write goes through
// EnsureMutableObjectRecords first.
func mutableSeedObject(org *OrgState, objectName string) ObjectState {
	if object := org.Objects[objectName]; object.RecordsShared || object.IndexesShared {
		EnsureMutableObjectRecords(org, objectName)
	}
	return org.Objects[objectName]
}

// PermissionableStandardObject reports a standard object a profile reads and
// writes only through an ObjectPermissions row. Other standard objects need
// rows too; these are the captured sales objects.
//
// NATIVE L2Desc.p0 L2Desc.p1 custom_profile_access/org.tsv istest 50.0-68.0
// (Account, Opportunity); L6Objs custom_profile_access/org.tsv
// istest 50.0-68.0 (all). An object added here needs its row for every shipped
// profile in profile_object_permissions.json (shipped_profile_access/rows.tsv).
func PermissionableStandardObject(objectName string) bool {
	switch strings.ToLower(objectName) {
	case "account", "campaign", "case", "contact", "lead", "opportunity", "pricebook2", "product2":
		return true
	}
	return false
}

// PermissionAssignmentNeedsActivation reports an assignment of a permission set
// or group whose grants apply only in a session that activated it. A test
// cannot activate one. A set that needs activation still grants through a group
// that does not. Outside tests a SessionPermSetActivation of the user and the set
// is such a session; the local server does not tell the sessions of a user apart.
// A job and a test run in no session: ask PermissionAssignmentRequiresActivation
// there.
//
// NATIVE on-activated restricted_user_routes/org.tsv apexrest visualforce anonymous 50.0 62.0 67.0 68.0
// NATIVE L2Ses.setOn L2Ses.dmlSet L2Ses.groupOn L2Ses.groupAct permission_session_activation/org.tsv istest 50.0-68.0
func PermissionAssignmentNeedsActivation(org *OrgState, assignment Record) bool {
	object, set, required := assignmentActivation(org, assignment)
	if !required {
		return false
	}
	assignee, _ := assignment.GetField("AssigneeId")
	for _, activation := range org.Objects["SessionPermSetActivation"].Records {
		user, _ := activation.GetField("UserId")
		activated, _ := activation.GetField(object + "Id")
		if !activation.System.IsDeleted && IDsEqual(permissionID(user), permissionID(assignee)) && IDsEqual(permissionID(activated), set) {
			return false
		}
	}
	return true
}

// PermissionAssignmentRequiresActivation reports an assignment that grants
// nothing outside a session, activated or not.
//
// NATIVE on-activated queueable future restricted_user_routes/more.tsv 50.0 62.0 67.0 68.0
func PermissionAssignmentRequiresActivation(org *OrgState, assignment Record) bool {
	_, _, required := assignmentActivation(org, assignment)
	return required
}

// assignmentActivation returns the object and Id a session activates for an
// assignment, and whether its grants need that.
func assignmentActivation(org *OrgState, assignment Record) (object string, set ID, required bool) {
	object, _, row, ok := PermissionAssignmentActivationRow(org, assignment)
	if !ok {
		return object, "", false
	}
	flag, ok := row.GetField(ActivationRequiredField)
	return object, row.ID, ok && ActivationRequired(flag)
}

// ActivationRequiredField marks a permission set or group whose grants apply
// only in a session that activated it.
const ActivationRequiredField = "HasActivationRequired"

// ActivationRequired reads the value of ActivationRequiredField.
func ActivationRequired(value Value) bool {
	return value.Kind == ValueBoolean && value.Boolean
}

// PermissionAssignmentActivationRow returns the permission set or group row
// whose ActivationRequiredField decides PermissionAssignmentRequiresActivation,
// with the name of its object and the ID it is stored under.
func PermissionAssignmentActivationRow(org *OrgState, assignment Record) (string, ID, Record, bool) {
	object := "PermissionSet"
	value, _ := assignment.GetField("PermissionSetId")
	if group, ok := assignment.GetField("PermissionSetGroupId"); ok && permissionID(group) != "" {
		object, value = "PermissionSetGroup", group
	}
	id, row, ok := LookupRecordByID(org.Objects[object].Records, permissionID(value))
	return object, id, row, ok
}
