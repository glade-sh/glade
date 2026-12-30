package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

type Fixture struct {
	Version     string            `json:"version"`
	Org         FixtureOrg        `json:"org,omitempty"`
	Objects     []FixtureObject   `json:"objects"`
	IDSequences map[string]uint64 `json:"idSequences,omitempty"`
}

type FixtureOrg struct {
	OrgID      string   `json:"orgId,omitempty"`
	APIVersion string   `json:"apiVersion,omitempty"`
	Namespace  string   `json:"namespace,omitempty"`
	DomainURL  string   `json:"domainUrl,omitempty"`
	Features   []string `json:"features,omitzero"`
	// Import Site capabilities without adding a synthetic LocalSite record.
	SiteCapabilityOnly bool `json:"siteCapabilityOnly,omitempty"`
}

type FixtureObject struct {
	Name    string          `json:"name"`
	Records []FixtureRecord `json:"records"`
}

type FixtureRecord struct {
	ID            ID                `json:"id,omitempty"`
	Alias         string            `json:"alias,omitempty"`
	Fields        map[string]Value  `json:"fields,omitempty"`
	FieldRefs     map[string]string `json:"fieldRefs,omitempty"`
	ExplicitNulls []string          `json:"explicitNulls,omitempty"`
}

type fixtureAlias struct {
	Object string
	ID     ID
}

type UnsupportedFixtureVersionError struct {
	Version string
}

func (e UnsupportedFixtureVersionError) Error() string {
	return fmt.Sprintf("storage: unsupported fixture version %q", e.Version)
}

func NewFixture() Fixture {
	return Fixture{Version: FixtureVersion}
}

func ReadFixture(r io.Reader) (Fixture, error) {
	var fixture Fixture
	if err := json.NewDecoder(r).Decode(&fixture); err != nil {
		return Fixture{}, err
	}
	if fixture.Version == "" {
		fixture.Version = FixtureVersion
	}
	if fixture.Version != FixtureVersion {
		return Fixture{}, UnsupportedFixtureVersionError{Version: fixture.Version}
	}
	return fixture, nil
}

func WriteFixture(w io.Writer, fixture Fixture) error {
	if fixture.Version == "" {
		fixture.Version = FixtureVersion
	}
	if fixture.Version != FixtureVersion {
		return UnsupportedFixtureVersionError{Version: fixture.Version}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(fixture)
}

func FixtureFromOrg(org OrgState) Fixture {
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	independentOrders := org.ordersOutsideProject()
	features := slices.DeleteFunc(slices.Clone(org.Features), func(f string) bool {
		return f == project.OrdersDisabled || !independentOrders && canonicalFeatureName(f) == "OrdersEnabled"
	})
	if independentOrders && !hasCanonicalFeature(features, "OrdersEnabled") {
		features = append(features, "OrdersEnabled")
	}
	fixture := Fixture{
		Version: FixtureVersion,
		Org: FixtureOrg{
			OrgID:      org.OrgID,
			APIVersion: org.APIVersion,
			Namespace:  org.Namespace,
			DomainURL:  org.DomainURL,
			Features:   features,
		},
		IDSequences: copySequences(org.IDSequences),
	}
	for _, name := range names {
		object := org.Objects[name]
		ids := make([]string, 0, len(object.Records))
		for id := range object.Records {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		fixtureObject := FixtureObject{Name: name}
		_, owned := ResolveFieldName(object.Definition, org.Namespace, "OwnerId")
		// A full export carries the actual Site inventory. Restoring its
		// capabilities must not create a fallback absent from that inventory.
		if name == "Site" && (hasCanonicalFeature(org.Features, "Sites") || hasCanonicalFeature(org.Features, "Communities") || hasCanonicalFeature(org.Features, "NetworksEnabled")) {
			_, hasLocal := object.Records[localSiteID]
			fixture.Org.SiteCapabilityOnly = !hasLocal
		}
		for _, idText := range ids {
			record := object.Records[ID(idText)]
			fixtureRecord := FixtureRecord{
				ID:     record.ID,
				Fields: cloneValues(record.Fields),
			}
			if owner := record.System.OwnerID; owner != "" && !record.HasExplicitNull("OwnerId") && !IDsEqual(fixtureOwner(record), owner) {
				// A save sets the owner of the record, not the field.
				named := false
				for field := range fixtureRecord.Fields {
					if strings.EqualFold(field, "OwnerId") {
						fixtureRecord.Fields[field], named = IDValue(owner), true
					}
				}
				if !named && owned {
					if fixtureRecord.Fields == nil {
						fixtureRecord.Fields = make(map[string]Value)
					}
					fixtureRecord.Fields["OwnerId"] = IDValue(owner)
				}
			}
			for field, isNull := range record.ExplicitNulls {
				if isNull {
					fixtureRecord.ExplicitNulls = append(fixtureRecord.ExplicitNulls, field)
				}
			}
			sort.Strings(fixtureRecord.ExplicitNulls)
			fixtureObject.Records = append(fixtureObject.Records, fixtureRecord)
		}
		fixture.Objects = append(fixture.Objects, fixtureObject)
	}
	return fixture
}

func ApplyFixture(org *OrgState, fixture Fixture) error {
	return applyFixture(org, fixture, nil, true)
}

// ApplyAndDiscard applies a fixture whose field maps and values are exclusively
// owned by the caller, as with a fresh ReadFixture result. The fixture is cleared
// even on error because its field maps may have been modified or moved into org.
func (f *Fixture) ApplyAndDiscard(org *OrgState) error {
	fixture := *f
	*f = Fixture{}
	return applyFixture(org, fixture, nil, false)
}

// SeedFixtures applies project fixtures in order. On error it returns the
// index of the fixture that could not be applied.
func SeedFixtures(org *OrgState, fixtures []Fixture) (int, error) {
	for i, fixture := range fixtures {
		if err := applyFixture(org, fixture, fixtures[i+1:], true); err != nil {
			return i, err
		}
	}
	return len(fixtures), nil
}

func applyFixture(org *OrgState, fixture Fixture, later []Fixture, copyFields bool) error {
	domainURL, err := NormalizeOrgDomainURL(fixture.Org.DomainURL)
	if err != nil {
		return fmt.Errorf("storage: fixture org domainUrl: %w", err)
	}
	// An explicit fixture origin overrides the current/seed value. An unset
	// fixture origin leaves the current value intact.
	if domainURL != "" {
		org.DomainURL = domainURL
	}
	if org.Objects == nil {
		org.Objects = make(map[string]ObjectState)
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	if fixture.Org.OrgID != "" && fixture.Org.OrgID != org.OrgID {
		// Match the generated username against the old identity before
		// changing it. A fixture can still replace the row below.
		reseed := RemoveSeededAutomatedProcessUser(org)
		org.OrgID = fixture.Org.OrgID
		if reseed {
			putSeedRecord(org, "User", automatedProcessSeed(defaultAutomatedProcessUserID, platformOrgID(org)))
		}
	}
	if fixture.Org.APIVersion != "" {
		org.APIVersion = fixture.Org.APIVersion
	}
	if fixture.Org.Namespace != "" {
		org.Namespace = fixture.Org.Namespace
	}
	CanonicalizeObjectKeys(org)
	if slices.Contains(fixture.Org.Features, project.OrdersDisabled) {
		// Older exports included the source project's disable marker.
		fixture.Org.Features = slices.DeleteFunc(slices.Clone(fixture.Org.Features), func(f string) bool { return f == project.OrdersDisabled })
	}
	if fixture.Org.Features != nil {
		// Record the fixture's provenance before its shape applies, so object
		// availability sees a standalone database throughout the import.
		requested := slices.Concat(org.Metadata.FixtureFeatures, orgCapabilityFeatures(fixture.Org.Features))
		if signature := canonicalFeatureSignature(requested); signature != "" {
			org.Metadata.FixtureFeatures = strings.Split(signature, ",")
		}
		// Import identities before adding organization groups so an existing
		// native group in the fixture is not duplicated by a generated seed.
		features := fixture.Org.Features
		if fixture.Org.SiteCapabilityOnly {
			features = append(slices.Clone(features), project.SiteCapabilityOnly)
		}
		applyOrgShape(org, features)
	}
	// Aliases affect application only when a record resolves a field reference.
	var aliases map[string]fixtureAlias
	for _, fixtureObject := range fixture.Objects {
		if slices.ContainsFunc(fixtureObject.Records, func(record FixtureRecord) bool { return len(record.FieldRefs) != 0 }) {
			aliases = make(map[string]fixtureAlias)
			break
		}
	}
	assignedIDs := make([][]ID, len(fixture.Objects))
	generator := NewIDGenerator(prefixesForOrg(*org))
	generator.Sequences = copySequences(org.IDSequences)
	objectNames := make([]string, len(fixture.Objects))
	var candidates IDGenerator
	for objectIndex, objectFixture := range fixture.Objects {
		objectName := ensureFixtureObjectState(org, objectFixture.Name, &generator, nil)
		objectNames[objectIndex] = objectName
		object, ok := org.Objects[objectName]
		if !ok {
			object = NewObjectState(ObjectDefinition{
				APIName:   objectName,
				KeyPrefix: generator.Prefixes[objectName],
				Fields:    make(map[string]Field),
			})
			org.Objects[objectName] = object
		}
		if object.Records == nil {
			object.SetRecords(make(map[ID]Record))
			org.Objects[objectName] = object
		}
		assignedIDs[objectIndex] = make([]ID, len(objectFixture.Records))
		for i, fixtureRecord := range objectFixture.Records {
			id := fixtureRecord.ID
			if id == "" {
				if candidates.Sequences == nil {
					candidates = generator
					candidates.Sequences = copySequences(generator.Sequences)
				}
				id, err = generator.Next(objectName)
				if err != nil {
					return err
				}
			}
			if err := ValidateID(id); err != nil {
				return err
			}
			assignedIDs[objectIndex][i] = id
		}
	}
	// Object setup can seed records. Resolve collisions once every block is
	// prepared, keeping retries out of the logical sequence used by DML.
	var reservedIDs, recordTypeIDs, updateSlots map[ID]bool
	if candidates.Sequences != nil {
		reservedIDs = fixtureReservedIDs(org, fixture)
		if len(later) > 0 {
			updateSlots = fixtureUpdateSlots(org, fixture, assignedIDs, generator, later)
		}
	}
	for objectIndex, objectFixture := range fixture.Objects {
		if reservedIDs == nil && aliases == nil {
			break
		}
		objectName := objectNames[objectIndex]
		for i, fixtureRecord := range objectFixture.Records {
			id := assignedIDs[objectIndex][i]
			if fixtureRecord.ID == "" {
				for occupied := reservedIDs[IDIdentityKey(id)]; occupied; {
					id, err = candidates.Next(objectName)
					if err != nil {
						return err
					}
					// Setup loaders publish low-ID counters. Task statuses and
					// priorities scan the shared 01J prefix across all tables.
					// Profile, permission and license loaders skip occupied IDs
					// instead, so a later fixture can update the retried row.
					if id[:3] == "01J" || slices.Contains([]string{
						"Group", "QueueSobject", "UserRole", "Network",
						"BusinessHours", "DuplicateRule", "ProcessDefinition",
						"ApexClass", "EmailServicesFunction", "EmailServicesAddress",
					}, objectName) {
						id = id[:3] + "f" + id[4:]
					}
					// db seed and Visualforce materialize platform rows after import.
					seeds := seededPlatformOrg().Objects[objectName].Records
					occupied = reservedIDs[IDIdentityKey(id)] || updateSlots[IDIdentityKey(id)] || seeds[id].ID != "" ||
						seeds[ID(ID18(string(id)))].ID != ""
				}
				if err := ValidateID(id); err != nil {
					return err
				}
				reservedIDs[IDIdentityKey(id)] = true
				if id[:3] == "012" {
					recordTypeIDs = reservedIDs
				}
				assignedIDs[objectIndex][i] = id
			}
			if aliases != nil && fixtureRecord.Alias != "" {
				entry := fixtureAlias{Object: objectName, ID: id}
				if _, ok := aliases[fixtureRecord.Alias]; ok {
					aliases[fixtureRecord.Alias] = fixtureAlias{Object: "", ID: ""}
				} else {
					aliases[fixtureRecord.Alias] = entry
				}
				aliases[objectFixture.Name+"."+fixtureRecord.Alias] = entry
				aliases[objectName+"."+fixtureRecord.Alias] = entry
			}
		}
	}
	for objectIndex, objectFixture := range fixture.Objects {
		objectName := ensureFixtureObjectState(org, objectFixture.Name, &generator, recordTypeIDs)
		if len(objectFixture.Records) != 0 {
			// Runtime clones share the rows of metadata and setup objects.
			mutableSeedObject(org, objectName)
		}
		object := org.Objects[objectName]
		for i, fixtureRecord := range objectFixture.Records {
			fields := fixtureRecord.Fields
			if copyFields {
				fields = cloneValues(fields)
			}
			record := Record{
				ID:            assignedIDs[objectIndex][i],
				Object:        objectName,
				Fields:        fields,
				ExplicitNulls: make(map[string]bool),
			}
			if len(record.Fields) > 1 && (len(fixtureRecord.ExplicitNulls) != 0 || len(fixtureRecord.FieldRefs) != 0) {
				// Check the supplied values before exact-spelling overrides
				// can remove one side of a case conflict.
				supplied := record
				supplied.Fields = maps.Clone(record.Fields)
				if err := canonicalizeFixtureFieldCase(object.Definition, org.Namespace, &supplied); err != nil {
					return err
				}
			}
			for _, field := range fixtureRecord.ExplicitNulls {
				record.ExplicitNulls[field] = true
				delete(record.Fields, field)
			}
			if len(fixtureRecord.FieldRefs) != 0 {
				// Resolve references separately so a reference overrides a
				// literal while two conflicting reference spellings still fail.
				references := make(map[string]Value, len(fixtureRecord.FieldRefs))
				for _, field := range slices.Sorted(maps.Keys(fixtureRecord.FieldRefs)) {
					entry, err := resolveFixtureAlias(aliases, fixtureRecord.FieldRefs[field], objectName, field)
					if err != nil {
						return err
					}
					fieldName, resolved := ResolveFieldName(object.Definition, org.Namespace, field)
					if !resolved {
						fieldName = field
					}
					if err := validateFixtureReference(*org, objectName, object.Definition, fieldName, entry); err != nil {
						return err
					}
					if existing, present := references[fieldName]; present && existing.ID != entry.ID {
						return fmt.Errorf("storage: fixture %s %s has conflicting values for %s", record.Object, record.ID, fieldName)
					}
					references[fieldName] = IDValue(entry.ID)
					if resolved {
						maps.DeleteFunc(record.Fields, func(name string, _ Value) bool {
							return strings.EqualFold(name, fieldName)
						})
						maps.DeleteFunc(record.ExplicitNulls, func(name string, _ bool) bool {
							return strings.EqualFold(name, fieldName)
						})
					}
					delete(record.ExplicitNulls, field)
				}
				if record.Fields == nil {
					record.Fields = references
				} else {
					maps.Copy(record.Fields, references)
				}
			}
			if err := canonicalizeFixtureFieldCase(object.Definition, org.Namespace, &record); err != nil {
				return err
			}
			record, _ = RecordForm(object.Definition, record)
			if owner := fixtureOwner(record); owner != "" {
				// Sharing reads the owner of the record, as a save sets it.
				record.System.OwnerID = owner
			}
			org.forgetReplacedJob(objectName, record.ID)
			// Fields and explicit nulls are already owned by this record.
			object.PutRecord(record.ID, record)
		}
		org.Objects[objectName] = object
	}
	for object, sequence := range fixture.IDSequences {
		object = CanonicalObjectKey(object)
		if sequence > generator.Sequences[object] {
			generator.Sequences[object] = sequence
		}
	}
	org.IDSequences = copySequences(generator.Sequences)
	// Imported records keep their org IDs; align custom object prefixes with them.
	AdoptRecordKeyPrefixes(org)
	if fixture.Org.Features == nil {
		org.restoreLegacyFeatureProfile()
	} else {
		clearOrganizationFeatureFlagRecords(org)
		ensureOrganizationGroups(org)
		requested := slices.Concat(org.Metadata.FixtureFeatures, orgCapabilityFeatures(fixture.Org.Features))
		if signature := canonicalFeatureSignature(requested); signature != "" {
			org.Metadata.FixtureFeatures = strings.Split(signature, ",")
		}
	}
	reconcileSeedOrganizationEdition(org, false)
	RefreshGeneratedCurrencyChoices(org)
	return nil
}

// fixtureOwner is the owner that the fields of a record name.
func fixtureOwner(record Record) ID {
	value, _ := record.GetField("OwnerId")
	owner := value.ID
	if value.Kind == ValueString {
		owner = ID(value.String)
	}
	if ValidateID(owner) != nil {
		return ""
	}
	return owner
}

// A fixture can spell a field in any case. Multiple spellings can describe
// the same value, but a conflicting value must be corrected before saving.
func canonicalizeFixtureFieldCase(definition ObjectDefinition, namespace string, record *Record) error {
	for _, name := range slices.Sorted(maps.Keys(record.Fields)) {
		canonical, ok := ResolveFieldName(definition, namespace, name)
		if !ok || canonical == name || !strings.EqualFold(canonical, name) {
			continue
		}
		value := record.Fields[name]
		if existing, present := record.Fields[canonical]; present && !reflect.DeepEqual(existing, value) {
			return fmt.Errorf("storage: fixture %s %s has conflicting values for %s", record.Object, record.ID, canonical)
		}
		record.Fields[canonical] = value
		delete(record.Fields, name)
	}
	for _, name := range slices.Sorted(maps.Keys(record.ExplicitNulls)) {
		canonical, ok := ResolveFieldName(definition, namespace, name)
		if !ok || !strings.EqualFold(canonical, name) {
			continue
		}
		// Explicit nulls override literal values regardless of field casing.
		delete(record.Fields, canonical)
		delete(record.ExplicitNulls, name)
		record.ExplicitNulls[canonical] = true
	}
	return nil
}

// IsFixturePlaceholderDefinition recognizes the minimal schema created for an
// undeclared fixture object, including the generated overlay a later seed adds.
func IsFixturePlaceholderDefinition(definition ObjectDefinition) bool {
	if len(definition.Fields) == 0 {
		return true
	}
	featureSignature, overlaid := definition.Metadata[standardFieldsOverlayMarker]
	if !overlaid || IsKnownStandardObject(definition.APIName) {
		return false
	}
	placeholder := ObjectDefinition{APIName: definition.APIName, KeyPrefix: definition.KeyPrefix}
	// A seed applies MultiCurrency to objects already present before it
	// refreshes the standard fields. A later overlay can record that feature
	// on objects created after the currency field was applied.
	if field, hasCurrency := definition.Fields["CurrencyIsoCode"]; hasCurrency && featureSignatureHas(featureSignature, "MultiCurrency") {
		// Reconstruct only currency choices supplied by the platform. An
		// explicitly saved choice makes this a user-owned definition.
		if hasStoredCurrencyChoices(field) {
			return false
		}
		addMultiCurrencyField(&placeholder, field.PicklistValues)
		// Older fixture placeholders predate the generated access flags.
		if field.Nillable == nil && field.Createable == nil && field.Updateable == nil && len(field.PicklistValues) == 0 {
			legacy := placeholder.Fields["CurrencyIsoCode"]
			legacy.Nillable, legacy.Createable, legacy.Updateable = nil, nil, nil
			placeholder.Fields["CurrencyIsoCode"] = legacy
		}
	}
	EnsureStandardObjectFieldsForFeatures(&placeholder, strings.Split(featureSignature, ","))
	// Runtime Flows saved on the object are not part of its fixture schema;
	// a schema refresh carries them separately.
	schema := definition
	schema.FlowRules = nil
	// Compare the persisted representations so omitted slices behave the
	// same before and after SQLite loads a definition.
	have, err := json.Marshal(schema)
	if err != nil {
		return false
	}
	want, err := json.Marshal(placeholder)
	return err == nil && bytes.Equal(have, want)
}

// FixturePlaceholderBase returns a placeholder definition without the
// capability fields an org shape added to it.
func FixturePlaceholderBase(definition ObjectDefinition) ObjectDefinition {
	if len(definition.Fields) == 0 {
		return definition.Clone()
	}
	return ObjectDefinition{APIName: definition.APIName, KeyPrefix: definition.KeyPrefix}
}

// A retry can use an ID from a later explicit row unless that row updates a
// generated logical slot. Protect those slots across fixture file boundaries.
func fixtureUpdateSlots(org *OrgState, fixture Fixture, assigned [][]ID, generator IDGenerator, later []Fixture) map[ID]bool {
	firstExplicit := make(map[ID]int)
	for i, next := range later {
		for _, object := range next.Objects {
			for _, record := range object.Records {
				key := IDIdentityKey(record.ID)
				if record.ID != "" && firstExplicit[key] == 0 {
					firstExplicit[key] = i + 1
				}
			}
		}
	}
	if len(firstExplicit) == 0 {
		return nil
	}
	protected := make(map[ID]bool)
	for i, object := range fixture.Objects {
		for j, record := range object.Records {
			id := IDIdentityKey(assigned[i][j])
			if record.ID == "" && firstExplicit[id] > 0 {
				protected[id] = true
			}
		}
	}
	generator.Sequences = copySequences(generator.Sequences)
	for i, next := range later[:len(later)-1] {
		for name, sequence := range fixture.IDSequences {
			key := CanonicalObjectKey(name)
			generator.Sequences[key] = max(generator.Sequences[key], sequence)
		}
		for _, object := range next.Objects {
			name := object.Name
			if resolved, ok := resolveObjectName(*org, name); ok {
				name = resolved
			}
			if canonical, ok := ResolveKnownStandardObjectName(name); ok {
				name = canonical
			}
			for _, record := range object.Records {
				if record.ID != "" {
					continue
				}
				id, err := generator.Next(name)
				key := IDIdentityKey(id)
				if err == nil && firstExplicit[key] > i+1 {
					protected[key] = true
				}
			}
		}
		fixture = next
	}
	return protected
}

func fixtureReservedIDs(org *OrgState, fixture Fixture) map[ID]bool {
	reservedIDs := make(map[ID]bool)
	for _, object := range org.Objects {
		for id := range object.Records {
			reservedIDs[IDIdentityKey(id)] = true
		}
	}
	for _, object := range fixture.Objects {
		for _, record := range object.Records {
			if record.ID != "" {
				reservedIDs[IDIdentityKey(record.ID)] = true
			}
		}
	}
	return reservedIDs
}

func ensureFixtureObjectState(org *OrgState, objectName string, generator *IDGenerator, recordTypeIDs map[ID]bool) string {
	if resolved, ok := ResolveObjectName(*org, objectName); ok {
		objectName = resolved
	}
	if canonical, ok := ResolveKnownStandardObjectName(objectName); ok {
		objectName = canonical
		// An earlier explicit row may have displaced a seeded record type.
		// Protect planned fixture IDs when repairing that object's seed.
		def := org.Objects[objectName].Definition
		if recordTypeIDs != nil && len(def.RecordTypes) != 0 && !recordTypeDefinitionSeeded(org, def) {
			ctx := newRecordTypeSeedContext(org)
			maps.Copy(ctx.usedIDs, recordTypeIDs)
			org.ClearRuntimeSchemaStamp()
			ensureRecordTypeRecordsForObjectWithContext(org, objectName, &ctx)
		}
		EnsureStandardObject(org, objectName)
		if generator != nil {
			if prefix := org.Objects[objectName].Definition.KeyPrefix; prefix != "" {
				generator.Prefixes[objectName] = prefix
			}
		}
	}
	return objectName
}

func resolveFixtureAlias(aliases map[string]fixtureAlias, alias, objectName, field string) (fixtureAlias, error) {
	entry, ok := aliases[alias]
	if !ok {
		return fixtureAlias{}, fmt.Errorf("storage: unknown fixture alias %q for %s.%s", alias, objectName, field)
	}
	if entry.ID == "" {
		return fixtureAlias{}, fmt.Errorf("storage: ambiguous fixture alias %q for %s.%s; qualify as Object.alias", alias, objectName, field)
	}
	return entry, nil
}

func validateFixtureReference(org OrgState, objectName string, definition ObjectDefinition, fieldName string, alias fixtureAlias) error {
	field, ok := definition.Fields[fieldName]
	if !ok || field.Type == FieldAny {
		return nil
	}
	if field.Type != FieldReference {
		return fmt.Errorf("storage: %s.%s is %s, not reference", objectName, fieldName, field.Type)
	}
	if len(field.ReferenceTo) == 0 || containsString(field.ReferenceTo, alias.Object) {
		return nil
	}
	if resolved, ok := ResolveObjectName(org, alias.Object); ok && containsString(field.ReferenceTo, resolved) {
		return nil
	}
	return fmt.Errorf("storage: fixture alias %q cannot populate %s.%s; expected %s", alias.Object, objectName, fieldName, strings.Join(field.ReferenceTo, ", "))
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func (org *OrgState) ordersOutsideProject() bool {
	return hasCanonicalFeature(org.Metadata.FixtureFeatures, "OrdersEnabled") ||
		FieldFlagValue(org.Metadata.OrdersOutsideProject, org.HasFeatureReadOnly("OrdersEnabled"))
}

// ApplyProjectOrgShape replaces the project field-policy certainty while
// preserving the existing additive capability contract of ApplyOrgShape.
// Project loaders pass a complete policy profile, including uncertainty when
// the consumer has not declared its target shape.
func ApplyProjectOrgShape(org *OrgState, features []string) {
	if org == nil {
		return
	}
	org.ensureFeatureProfile()
	keepPlainDeveloperDescribe := slices.Contains(org.Features, project.StandardFieldEditionDeveloper) &&
		slices.Contains(features, project.StandardFieldEditionDeveloper) &&
		!slices.Contains(features, project.DeveloperOrdersShape) && !hasCanonicalFeature(features, "Communities")
	independentOrders := org.ordersOutsideProject()
	quotesDisabled := slices.Contains(features, project.QuotesDisabled) && !hasCanonicalFeature(org.Metadata.FixtureFeatures, "Quotes")
	previous := make([]string, 0, len(org.Features))
	for _, feature := range org.Features {
		if feature != project.UnspecifiedStandardFieldShape &&
			feature != project.StandardFieldEditionDeveloper &&
			feature != project.StandardFieldEditionEnterprise &&
			feature != project.StandardFieldEditionOther &&
			feature != project.PlainDeveloperObjectShape && feature != project.DeveloperOrdersShape &&
			feature != project.DeveloperWithoutPortalFieldsShape &&
			feature != project.OrdersDisabled && canonicalFeatureName(feature) != "OrdersEnabled" &&
			(!quotesDisabled || canonicalFeatureName(feature) != "Quotes") &&
			(feature != project.PlainDeveloperDescribeShape || keepPlainDeveloperDescribe) {
			previous = append(previous, feature)
		}
	}
	if independentOrders {
		previous = append(previous, "OrdersEnabled")
	}
	combined := append(append([]string(nil), previous...), features...)
	captured := slices.Contains(features, project.PlainDeveloperDescribeShape) && capturedPlainSpreadFeatures(combined)
	if !captured {
		restorePrunedStandardSpread(org, combined)
	}
	org.StandardSpreadCapturedPlain = captured
	org.Features = previous
	ApplyOrgShape(org, features)
	org.Metadata.OrdersOutsideProject = nil
	if hasCanonicalFeature(features, "OrdersEnabled") || slices.Contains(features, project.OrdersDisabled) {
		org.Metadata.OrdersOutsideProject = BoolFlag(independentOrders)
	}
	reconcileSeedOrganizationEdition(org, false)
}

// restorePrunedStandardSpread reverses only this branch's removals. A
// source-backed spread must not acquire the unrelated eager inventory.
func restorePrunedStandardSpread(org *OrgState, features []string) {
	// The default Developer inventory still omits unmanaged package templates
	// even when the project has no explicit describe capture marker.
	if org.Namespace == "" && !org.StandardSpreadCapturedPlain && defaultDeveloperInventoryFeatures(features) {
		return
	}
	if org.StandardSpreadSuppressed != nil {
		for name := range org.StandardSpreadSuppressed.snapshot() {
			if org.SuppressesSpreadObject(name) {
				DeleteObject(org, name)
			}
		}
		org.StandardSpreadSuppressed = nil
		org.ClearRuntimeSchemaStamp()
	}
	if org.StandardSpreadPruned {
		org.StandardSpreadPruned = false
		EnsureStandardObjectSpread(org)
	}
	removed := org.StandardSpreadRemoved
	org.StandardSpreadRemoved = nil
	for _, name := range removed {
		if _, exists := org.Objects[name]; !exists {
			ensureStandardObjectWithProfile(org, name, nil)
		}
	}
	if len(org.StandardSpreadHiddenAccess) != 0 || len(org.StandardSpreadHiddenDefinitions) != 0 {
		org.StandardSpreadHiddenAccess = nil
		org.StandardSpreadHiddenDefinitions = nil
		org.ClearRuntimeSchemaStamp()
	}
}

// capturedPlainSpreadFeatures accepts only the exact default Developer shape
// captured for lookup and query, not the broader global-describe profile.
func capturedPlainSpreadFeatures(features []string) bool {
	return slices.Contains(features, project.PlainDeveloperDescribeShape) && defaultDeveloperInventoryFeatures(features)
}

// Both an omitted feature/settings declaration and an explicitly empty one
// describe the default Developer inventory. Configured profiles keep their own gates.
func defaultDeveloperInventoryFeatures(features []string) bool {
	var edition, objects bool
	for _, feature := range features {
		switch feature {
		case project.StandardFieldEditionDeveloper:
			edition = true
		case project.PlainDeveloperObjectShape:
			objects = true
		case project.PlainDeveloperDescribeShape:
			// Optional marker for captures that require explicit empty declarations.
		default:
			return false
		}
	}
	return edition && objects
}

// ApplyOrgShape adds capabilities. Adding one feature does not establish the
// absence of unrelated fields in an otherwise unspecified project shape.
func ApplyOrgShape(org *OrgState, features []string) {
	if org == nil {
		return
	}
	if org.Metadata.OrdersOutsideProject != nil && hasCanonicalFeature(features, "OrdersEnabled") {
		org.Metadata.OrdersOutsideProject = BoolFlag(true)
	}
	if hasCanonicalFeature(org.Metadata.FixtureFeatures, "OrdersEnabled") {
		features = append(slices.Clone(features), "OrdersEnabled")
	}
	combined := append(append([]string(nil), org.Features...), features...)
	captured := capturedPlainSpreadFeatures(combined)
	if !captured {
		restorePrunedStandardSpread(org, combined)
	}
	if !captured {
		org.StandardSpreadCapturedPlain = false
	} else if slices.Contains(features, project.PlainDeveloperDescribeShape) {
		org.StandardSpreadCapturedPlain = true
	}
	if org.StandardSpreadCapturedPlain && (org.StandardSpread != "" || org.lazyStandardSpread) {
		org.ensureSpreadSuppression()
	}
	applyOrgShape(org, features)
	ensureOrganizationGroups(org)
}

func applyOrgShape(org *OrgState, features []string) {
	if org == nil {
		return
	}
	seedSite := !slices.Contains(features, project.SiteCapabilityOnly)
	features = orgCapabilityFeatures(features)
	CanonicalizeObjectKeys(org)
	personAccountsEnabled := org.HasFeature("PersonAccounts")
	effective := slices.Concat(org.Features, features)
	if slices.Contains(effective, project.OrdersDisabled) {
		effective = slices.DeleteFunc(effective, func(feature string) bool { return canonicalFeatureName(feature) == "OrdersEnabled" })
	}
	org.setFeatureProfile(effective)
	clearOrganizationFeatureFlagRecords(org)
	for _, f := range features {
		switch canonicalFeatureName(f) {
		case "PersonAccounts":
			applyPersonAccounts(org, !personAccountsEnabled)
			personAccountsEnabled = true
		case "MultiCurrency":
			applyMultiCurrency(org)
		case "Sites":
			applySitesAndCommunities(org, seedSite)
			ensureSitesGuestProfiles(org)
		case "Communities", "NetworksEnabled":
			applySitesAndCommunities(org, seedSite)
		case "StateAndCountryPicklist":
			applyStateAndCountryPicklist(org)
		case "EnhancedNotes":
			// NATIVE child_rows_by_name_notes/org.tsv. Loading the child
			// must not depend on a prior Type.forName call.
			EnsureStandardObject(org, "AttachedContentNote")
		case "ContactsToMultipleAccounts":
			applyContactsToMultipleAccounts(org)
		case "PlatformCache":
			applyPlatformCache(org)
		case "AddCustomApps":
			applyAddCustomApps(org, featureArgumentInt(f, 0))
		}
	}
	refreshOrgFeatureObjects(org)
	refreshOrgFeatureFields(org)
	reconcileBootstrapProfileLicenses(org)
	pruneUncapturedBootstrapProfiles(org)
	if _, ok := org.Objects["RecordType"]; ok {
		ensureRecordTypeRecords(org)
	}
	org.markStandardSpreadShaped()
}

func featureArgumentInt(feature string, fallback int) int {
	idx := strings.IndexByte(feature, ':')
	if idx < 0 || idx == len(feature)-1 {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(feature[idx+1:]))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func refreshOrgFeatureFields(org *OrgState) {
	refreshOrgFeatureFieldsWithCatalog(org, spreadTemplateKey{}, nil)
}

func refreshOrgFeatureFieldsWithCatalog(org *OrgState, group spreadTemplateKey, fresh map[string]freshCatalogFields) {
	signature := canonicalFeatureSignature(org.Features)
	shared := sharedDefinitionRefreshFor(org.Features, signature)
	for name, object := range org.Objects {
		if definition, changed, known := shared.refreshed(name, object.Definition); known {
			if changed {
				object.Definition = definition
				org.Objects[name] = object
			}
			continue
		}
		seed, ok := fresh[name]
		original := ok && sameFieldMap(seed.fields, object.Definition.Fields)
		if original && seed.shaped || !standardObjectFieldsNeedWrite(object.Definition, signature) {
			continue
		}
		object.Definition = object.Definition.Clone()
		EnsureStandardObjectFieldsForFeatures(&object.Definition, org.Features)
		if original {
			// Keep only freshly installed catalog fields that survived pruning.
			rememberLegacySpreadDefinition(group, object.Definition)
		}
		org.Objects[name] = object
	}
	refreshOrderQuoteChangeEventReference(org, "Order", "QuoteId")
	refreshOrderQuoteChangeEventReference(org, "OrderItem", "QuoteLineItemId")
	org.ClearRuntimeSchemaStamp()
}

func applyStandardFeature(org *OrgState, feature string) {
	org.enableFeature(feature)
	refreshOrgFeatureFields(org)
}

func applyPersonAccounts(org *OrgState, newlyEnabled bool) {
	EnsureStandardObject(org, "Account")
	EnsureStandardObject(org, "Contact")
	applyStandardFeature(org, "PersonAccounts")
	account := org.Objects["Account"]
	// Preserve the first-pass relationship shape when reapplying project features.
	if newlyEnabled || !hasParentRelationship(account.Definition.Relations, "PersonContact") {
		account.Definition.Relations = append(account.Definition.Relations, Relationship{
			Field:              "PersonContactId",
			ParentObjects:      []string{"Contact"},
			ParentRelationship: "PersonContact",
		})
		org.Objects["Account"] = account
	}
	applyPersonAccountCustomFields(org)
}

func applyMultiCurrency(org *OrgState) {
	org.enableFeature("MultiCurrency")
	EnsureStandardObject(org, "CurrencyType")
	putSeedRecord(org, "CurrencyType", Record{
		ID:     "01L000000000001",
		Object: "CurrencyType",
		Fields: map[string]Value{
			"IsoCode":          StringValue("USD"),
			"ConversionRate":   DecimalValue("1"),
			"DecimalPlaces":    IntegerValue(2),
			"IsActive":         BooleanValue(true),
			"IsCorporate":      BooleanValue(true),
			"SystemModstamp":   DateTimeValue("2000-01-01T00:00:00Z"),
			"LastModifiedDate": DateTimeValue("2000-01-01T00:00:00Z"),
			"CreatedDate":      DateTimeValue("2000-01-01T00:00:00Z"),
		},
	})
	EnsureStandardObject(org, "DatedConversionRate")
	for name := range org.Objects {
		applyMultiCurrencyField(org, name)
	}
}

// applyMultiCurrencyField gives one object the CurrencyIsoCode field shape a
// multi-currency org carries. Lazily added catalog objects receive it on
// materialization, as every object did when the shape was applied.
func applyMultiCurrencyField(org *OrgState, name string) bool {
	obj, ok := org.Objects[name]
	if !ok {
		return false
	}
	var choices []PicklistValue
	if hasGeneratedCurrencyFacets(obj.Definition.APIName) {
		choices = currencyTypeChoices(org)
	}
	if !addMultiCurrencyField(&obj.Definition, choices) {
		return false
	}
	org.Objects[name] = obj
	return true
}

func hasGeneratedCurrencyFacets(objectName string) bool {
	// The spread also contains catalog relationship targets with custom
	// suffixes. They do not establish a project-defined custom object.
	return objectName == "FinanceTransaction" || (hasSuffixFold(objectName, "__c") && !IsKnownStandardObject(objectName))
}

func hasStoredCurrencyChoices(field Field) bool {
	return field.PicklistValuesConfigured || slices.ContainsFunc(field.PicklistValues, func(entry PicklistValue) bool {
		return !entry.CatalogSynthesized
	})
}

// Older overlays could add a generated canonical field beside a saved
// case variant. Keep explicit choices ahead of generated ones. Otherwise
// retain the original variant when the overlay supplied the canonical copy.
func canonicalizeCurrencyField(definition *ObjectDefinition) bool {
	const canonical = "CurrencyIsoCode"
	original := ""
	for key := range definition.Fields {
		if key != canonical && strings.EqualFold(key, canonical) && (original == "" || key < original) {
			original = key
		}
	}
	if original == "" {
		return false
	}
	field := definition.Fields[original]
	if exact, ok := definition.Fields[canonical]; ok && hasStoredCurrencyChoices(exact) {
		field = exact
	}
	field.APIName = canonical
	fields := maps.Clone(definition.Fields)
	maps.DeleteFunc(fields, func(key string, _ Field) bool {
		return key != canonical && strings.EqualFold(key, canonical)
	})
	fields[canonical] = field
	definition.Fields = fields
	return true
}

func addMultiCurrencyField(definition *ObjectDefinition, choices []PicklistValue) bool {
	normalized := canonicalizeCurrencyField(definition)
	const key = "CurrencyIsoCode"
	existing, hasField := definition.Fields[key]
	if !hasField {
		if !multiCurrencyObjectSupportsCurrencyISOCode(*definition) {
			return false
		}
	}
	field := existing
	field.APIName = "CurrencyIsoCode"
	if field.Label == "" {
		field.Label = "Currency ISO Code"
	}
	field.Type = FieldPicklist
	field.DisplayType = "PICKLIST"
	field.DefaultedOnCreate = BoolFlag(true)
	if hasGeneratedCurrencyFacets(definition.APIName) {
		field = currencyFieldWithDescribeFacets(field, definition.APIName, choices)
	}
	// Currency defaults depend on the execution user and DML phase. Do not
	// store a literal default that would change ordinary SObject field reads.
	if hasField && reflect.DeepEqual(existing, field) {
		return normalized
	}
	// Only the field map is written, and only one entry in it, so copy the
	// map (Field values replace whole) instead of the whole definition. The
	// definition may be shared with the spread template or other orgs.
	fields := make(map[string]Field, len(definition.Fields)+1)
	maps.Copy(fields, definition.Fields)
	fields[key] = field
	definition.Fields = fields
	return true
}

func multiCurrencyObjectSupportsCurrencyISOCode(definition ObjectDefinition) bool {
	objectName := strings.TrimSpace(definition.APIName)
	if objectName == "" || hasSuffixFold(objectName, "__mdt") {
		return false
	}
	if strings.HasSuffix(objectName, "__c") {
		return true
	}
	for _, field := range definition.Fields {
		if strings.EqualFold(field.DisplayType, "CURRENCY") {
			return true
		}
	}
	return false
}

func hasSuffixFold(value, suffix string) bool {
	return len(value) >= len(suffix) && strings.EqualFold(value[len(value)-len(suffix):], suffix)
}

func applySitesAndCommunities(org *OrgState, seedSite bool) {
	ensureObject(org, "Site", "0DM", map[string]Field{
		"Name":          {APIName: "Name", Type: FieldString, Required: true},
		"MasterLabel":   {APIName: "MasterLabel", Type: FieldString},
		"Subdomain":     {APIName: "Subdomain", Type: FieldString},
		"UrlPathPrefix": {APIName: "UrlPathPrefix", Type: FieldString},
		"SiteType":      {APIName: "SiteType", Type: FieldPicklist},
		"AdminId":       {APIName: "AdminId", Type: FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "Admin"},
		"GuestUserId":   {APIName: "GuestUserId", Type: FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "GuestUser"},
		"IsActive":      {APIName: "IsActive", Type: FieldBoolean},
	})
	// The feature refresh installs the catalog definitions for a plain Developer
	// project whose fixture enabled Networks.
	if org.HasFeature("NetworksEnabled") && !org.HasFeature(project.PlainDeveloperObjectShape) {
		ensureObject(org, "Network", "0DB", map[string]Field{
			"Name": {APIName: "Name", Type: FieldString, Required: true},
			"SelfRegProfileId": {
				APIName:          "SelfRegProfileId",
				Type:             FieldReference,
				ReferenceTo:      []string{"Profile"},
				RelationshipName: "SelfRegProfile",
			},
			"Status":                     {APIName: "Status", Type: FieldString},
			"UrlPathPrefix":              {APIName: "UrlPathPrefix", Type: FieldString},
			"OptionsGuestChatterEnabled": {APIName: "OptionsGuestChatterEnabled", Type: FieldBoolean},
		})
		ensureObject(org, "NetworkMember", "0NM", map[string]Field{
			"NetworkId": {APIName: "NetworkId", Type: FieldReference, ReferenceTo: []string{"Network"}, RelationshipName: "Network", Required: true},
			"MemberId":  {APIName: "MemberId", Type: FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "Member", Required: true},
		})
	}
	ensureLocalSiteRecords(org, seedSite)
}

func applyStateAndCountryPicklist(org *OrgState) {
	for _, objectName := range []string{"Account", "Contact", "Lead", "User"} {
		EnsureStandardObject(org, objectName)
	}
	applyStandardFeature(org, "StateAndCountryPicklist")
}

func applyContactsToMultipleAccounts(org *OrgState) {
	EnsureStandardObject(org, "Account")
	EnsureStandardObject(org, "Contact")
	ensureObject(org, "AccountContactRelation", "07k", map[string]Field{
		"AccountId": {APIName: "AccountId", Type: FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account", Required: true},
		"ContactId": {APIName: "ContactId", Type: FieldReference, ReferenceTo: []string{"Contact"}, RelationshipName: "Contact", Required: true},
		"IsActive":  {APIName: "IsActive", Type: FieldBoolean, DefaultValue: "true"},
		"IsDirect":  {APIName: "IsDirect", Type: FieldBoolean, DefaultValue: "false"},
	})
}

func applyPlatformCache(org *OrgState) {
	ensureObject(org, "PlatformCachePartition", "0Px", map[string]Field{
		"DeveloperName":      {APIName: "DeveloperName", Type: FieldString, Required: true},
		"MasterLabel":        {APIName: "MasterLabel", Type: FieldString},
		"NamespacePrefix":    {APIName: "NamespacePrefix", Type: FieldString},
		"IsDefaultPartition": {APIName: "IsDefaultPartition", Type: FieldBoolean},
	})
}

const maxCustomAppSeeds = 50

func applyAddCustomApps(org *OrgState, count int) {
	ensureObject(org, "CustomApplication", "02u", map[string]Field{
		"DeveloperName": {APIName: "DeveloperName", Type: FieldString, Required: true},
		"Label":         {APIName: "Label", Type: FieldString},
		"Name":          {APIName: "Name", Type: FieldString},
	})
	ensureObject(org, "AppMenuItem", "0DS", map[string]Field{
		"ApplicationId": {APIName: "ApplicationId", Type: FieldReference, ReferenceTo: []string{"CustomApplication"}, RelationshipName: "Application"},
		"Label":         {APIName: "Label", Type: FieldString},
		"Name":          {APIName: "Name", Type: FieldString},
		"Type":          {APIName: "Type", Type: FieldString},
		"SortOrder":     {APIName: "SortOrder", Type: FieldInteger},
	})
	SeedAdditionalCustomApps(org, 0, max(1, count))
}

func customAppSeedIdentity(i int) (app, menu ID, developerName string) {
	return ID(fmt.Sprintf("02u000000000%03d", i)), ID(fmt.Sprintf("0DS000000000%03d", i)), fmt.Sprintf("LocalApp%d", i)
}

// SeedAdditionalCustomApps materializes the slots added to a configured count.
func SeedAdditionalCustomApps(org *OrgState, previous, count int) {
	for i := previous + 1; i <= min(count, maxCustomAppSeeds); i++ {
		appID, menuID, developerName := customAppSeedIdentity(i)
		putSeedRecord(org, "CustomApplication", Record{
			ID:     appID,
			Object: "CustomApplication",
			Fields: map[string]Value{
				"DeveloperName": StringValue(developerName),
				"Label":         StringValue(fmt.Sprintf("Local App %d", i)),
				"Name":          StringValue(developerName),
			},
		})
		putSeedRecord(org, "AppMenuItem", Record{
			ID:     menuID,
			Object: "AppMenuItem",
			Fields: map[string]Value{
				"ApplicationId": IDValue(appID),
				"Label":         StringValue(fmt.Sprintf("Local App %d", i)),
				"Name":          StringValue(developerName),
				"Type":          StringValue("TabSet"),
				"SortOrder":     IntegerValue(int64(i)),
			},
		})
	}
}

func EnsureProbeSchemaData(org *OrgState) {
	// Add rich record types to Account for schema describe probes
	if account, ok := org.Objects["Account"]; ok {
		account.Definition.RecordTypes = []RecordTypeInfo{
			{ID: "012000000000001", DeveloperName: "Customer", Name: "Customer", Active: true, Default: true},
			{ID: "012000000000002", DeveloperName: "Partner", Name: "Partner", Active: true},
		}
		account.Definition.Relations = append(account.Definition.Relations, Relationship{
			Field:             "AccountId",
			ParentObjects:     []string{"Account"},
			ChildRelationship: "Contacts",
			CascadeDelete:     true,
		})
		org.Objects["Account"] = account
	}
	ensureObject(org, "Contact", "003", map[string]Field{
		"FirstName": {APIName: "FirstName", Type: FieldString},
		"LastName":  {APIName: "LastName", Type: FieldString, Required: true},
		"AccountId": {APIName: "AccountId", Type: FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
		"Email":     {APIName: "Email", Type: FieldString},
	})
}

const manageProfilesAndPermsField = "PermissionsManageProfilesAndPerms"

var fixtureManageProfilesAndPermsField = Field{APIName: manageProfilesAndPermsField, Type: FieldBoolean}

func EnsureDeterministicPlatformData(org *OrgState) {
	if org.Objects == nil {
		org.Objects = make(map[string]ObjectState)
	}
	ensureObject(org, "Organization", "00D", map[string]Field{
		"Name":                 {APIName: "Name", Type: FieldString},
		"InstanceName":         {APIName: "InstanceName", Type: FieldString},
		"IsSandbox":            {APIName: "IsSandbox", Type: FieldBoolean},
		"DefaultLocaleSidKey":  {APIName: "DefaultLocaleSidKey", Type: FieldString},
		"TimeZoneSidKey":       {APIName: "TimeZoneSidKey", Type: FieldString},
		"LanguageLocaleKey":    {APIName: "LanguageLocaleKey", Type: FieldString},
		"OrganizationType":     {APIName: "OrganizationType", Type: FieldString},
		"FiscalYearStartMonth": {APIName: "FiscalYearStartMonth", Type: FieldInteger},
	})
	ensureObject(org, "Profile", "00e", map[string]Field{
		"Name":                           {APIName: "Name", Type: FieldString, Required: true},
		"UserLicenseId":                  {APIName: "UserLicenseId", Type: FieldReference, ReferenceTo: []string{"UserLicense"}, RelationshipName: "UserLicense"},
		"UserType":                       {APIName: "UserType", Type: FieldString},
		"PermissionsEditPublicTemplates": {APIName: "PermissionsEditPublicTemplates", Type: FieldBoolean},
		"PermissionsManageSolutions":     {APIName: "PermissionsManageSolutions", Type: FieldBoolean},
		"PermissionsActivateContract":    {APIName: "PermissionsActivateContract", Type: FieldBoolean},
	})
	ensureObject(org, "UserLicense", "100", map[string]Field{
		"Name":                 {APIName: "Name", Type: FieldString, Required: true},
		"Status":               {APIName: "Status", Type: FieldPicklist, DisplayType: "PICKLIST", Nillable: BoolFlag(false)},
		"MasterLabel":          {APIName: "MasterLabel", Type: FieldString},
		"LicenseDefinitionKey": {APIName: "LicenseDefinitionKey", Type: FieldString},
		"TotalLicenses":        {APIName: "TotalLicenses", Type: FieldInteger},
		"UsedLicenses":         {APIName: "UsedLicenses", Type: FieldInteger},
	})
	ensureObject(org, "UserLogin", "0Yw", map[string]Field{
		"UserId": {
			APIName:          "UserId",
			Type:             FieldReference,
			ReferenceTo:      []string{"User"},
			RelationshipName: "User",
			Required:         true,
		},
		"IsFrozen": {APIName: "IsFrozen", Type: FieldBoolean},
	})
	ensureObject(org, "UserRole", "00E", map[string]Field{
		"Name":          {APIName: "Name", Type: FieldString, Required: true},
		"DeveloperName": {APIName: "DeveloperName", Type: FieldString},
		"ParentRoleId":  {APIName: "ParentRoleId", Type: FieldReference, ReferenceTo: []string{"UserRole"}, RelationshipName: "ParentRole"},
	})
	ensureObject(org, "User", "005", map[string]Field{
		"Username":          {APIName: "Username", Type: FieldString, Required: true},
		"Name":              {APIName: "Name", Type: FieldString},
		"Alias":             {APIName: "Alias", Type: FieldString},
		"AssistantName":     {APIName: "AssistantName", Type: FieldString},
		"Email":             {APIName: "Email", Type: FieldString},
		"FirstName":         {APIName: "FirstName", Type: FieldString},
		"LastName":          {APIName: "LastName", Type: FieldString},
		"LeadSource":        {APIName: "LeadSource", Type: FieldPicklist},
		"Salutation":        {APIName: "Salutation", Type: FieldPicklist},
		"CommunityNickname": {APIName: "CommunityNickname", Type: FieldString},
		"AccountId":         {APIName: "AccountId", Type: FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
		"ContactId":         {APIName: "ContactId", Type: FieldReference, ReferenceTo: []string{"Contact"}, RelationshipName: "Contact"},
		"ProfileId":         {APIName: "ProfileId", Type: FieldReference, ReferenceTo: []string{"Profile"}, RelationshipName: "Profile"},
		"UserRoleId":        {APIName: "UserRoleId", Type: FieldReference, ReferenceTo: []string{"UserRole"}, RelationshipName: "UserRole"},
		"IsActive":          {APIName: "IsActive", Type: FieldBoolean},
		"UserType":          {APIName: "UserType", Type: FieldString},
		"LocaleSidKey":      {APIName: "LocaleSidKey", Type: FieldString},
		"LanguageLocaleKey": {APIName: "LanguageLocaleKey", Type: FieldString},
		"TimeZoneSidKey":    {APIName: "TimeZoneSidKey", Type: FieldString},
		"EmailEncodingKey":  {APIName: "EmailEncodingKey", Type: FieldString},
		"Permissions":       {APIName: "Permissions", Type: FieldAny},
	})
	ensureObject(org, "Lead", "00Q", map[string]Field{
		"FirstName":         {APIName: "FirstName", Type: FieldString},
		"LastName":          {APIName: "LastName", Type: FieldString, Required: true},
		"Company":           {APIName: "Company", Type: FieldString},
		"Email":             {APIName: "Email", Type: FieldString},
		"NumberOfEmployees": {APIName: "NumberOfEmployees", Label: "Employees", Type: FieldInteger},
		"Status":            {APIName: "Status", Type: FieldPicklist, Required: true},
	})
	ensureObject(org, "PermissionSet", "0PS", map[string]Field{
		"Name":                              {APIName: "Name", Type: FieldString, Required: true},
		"Label":                             {APIName: "Label", Type: FieldString},
		"Type":                              {APIName: "Type", Type: FieldString},
		"IsCustom":                          {APIName: "IsCustom", Type: FieldBoolean},
		"IsOwnedByProfile":                  {APIName: "IsOwnedByProfile", Type: FieldBoolean},
		"ProfileId":                         {APIName: "ProfileId", Type: FieldReference, ReferenceTo: []string{"Profile"}, RelationshipName: "Profile"},
		"PermissionsEditPublicTemplates":    {APIName: "PermissionsEditPublicTemplates", Type: FieldBoolean},
		"PermissionsManageSolutions":        {APIName: "PermissionsManageSolutions", Type: FieldBoolean},
		"PermissionsActivateContract":       {APIName: "PermissionsActivateContract", Type: FieldBoolean},
		"PermissionsModifyAllData":          {APIName: "PermissionsModifyAllData", Type: FieldBoolean},
		"PermissionsViewAllData":            {APIName: "PermissionsViewAllData", Type: FieldBoolean},
		"PermissionsAuthorApex":             {APIName: "PermissionsAuthorApex", Type: FieldBoolean},
		"PermissionsCustomizeApplication":   {APIName: "PermissionsCustomizeApplication", Type: FieldBoolean},
		"PermissionsManageUsers":            {APIName: "PermissionsManageUsers", Type: FieldBoolean},
		"PermissionsViewSetup":              {APIName: "PermissionsViewSetup", Type: FieldBoolean},
		"PermissionsAssignPermissionSets":   {APIName: "PermissionsAssignPermissionSets", Type: FieldBoolean},
		"PermissionsManageProfilesAndPerms": fixtureManageProfilesAndPermsField,
		"PermissionsInstallPackaging":       {APIName: "PermissionsInstallPackaging", Type: FieldBoolean},
	})
	ensureObject(org, "PermissionSetAssignment", "0Pa", map[string]Field{
		"AssigneeId":           {APIName: "AssigneeId", Type: FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "Assignee"},
		"PermissionSetId":      {APIName: "PermissionSetId", Type: FieldReference, ReferenceTo: []string{"PermissionSet"}, RelationshipName: "PermissionSet"},
		"PermissionSetGroupId": {APIName: "PermissionSetGroupId", Type: FieldReference, ReferenceTo: []string{"PermissionSetGroup"}, RelationshipName: "PermissionSetGroup"},
	})
	assignments := org.Objects["PermissionSetAssignment"]
	if refreshAssignmentStateFields(&assignments.Definition) {
		org.Objects["PermissionSetAssignment"] = assignments
	}
	ensureObject(org, "Group", "00G", map[string]Field{
		"Name":          {APIName: "Name", Type: FieldString, Required: true},
		"DeveloperName": {APIName: "DeveloperName", Type: FieldString},
		"Type":          {APIName: "Type", Type: FieldPicklist, DefaultValue: "Regular"},
		"RelatedId":     {APIName: "RelatedId", Type: FieldReference, ReferenceTo: []string{"User", "UserRole"}, RelationshipName: "Related"},
		"Email":         {APIName: "Email", Type: FieldString},
	})
	ensureObject(org, "ObjectPermissions", "110", map[string]Field{
		"ParentId":                    {APIName: "ParentId", Type: FieldReference, ReferenceTo: []string{"PermissionSet", "Profile"}, RelationshipName: "Parent"},
		"SobjectType":                 {APIName: "SobjectType", Type: FieldString, Required: true},
		"PermissionsRead":             {APIName: "PermissionsRead", Type: FieldBoolean},
		"PermissionsCreate":           {APIName: "PermissionsCreate", Type: FieldBoolean},
		"PermissionsEdit":             {APIName: "PermissionsEdit", Type: FieldBoolean},
		"PermissionsDelete":           {APIName: "PermissionsDelete", Type: FieldBoolean},
		"PermissionsViewAllRecords":   {APIName: "PermissionsViewAllRecords", Type: FieldBoolean},
		"PermissionsModifyAllRecords": {APIName: "PermissionsModifyAllRecords", Type: FieldBoolean},
	})
	ensureObject(org, "FieldPermissions", "0FP", map[string]Field{
		"ParentId":        {APIName: "ParentId", Type: FieldReference, ReferenceTo: []string{"PermissionSet", "Profile"}, RelationshipName: "Parent"},
		"SobjectType":     {APIName: "SobjectType", Type: FieldString, Required: true},
		"Field":           {APIName: "Field", Type: FieldString, Required: true},
		"PermissionsRead": {APIName: "PermissionsRead", Type: FieldBoolean},
		"PermissionsEdit": {APIName: "PermissionsEdit", Type: FieldBoolean},
	})
	ensureObject(org, "SetupEntityAccess", "0J0", map[string]Field{
		"ParentId":        {APIName: "ParentId", Type: FieldReference, ReferenceTo: []string{"PermissionSet", "Profile"}, RelationshipName: "Parent"},
		"SetupEntityId":   {APIName: "SetupEntityId", Type: FieldReference, RelationshipName: "SetupEntity"},
		"SetupEntityType": {APIName: "SetupEntityType", Type: FieldString},
	})
	ensureRecordTypeObject(org)
	ensureObject(org, "Attachment", "00P", map[string]Field{
		"Name":        {APIName: "Name", Type: FieldString, Required: true},
		"ParentId":    {APIName: "ParentId", Type: FieldReference, ReferenceTo: []string{"Account", "Contact", "Opportunity", "User"}, RelationshipName: "Parent"},
		"Body":        {APIName: "Body", Type: FieldBlob},
		"ContentType": {APIName: "ContentType", Type: FieldString},
		"Description": {APIName: "Description", Type: FieldString},
	})
	ensureObject(org, "Document", "015", map[string]Field{
		"Name":          {APIName: "Name", Type: FieldString, Required: true},
		"DeveloperName": {APIName: "DeveloperName", Type: FieldString},
		"Body":          {APIName: "Body", Type: FieldBlob},
		"ContentType":   {APIName: "ContentType", Type: FieldString},
		"Description":   {APIName: "Description", Type: FieldString},
		"FolderId":      {APIName: "FolderId", Type: FieldReference, ReferenceTo: []string{"Folder", "User"}, RelationshipName: "Folder"},
		"Type":          {APIName: "Type", Type: FieldString},
		"IsPublic":      {APIName: "IsPublic", Type: FieldBoolean},
		"Url":           {APIName: "Url", Type: FieldString},
		"Keywords":      {APIName: "Keywords", Type: FieldString},
	})
	ensureObject(org, "ContentDocument", "069", map[string]Field{
		"Title":                    {APIName: "Title", Type: FieldString},
		"LatestPublishedVersionId": {APIName: "LatestPublishedVersionId", Type: FieldReference, ReferenceTo: []string{"ContentVersion"}, RelationshipName: "LatestPublishedVersion"},
		"FileType":                 {APIName: "FileType", Type: FieldString},
		"FileExtension":            {APIName: "FileExtension", Type: FieldString},
	})
	ensureObject(org, "ContentVersion", "068", map[string]Field{
		"Title":                  {APIName: "Title", Type: FieldString, Required: true},
		"PathOnClient":           {APIName: "PathOnClient", Type: FieldString},
		"VersionData":            {APIName: "VersionData", Type: FieldBlob, Required: true},
		"ContentDocumentId":      {APIName: "ContentDocumentId", Type: FieldReference, ReferenceTo: []string{"ContentDocument"}, RelationshipName: "ContentDocument"},
		"FirstPublishLocationId": {APIName: "FirstPublishLocationId", Type: FieldReference, ReferenceTo: []string{"Account", "Contact", "Opportunity", "User"}, RelationshipName: "FirstPublishLocation"},
		"IsLatest":               {APIName: "IsLatest", Type: FieldBoolean},
	})
	ensureObject(org, "ContentDocumentLink", "06A", map[string]Field{
		"ContentDocumentId": {APIName: "ContentDocumentId", Type: FieldReference, ReferenceTo: []string{"ContentDocument"}, RelationshipName: "ContentDocument", Required: true},
		"LinkedEntityId":    {APIName: "LinkedEntityId", Type: FieldReference, ReferenceTo: []string{"Account", "Contact", "Opportunity", "User"}, RelationshipName: "LinkedEntity", Required: true},
		"ShareType":         {APIName: "ShareType", Type: FieldString},
		"Visibility":        {APIName: "Visibility", Type: FieldString},
	})

	// Standard objects for schema describe probes (without record types; those are added by EnsureProbeSchemaData)
	ensureObject(org, "Account", "001", map[string]Field{
		"Name":    {APIName: "Name", Type: FieldString, Required: true},
		"Type":    {APIName: "Type", Type: FieldPicklist},
		"Website": {APIName: "Website", Type: FieldString},
		"Phone":   {APIName: "Phone", Type: FieldString},
	})
	for _, objectName := range []string{"Account", "Contact", "Opportunity", "Pricebook2", "Product2", "Case", "Event", "Campaign", "Order", "Contract", "Asset"} {
		existing := append([]RecordTypeInfo(nil), org.Objects[objectName].Definition.RecordTypes...)
		EnsureStandardObject(org, objectName)
		if len(existing) > 0 {
			state := org.Objects[objectName]
			state.Definition.RecordTypes = existing
			org.Objects[objectName] = state
		}
	}

	orgID := platformOrgID(org)
	profileID := ID(DefaultProfileID)
	minimumAccessProfileID := ID("00e000000000002")
	chatterExternalProfileID := ID("00e000000000003")
	standardPlatformUserProfileID := ID("00e000000000004")
	standardUserProfileID := ID("00e000000000005")
	marketingUserProfileID := ID("00e000000000006")
	customerCommunityLoginProfileID := ID("00e000000000008")
	chatterFreeProfileID := ID("00e000000000011")
	salesforceLicenseID := ID(DefaultSalesforceLicenseID)
	// License 100000000000002 keeps its identity; native names the
	// PID_Customer_Community_Login license "Customer Community Login".
	customerCommunityLoginLicenseID := ID("100000000000002")
	chatterFreeLicenseID := ID("100000000000005")
	userID := ID(DefaultUserID)
	assignmentID := seededInventoryID("0Pa", 1)
	putSeedRecord(org, "Pricebook2", Record{
		ID:     ID("01s000000000001"),
		Object: "Pricebook2",
		Fields: map[string]Value{
			"Name":       StringValue("Standard Price Book"),
			"IsActive":   BooleanValue(true),
			"IsStandard": BooleanValue(true),
		},
	})
	ensureOpportunityStageData(org)
	ensureLeadStatusData(org)
	ensureTaskStatusData(org)
	ensureTaskPriorityData(org)
	ensureDefaultBusinessHours(org)
	ensureDefaultDuplicateRules(org)
	replaceStaleOrganizationRecords(org, orgID)
	putSeedRecord(org, "Organization", Record{
		ID:     orgID,
		Object: "Organization",
		Fields: map[string]Value{
			"Name":                 StringValue("GLADE Local Org"),
			"InstanceName":         StringValue("LOCAL"),
			"IsSandbox":            BooleanValue(true),
			"DefaultLocaleSidKey":  StringValue("en_US"),
			"TimeZoneSidKey":       StringValue("America/Los_Angeles"),
			"LanguageLocaleKey":    StringValue("en_US"),
			"FiscalYearStartMonth": IntegerValue(1),
		},
	})
	reconcileSeedOrganizationEdition(org, true)
	salesforceLicense := Record{
		ID:     salesforceLicenseID,
		Object: "UserLicense",
		Fields: map[string]Value{
			"Name":                 StringValue("Salesforce"),
			"Status":               StringValue("Active"),
			"MasterLabel":          StringValue("Salesforce"),
			"LicenseDefinitionKey": StringValue("SFDC"),
			"TotalLicenses":        IntegerValue(2),
			// The seeded running user occupies one seat.
			"UsedLicenses": IntegerValue(1),
		},
	}
	// Preserve seat counts (or explicit nulls) supplied by an existing fixture
	// under any casing.
	storedSalesforceLicense, stored := org.Objects["UserLicense"].Records[salesforceLicenseID]
	for _, field := range []string{"TotalLicenses", "UsedLicenses"} {
		if _, present := storedSalesforceLicense.GetField(field); present || storedSalesforceLicense.HasExplicitNull(field) {
			delete(salesforceLicense.Fields, field)
		}
	}
	// Fixtures reuse this Id for other licenses, which get no used-seat default.
	if stored {
		for field, want := range map[string]string{"LicenseDefinitionKey": "SFDC", "Name": "Salesforce"} {
			if got, present := storedSalesforceLicense.GetField(field); present && got.String != want {
				delete(salesforceLicense.Fields, "UsedLicenses")
			}
		}
	}
	putSeedRecord(org, "UserLicense", salesforceLicense)
	putSeedRecord(org, "UserLicense", Record{
		ID:     customerCommunityLoginLicenseID,
		Object: "UserLicense",
		Fields: map[string]Value{
			"Name":                 StringValue("Customer Community Login"),
			"LicenseDefinitionKey": StringValue("PID_Customer_Community_Login"),
		},
	})
	// profile_usertype P1 (API 62.0 and 67.0) links Chatter External User to
	// Chatter External/CSN_External_User and Standard Platform User to
	// Salesforce Platform/AUL.
	chatterExternalLicenseID := ensureInventoryUserLicense(org, "Chatter External", chatterExternalLicenseKey)
	salesforcePlatformLicenseID := ensureInventoryUserLicense(org, "Salesforce Platform", salesforcePlatformLicenseKey)
	// Owned API62/64/67 observations establish this built-in profile and
	// linked license. Their permission records were not captured.
	putSeedRecord(org, "UserLicense", Record{
		ID:     chatterFreeLicenseID,
		Object: "UserLicense",
		Fields: map[string]Value{
			"Name":                 StringValue("Chatter Free"),
			"LicenseDefinitionKey": StringValue("CSN_User"),
		},
	})
	putSeedRecord(org, "Profile", Record{
		ID:     chatterFreeProfileID,
		Object: "Profile",
		Fields: map[string]Value{
			"Name":          StringValue("Chatter Free User"),
			"UserType":      StringValue("CsnOnly"),
			"UserLicenseId": IDValue(chatterFreeLicenseID),
		},
	})
	profiles := org.Objects["Profile"]
	freeProfile := profiles.Records[chatterFreeProfileID].Clone()
	applyCapturedProfilePermissions(freeProfile.Fields, "Chatter Free User")
	profiles.PutRecord(chatterFreeProfileID, freeProfile)
	putSeedRecord(org, "Profile", Record{
		ID:     profileID,
		Object: "Profile",
		Fields: administratorSeedFields(org, "Profile", profileID, bootstrapProfileSeedFields(profileID)),
	})
	putSeedRecord(org, "Profile", Record{
		ID:     minimumAccessProfileID,
		Object: "Profile",
		Fields: bootstrapProfileSeedFields(minimumAccessProfileID),
	})
	putSeedRecord(org, "Profile", Record{
		ID:     chatterExternalProfileID,
		Object: "Profile",
		Fields: profileSeedFields("Chatter External User", chatterExternalLicenseID),
	})
	putSeedRecord(org, "Profile", Record{
		ID:     standardPlatformUserProfileID,
		Object: "Profile",
		Fields: profileSeedFields("Standard Platform User", salesforcePlatformLicenseID),
	})
	putSeedRecord(org, "Profile", Record{
		ID:     standardUserProfileID,
		Object: "Profile",
		Fields: bootstrapProfileSeedFields(standardUserProfileID),
	})
	for _, name := range []string{"Contract Manager", "Solution Manager"} {
		putDefaultSetupRecord(org, "Profile", "Name", 13, map[string]Value{
			"Name": StringValue(name), "UserType": StringValue("Standard"), "UserLicenseId": IDValue(salesforceLicenseID),
		})
	}
	putSeedRecord(org, "Profile", Record{
		ID:     marketingUserProfileID,
		Object: "Profile",
		Fields: bootstrapProfileSeedFields(marketingUserProfileID),
	})
	putSeedRecord(org, "Profile", Record{
		ID:     customerCommunityLoginProfileID,
		Object: "Profile",
		Fields: bootstrapProfileSeedFields(customerCommunityLoginProfileID),
	})
	migrateLegacyLicenseSeeds(org, salesforceLicenseID, customerCommunityLoginLicenseID, chatterExternalLicenseID, salesforcePlatformLicenseID)
	ensureDefaultUserRoles(org)
	putSeedRecord(org, "User", Record{
		ID:     userID,
		Object: "User",
		Fields: map[string]Value{
			"Username":          StringValue("system@example.invalid"),
			"FirstName":         StringValue("System"),
			"LastName":          StringValue("User"),
			"Name":              StringValue("System User"),
			"Alias":             StringValue("system"),
			"Email":             StringValue("system@example.invalid"),
			"ProfileId":         IDValue(profileID),
			"UserRoleId":        NullValue(),
			"IsActive":          BooleanValue(true),
			"UserType":          StringValue("Standard"),
			"LocaleSidKey":      StringValue("en_US"),
			"LanguageLocaleKey": StringValue("en_US"),
			"TimeZoneSidKey":    StringValue("America/Los_Angeles"),
			"EmailEncodingKey":  StringValue("UTF-8"),
		},
	})
	seedMarketingUserFlag(org)
	ensureAutomatedProcess(org, orgID)
	putSeedRecord(org, "UserLogin", Record{
		ID:     "0Yw000000000001",
		Object: "UserLogin",
		Fields: map[string]Value{
			"UserId":   IDValue(userID),
			"IsFrozen": BooleanValue(false),
		},
	})
	profilePermissionSets := seedStandardPermissionInventory(org)
	putSeedRecord(org, "PermissionSetAssignment", Record{
		ID:     assignmentID,
		Object: "PermissionSetAssignment",
		Fields: map[string]Value{
			"AssigneeId":      IDValue(userID),
			"PermissionSetId": IDValue(profilePermissionSets["System Administrator"]),
			"IsActive":        BooleanValue(true),
		},
	})
	// Repoint persisted legacy rows before the dependent seeds run, so a
	// migrated ObjectPermissions row is found by parent and object instead of
	// being seeded a second time.
	migrateLegacyPermissionInventory(org, profilePermissionSets)
	seedStandardProfileFieldPermissions(org, profilePermissionSets)
	// Native standard_permission_set_rows lists no Account or Contact row whose
	// parent is a profile ID, so the seed adds none (APIs 50.0 through 68.0).
	putSeedRecord(org, "ObjectPermissions", Record{
		ID:     ID("110000000000002"),
		Object: "ObjectPermissions",
		Fields: map[string]Value{
			"ParentId":          IDValue(marketingUserProfileID),
			"SobjectType":       StringValue("Case"),
			"PermissionsRead":   BooleanValue(true),
			"PermissionsCreate": BooleanValue(true),
			"PermissionsEdit":   BooleanValue(true),
			"PermissionsDelete": BooleanValue(false),
		},
	})
	seedStandardProfileObjectPermissions(org, profilePermissionSets)
	seedStandardPermissionSetRows(org)
	ensureRecordTypeRecords(org)
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	for object, sequence := range map[string]uint64{
		"Organization":            1,
		"Profile":                 11,
		"UserLicense":             5,
		"UserRole":                1,
		"User":                    2,
		"PermissionSet":           11,
		"PermissionSetAssignment": 1,
		"FieldPermissions":        1,
		"ObjectPermissions":       8,
		"SetupEntityAccess":       1,
		"OpportunityStage":        10,
		"LeadStatus":              4,
		"RecordType":              maxRecordTypeSequence(*org),
	} {
		if org.IDSequences[object] < sequence {
			org.IDSequences[object] = sequence
		}
	}
	// seedStandardPermissionInventory already installed the default community
	// and package licenses; a second pass costs ~10 ms per org seed and adds
	// nothing.
	ensureOrganizationGroups(org)
}

const marketingUserFlag = "UserPermissionsMarketingUser"

// seedMarketingUserFlag sets the Marketing User flag of the user the org starts
// with. A user a test inserts does not have it. In the captured org with a
// namespace the first user did not have it either, so there the user goes without
// until something writes it, as in Glade 0.4.3.
//
// NATIVE PfSelf shipped_profile_access/org.tsv istest 50.0-68.0
// NATIVE GpnPfSelf namespaced_profile_access/org.tsv istest 50.0-68.0
func seedMarketingUserFlag(org *OrgState) {
	if org.Namespace == "" {
		putSeedRecord(org, "User", Record{ID: DefaultUserID, Object: "User", Fields: map[string]Value{marketingUserFlag: BooleanValue(true)}})
		return
	}
	if !SeededMarketingUserFlag(org.Objects["User"].Records[DefaultUserID]) {
		return
	}
	users, _ := EnsureMutableObjectRecords(org, "User")
	record := users.Records[DefaultUserID].Clone()
	delete(record.Fields, marketingUserFlag)
	users.PutRecord(DefaultUserID, record)
	org.Objects["User"] = *users
}

// SeededMarketingUserFlag reports a user whose Marketing User flag is the
// seed's: the user the org starts with, not written since.
func SeededMarketingUserFlag(user Record) bool {
	return IDsEqual(user.ID, DefaultUserID) && user.Fields[marketingUserFlag].Boolean && user.System.LastModifiedDate == deterministicSeedSystemTimestamp
}

func displayOrgID(id string) string {
	if len(id) != 15 {
		return id
	}
	const checksumChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	var suffix strings.Builder
	suffix.Grow(3)
	for chunk := 0; chunk < 3; chunk++ {
		mask := 0
		for bit := 0; bit < 5; bit++ {
			ch := id[chunk*5+bit]
			if ch >= 'A' && ch <= 'Z' {
				mask |= 1 << bit
			}
		}
		suffix.WriteByte(checksumChars[mask])
	}
	return id + suffix.String()
}

// ensureTaskPriorityData materializes Task.Priority setup metadata. An existing
// table remains authoritative, including configured high-priority flags and IDs.
func ensureTaskPriorityData(org *OrgState) {
	if len(org.Objects["TaskPriority"].Records) != 0 {
		return
	}
	EnsureStandardObject(org, "Task")
	priorityField := org.Objects["Task"].Definition.Fields["Priority"]
	ensureObject(org, "TaskPriority", "01J", map[string]Field{
		"MasterLabel":    {APIName: "MasterLabel", Type: FieldString},
		"ApiName":        {APIName: "ApiName", Type: FieldString},
		"IsHighPriority": {APIName: "IsHighPriority", Type: FieldBoolean},
		"IsDefault":      {APIName: "IsDefault", Type: FieldBoolean},
		"SortOrder":      {APIName: "SortOrder", Type: FieldInteger},
	})
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	next := org.IDSequences["TaskPriority"]
	hasDefault := false
	for _, entry := range priorityField.PicklistValues {
		hasDefault = hasDefault || entry.Default
	}
	for i, entry := range priorityField.PicklistValues {
		var id ID
		for {
			next++
			id = ID("01J" + leftPadBase36(next, 12))
			used := false
			// Several setup objects share this prefix, including LeadStatus.
			for _, object := range org.Objects {
				if _, _, found := LookupRecordByID(object.Records, id); found {
					used = true
					break
				}
			}
			if !used {
				break
			}
		}
		label := entry.Label
		if label == "" {
			label = entry.Value
		}
		isDefault := entry.Default || (!hasDefault && entry.Value == priorityField.DefaultValue)
		putSeedRecord(org, "TaskPriority", Record{ID: id, Object: "TaskPriority", Fields: map[string]Value{
			"MasterLabel": StringValue(label), "ApiName": StringValue(entry.Value),
			"IsDefault": BooleanValue(isDefault), "IsHighPriority": BooleanValue(entry.Value == "High"),
			"SortOrder": IntegerValue(int64(i + 1)),
		}})
	}
	org.IDSequences["TaskPriority"] = next
}

// ensureTaskStatusData supplies the default status metadata for an empty local org.
// A populated table is authoritative, including its labels and closed flags.
func ensureTaskStatusData(org *OrgState) {
	if len(org.Objects["TaskStatus"].Records) != 0 {
		return
	}
	ensureObject(org, "TaskStatus", "01J", map[string]Field{
		"MasterLabel": {APIName: "MasterLabel", Type: FieldString},
		"ApiName":     {APIName: "ApiName", Type: FieldString},
		"IsClosed":    {APIName: "IsClosed", Type: FieldBoolean},
		"IsDefault":   {APIName: "IsDefault", Type: FieldBoolean},
		"SortOrder":   {APIName: "SortOrder", Type: FieldInteger},
	})
	statuses := []struct {
		label     string
		apiName   string
		closed    bool
		isDefault bool
		sortOrder int64
	}{
		{"Not Started", "Not Started", false, true, 1},
		{"In Progress", "In Progress", false, false, 2},
		{"Completed", "Completed", true, false, 3},
		{"Waiting on someone else", "Waiting on someone else", false, false, 4},
		{"Deferred", "Deferred", false, false, 5},
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	next := org.IDSequences["TaskStatus"]
	for _, status := range statuses {
		var id ID
		for {
			next++
			id = ID("01J" + leftPadBase36(next, 12))
			used := false
			// LeadStatus uses the same prefix. Check existing record identity,
			// including equivalent 18-character IDs, before choosing a seed ID.
			for _, object := range org.Objects {
				if _, _, found := LookupRecordByID(object.Records, id); found {
					used = true
					break
				}
			}
			if !used {
				break
			}
		}
		putSeedRecord(org, "TaskStatus", Record{
			ID: id, Object: "TaskStatus",
			Fields: map[string]Value{
				"MasterLabel": StringValue(status.label), "ApiName": StringValue(status.apiName),
				"IsClosed": BooleanValue(status.closed), "IsDefault": BooleanValue(status.isDefault),
				"SortOrder": IntegerValue(status.sortOrder),
			},
		})
	}
	org.IDSequences["TaskStatus"] = next
}

// ensureLeadStatusData provides the standard conversion metadata queried by Apex.
func ensureLeadStatusData(org *OrgState) {
	ensureObject(org, "LeadStatus", "01J", map[string]Field{
		"MasterLabel": {APIName: "MasterLabel", Type: FieldString},
		"ApiName":     {APIName: "ApiName", Type: FieldString},
		"IsConverted": {APIName: "IsConverted", Type: FieldBoolean},
		"IsDefault":   {APIName: "IsDefault", Type: FieldBoolean},
		"SortOrder":   {APIName: "SortOrder", Type: FieldInteger},
	})
	for i, status := range standardLeadStatusPicklist {
		putSeedRecord(org, "LeadStatus", Record{
			ID: ID("01J" + leftPadBase36(uint64(i+1), 12)), Object: "LeadStatus",
			Fields: map[string]Value{
				"MasterLabel": StringValue(status.Value), "ApiName": StringValue(status.Value),
				"IsConverted": BooleanValue(i == 2), "IsDefault": BooleanValue(status.Default),
				"SortOrder": IntegerValue(int64(i + 1)),
			},
		})
	}
}

// ensureOpportunityStageData seeds the standard OpportunityStage rows that a real
// Salesforce org ships with. Tests commonly resolve a valid StageName by querying
// OpportunityStage (e.g. SELECT MasterLabel FROM OpportunityStage WHERE IsWon = TRUE)
// rather than hardcoding a label, so an empty table leaves StageName blank and
// Opportunity inserts fail REQUIRED_FIELD_MISSING [StageName].
func ensureOpportunityStageData(org *OrgState) {
	ensureObject(org, "OpportunityStage", "08i", map[string]Field{
		"MasterLabel":          {APIName: "MasterLabel", Type: FieldString},
		"ApiName":              {APIName: "ApiName", Type: FieldString},
		"IsActive":             {APIName: "IsActive", Type: FieldBoolean},
		"IsWon":                {APIName: "IsWon", Type: FieldBoolean},
		"IsClosed":             {APIName: "IsClosed", Type: FieldBoolean},
		"ForecastCategoryName": {APIName: "ForecastCategoryName", Type: FieldString},
		"DefaultProbability":   {APIName: "DefaultProbability", Type: FieldDecimal},
		"SortOrder":            {APIName: "SortOrder", Type: FieldInteger},
	})
	stages := []struct {
		label       string
		won         bool
		closed      bool
		probability string
		forecast    string
	}{
		{"Prospecting", false, false, "10", "Pipeline"},
		{"Qualification", false, false, "10", "Pipeline"},
		{"Needs Analysis", false, false, "20", "Pipeline"},
		{"Value Proposition", false, false, "50", "Pipeline"},
		{"Id. Decision Makers", false, false, "60", "Pipeline"},
		{"Perception Analysis", false, false, "70", "Pipeline"},
		{"Proposal/Price Quote", false, false, "75", "Best Case"},
		{"Negotiation/Review", false, false, "90", "Best Case"},
		{"Closed Won", true, true, "100", "Closed"},
		{"Closed Lost", false, true, "0", "Omitted"},
	}
	for i, stage := range stages {
		id := ID("08i" + leftPadBase36(uint64(i+1), 12))
		putSeedRecord(org, "OpportunityStage", Record{
			ID:     id,
			Object: "OpportunityStage",
			Fields: map[string]Value{
				"MasterLabel":          StringValue(stage.label),
				"ApiName":              StringValue(stage.label),
				"IsActive":             BooleanValue(true),
				"IsWon":                BooleanValue(stage.won),
				"IsClosed":             BooleanValue(stage.closed),
				"ForecastCategoryName": StringValue(stage.forecast),
				"DefaultProbability":   DecimalValue(stage.probability),
				"SortOrder":            IntegerValue(int64(i + 1)),
			},
		})
	}
}

// License definition keys of the inventory licenses linked to the seeded
// Chatter External User and Standard Platform User profiles.
const (
	chatterExternalLicenseKey    = "CSN_External_User"
	salesforcePlatformLicenseKey = "AUL"
)

// bootstrapProfileSeedFields records the original fields of the reserved
// fixture profiles. Shape migration compares against these originals so a
// changed seed field is never mistaken for untouched data. Chatter External
// User and Standard Platform User use the inventory license ID the seeder gives
// a fresh org; a profile seeded with another license is treated as changed.
func bootstrapProfileSeedFields(id ID) map[string]Value {
	const salesforce ID = DefaultSalesforceLicenseID
	const communityLogin ID = "100000000000002"
	switch id {
	case ID(DefaultProfileID):
		return profileSeedFields("System Administrator", salesforce)
	case "00e000000000002":
		return profileSeedFields("Minimum Access - Salesforce", salesforce)
	case "00e000000000003":
		return profileSeedFields("Chatter External User", inventoryUserLicenseSeedID(chatterExternalLicenseKey))
	case "00e000000000004":
		return profileSeedFields("Standard Platform User", inventoryUserLicenseSeedID(salesforcePlatformLicenseKey))
	case "00e000000000005":
		return profileSeedFields("Standard User", salesforce)
	case "00e000000000006":
		return profileSeedFields("Marketing User", salesforce)
	case "00e000000000008":
		return profileSeedFieldsWithUserType("Customer Community Login User", communityLogin, "CspLitePortal")
	default:
		return nil
	}
}

func profileSeedFields(name string, licenseID ID) map[string]Value {
	userType := "Standard"
	switch name {
	case "Chatter External User":
		userType = "CsnOnly"
	}
	return profileSeedFieldsWithUserType(name, licenseID, userType)
}

func profileSeedFieldsWithUserType(name string, licenseID ID, userType string) map[string]Value {
	fields := map[string]Value{
		"Name":          StringValue(name),
		"UserLicenseId": IDValue(licenseID),
		"UserType":      StringValue(userType),
	}
	applyCapturedProfilePermissions(fields, name)
	if name == "System Administrator" {
		fields["PermissionsInstallMultiforce"] = BooleanValue(true)
	}
	return fields
}

// capturedProfilePermissions lists the flags observed as true on the standard
// profiles in a fresh Developer scratch org (API 62.0 and 67.0 agree). The
// profile-owned permission set carries the same values. Every other flag in
// profilePermissionFlags is false for these profiles.
var capturedProfilePermissions = map[string][]string{
	"System Administrator": {"CustomizeApplication", "ModifyAllData", "AuthorApex", "ViewAllData", "EditPublicTemplates", "ManageSolutions", "ActivateContract"},
	"Marketing User":       {"EditPublicTemplates"},
}

var profilePermissionFlags = []string{"CustomizeApplication", "ModifyAllData", "AuthorApex", "ViewAllData", "EditPublicTemplates", "ManageSolutions", "ActivateContract"}

// uncapturedProfileLegacyFlags keeps the pre-capture seed for profiles that no
// native row covers (the guest profiles). Their values are not claimed native.
var uncapturedProfileLegacyFlags = []string{"ModifyAllData", "EditPublicTemplates", "ManageSolutions", "ActivateContract"}

var capturedProfileNames = map[string]bool{
	"System Administrator": true, "Marketing User": true, "Standard User": true,
	"Minimum Access - Salesforce": true, "Standard Platform User": true,
	"Chatter External User": true, "Customer Community Login User": true, "Chatter Free User": true,
}

func applyCapturedProfilePermissions(fields map[string]Value, profileName string) {
	if !capturedProfileNames[profileName] {
		for _, flag := range uncapturedProfileLegacyFlags {
			fields["Permissions"+flag] = BooleanValue(false)
		}
		return
	}
	for _, flag := range profilePermissionFlags {
		fields["Permissions"+flag] = BooleanValue(false)
	}
	for _, flag := range capturedProfilePermissions[profileName] {
		fields["Permissions"+flag] = BooleanValue(true)
	}
	// Direct Profile and profile-owned PermissionSet queries in
	// user_manage_users/permission_values/org.tsv record both fields at API
	// 62.0 and 67.0: true for the administrator, false for the other seven.
	isAdministrator := profileName == "System Administrator"
	if isAdministrator {
		for _, flag := range systemAdministratorPermissionDefaults {
			fields[flag] = BooleanValue(true)
		}
	}
	fields["PermissionsManageUsers"] = BooleanValue(isAdministrator)
	fields["PermissionsManageInternalUsers"] = BooleanValue(isAdministrator)
}

// SF193 establishes the default BusinessHours record used by a fresh org.
// Salesforce's default scratch org calendar is 24x7 in America/Los_Angeles;
// the zero-to-zero day bounds represent a full-day window.
func ensureDefaultBusinessHours(org *OrgState) {
	EnsureStandardObject(org, "BusinessHours")
	for _, record := range org.Objects["BusinessHours"].Records {
		if value := record.Fields["IsDefault"]; value.Kind == ValueBoolean && value.Boolean {
			return
		}
	}
	putSeedRecord(org, "BusinessHours", Record{
		ID: ID("01m000000000001"), Object: "BusinessHours",
		Fields: map[string]Value{
			"Name":            StringValue("Default"),
			"IsDefault":       BooleanValue(true),
			"IsActive":        BooleanValue(true),
			"TimeZoneSidKey":  StringValue("America/Los_Angeles"),
			"MondayStartTime": StringValue("00:00:00.000Z"), "MondayEndTime": StringValue("00:00:00.000Z"),
			"TuesdayStartTime": StringValue("00:00:00.000Z"), "TuesdayEndTime": StringValue("00:00:00.000Z"),
			"WednesdayStartTime": StringValue("00:00:00.000Z"), "WednesdayEndTime": StringValue("00:00:00.000Z"),
			"ThursdayStartTime": StringValue("00:00:00.000Z"), "ThursdayEndTime": StringValue("00:00:00.000Z"),
			"FridayStartTime": StringValue("00:00:00.000Z"), "FridayEndTime": StringValue("00:00:00.000Z"),
			"SaturdayStartTime": StringValue("00:00:00.000Z"), "SaturdayEndTime": StringValue("00:00:00.000Z"),
			"SundayStartTime": StringValue("00:00:00.000Z"), "SundayEndTime": StringValue("00:00:00.000Z"),
		},
	})
}

// Sites exposes standard guest profiles backed by guest licenses. SF194
// confirms that an uninserted User with one of these profiles runs as Guest.
func ensureSitesGuestProfiles(org *OrgState) {
	EnsureStandardObject(org, "UserLicense")
	EnsureStandardObject(org, "Profile")
	for _, seed := range []struct {
		profileID   ID
		profileName string
		licenseID   ID
		licenseName string
		licenseKey  string
	}{
		{ID("00e000000000009"), "Standard Guest", ID("100000000000003"), "Guest", "GUEST"},
		{ID("00e000000000010"), "Guest License User", ID("100000000000004"), "Guest User License", "PID_Guest_User"},
	} {
		putSeedRecord(org, "UserLicense", Record{ID: seed.licenseID, Object: "UserLicense", Fields: map[string]Value{
			"Name": StringValue(seed.licenseName), "LicenseDefinitionKey": StringValue(seed.licenseKey),
		}})
		putSeedRecord(org, "Profile", Record{ID: seed.profileID, Object: "Profile", Fields: profileSeedFieldsWithUserType(seed.profileName, seed.licenseID, "Guest")})
	}
}

const localSiteID ID = "0DM000000000001"
const localSiteGuestID ID = "005000000000G01"

func ensureLocalSiteRecords(org *OrgState, seedSite bool) {
	for _, site := range org.Objects["Site"].Records {
		if site.Fields["SiteType"].String == "Visualforce" {
			return
		}
	}
	userID := ID(DefaultUserID)
	guestID := localSiteGuestID
	if _, ok := org.Objects["User"]; ok {
		putSeedRecord(org, "User", Record{
			ID:     guestID,
			Object: "User",
			Fields: map[string]Value{
				"Username":          StringValue("guest@example.invalid"),
				"Alias":             StringValue("guest"),
				"Email":             StringValue("guest@example.invalid"),
				"IsActive":          BooleanValue(true),
				"UserType":          StringValue("Guest"),
				"LocaleSidKey":      StringValue("en_US"),
				"LanguageLocaleKey": StringValue("en_US"),
				"TimeZoneSidKey":    StringValue("UTC"),
				"EmailEncodingKey":  StringValue("UTF-8"),
			},
		})
	}
	if !seedSite {
		return
	}
	putSeedRecord(org, "Site", Record{
		ID:     localSiteID,
		Object: "Site",
		Fields: map[string]Value{
			"Name":          StringValue("LocalSite"),
			"MasterLabel":   StringValue("Local Site"),
			"Subdomain":     StringValue("local"),
			"UrlPathPrefix": StringValue("local"),
			"SiteType":      StringValue("ChatterNetwork"),
			"AdminId":       IDValue(userID),
			"GuestUserId":   IDValue(guestID),
			"IsActive":      BooleanValue(true),
		},
	})
}

func maxRecordTypeSequence(org OrgState) uint64 {
	var max uint64
	for id := range org.Objects["RecordType"].Records {
		text := string(id)
		if len(text) < 4 || !strings.HasPrefix(text, "012") {
			continue
		}
		sequence, err := strconv.ParseUint(text[3:], 36, 64)
		if err != nil {
			continue
		}
		if sequence > max {
			max = sequence
		}
	}
	return max
}

func ensureRecordTypeObject(org *OrgState) {
	fields := map[string]Field{
		"Name":            {APIName: "Name", Type: FieldString},
		"DeveloperName":   {APIName: "DeveloperName", Type: FieldString},
		"NamespacePrefix": {APIName: "NamespacePrefix", Type: FieldString},
		"SobjectType":     {APIName: "SobjectType", Type: FieldString},
		"IsActive":        {APIName: "IsActive", Type: FieldBoolean},
		"Description":     {APIName: "Description", Type: FieldString},
	}
	if recordTypeSeedIncludesPersonField(org) {
		fields["IsPersonType"] = Field{APIName: "IsPersonType", Type: FieldBoolean}
	}
	ensureObject(org, "RecordType", "012", fields)
}

// Keep the original bootstrap field when the org shape is unknown.
func recordTypeSeedIncludesPersonField(org *OrgState) bool {
	features := org.ResolvedFeaturesReadOnly()
	return features == nil || hasCanonicalFeature(features, project.UnspecifiedStandardFieldShape) || hasCanonicalFeature(features, "PersonAccounts")
}

type recordTypeSeedContext struct {
	usedIDs             map[ID]bool
	usedIDObjects       map[ID]string
	usedIDRecordTypes   map[ID]string
	existingRecordTypes map[string]ID
	next                uint64
}

func newRecordTypeSeedContext(org *OrgState) recordTypeSeedContext {
	ctx := recordTypeSeedContext{
		usedIDs:             make(map[ID]bool),
		usedIDObjects:       make(map[ID]string),
		usedIDRecordTypes:   make(map[ID]string),
		existingRecordTypes: make(map[string]ID),
		next:                1,
	}
	if recordTypeObject := org.Objects["RecordType"]; len(recordTypeObject.Records) > 0 {
		for id, record := range recordTypeObject.Records {
			ctx.usedIDs[id] = true
			objectName := record.Fields["SobjectType"].String
			ctx.usedIDObjects[id] = objectName
			developerName := record.Fields["DeveloperName"].String
			if objectName != "" && developerName != "" {
				key := recordTypeSeedKey(objectName, developerName, recordTypeSeedNamespace(record))
				ctx.existingRecordTypes[key] = id
				ctx.usedIDRecordTypes[id] = key
			}
		}
	}
	return ctx
}

func ensureRecordTypeRecords(org *OrgState) {
	ctx := newRecordTypeSeedContext(org)
	objectNames := objectNamesFromOrg(*org)
	sort.Strings(objectNames)
	for _, objectName := range objectNames {
		ensureRecordTypeRecordsForObjectWithContext(org, objectName, &ctx)
	}
}

func ensureRecordTypeRecordsForObject(org *OrgState, objectName string) {
	ctx := newRecordTypeSeedContext(org)
	ensureRecordTypeRecordsForObjectWithContext(org, objectName, &ctx)
}

func ensureRecordTypeRecordsForObjectWithContext(org *OrgState, objectName string, ctx *recordTypeSeedContext) {
	if objectName == "RecordType" {
		return
	}
	object, ok := org.Objects[objectName]
	if !ok {
		return
	}
	// Record-type IDs, defaults and the lookup field are written below.
	// Runtime seeds can share this definition with other orgs, so privatize
	// what is written: the record type list always, and the field map and
	// metadata only when RecordTypeId or the policy snapshot must be added.
	if len(object.Definition.RecordTypes) == 0 && objectName == "Account" {
		object.Definition.RecordTypes = []RecordTypeInfo{{
			DeveloperName: "Business",
			Name:          "Business Account",
			Active:        true,
			Available:     true,
			Default:       true,
		}}
	}
	if recordTypeIDFieldNeedsWrite(object.Definition) {
		object.Definition = object.Definition.Clone()
	} else if len(object.Definition.RecordTypes) != 0 {
		// Entries are replaced whole below; PicklistDefaults maps are never
		// written, so a shallow copy of the list is enough.
		object.Definition.RecordTypes = append([]RecordTypeInfo(nil), object.Definition.RecordTypes...)
	}
	defaultedPersonAccount := false
	if objectName == "Account" {
		for _, info := range object.Definition.RecordTypes {
			if recordTypeIsPersonType(objectName, info) && info.Default {
				defaultedPersonAccount = true
				break
			}
		}
	}
	EnsureRecordTypeIDField(&object.Definition)
	for i, info := range object.Definition.RecordTypes {
		// Master is a describe-only mapping, not a queryable RecordType row.
		if strings.EqualFold(info.DeveloperName, "Master") {
			info.ID = ID("012000000000000AAA")
			object.Definition.RecordTypes[i] = info
			continue
		}
		if objectName == "Account" && !defaultedPersonAccount && recordTypeIsPersonType(objectName, info) && (info.Active || info.Available) {
			info.Default = true
			defaultedPersonAccount = true
		}
		namespacePrefix := recordTypeNamespacePrefix(*org, info)
		seedKey := recordTypeSeedKey(objectName, info.DeveloperName, namespacePrefix)
		fallbackSeedKey := ""
		if info.ID == "" {
			if existingID, ok := ctx.existingRecordTypes[seedKey]; ok {
				info.ID = existingID
			} else if namespacePrefix != "" {
				fallbackSeedKey = recordTypeSeedKey(objectName, info.DeveloperName, "")
				if existingID, ok := ctx.existingRecordTypes[fallbackSeedKey]; ok {
					info.ID = existingID
				}
			}
		}
		if info.ID == "" || !recordTypeIDReusable(info.ID, seedKey, fallbackSeedKey, ctx.usedIDs, ctx.usedIDObjects, ctx.usedIDRecordTypes, objectName) {
			info.ID, ctx.next = nextUnusedRecordTypeID(ctx.usedIDs, ctx.next)
		}
		ctx.usedIDs[info.ID] = true
		ctx.usedIDObjects[info.ID] = objectName
		ctx.usedIDRecordTypes[info.ID] = seedKey
		if info.Name == "" {
			info.Name = info.DeveloperName
		}
		object.Definition.RecordTypes[i] = info
		// Seed updates must not mutate records shared with runtime snapshots.
		EnsureMutableObjectRecords(org, "RecordType")
		putSeedRecord(org, "RecordType", Record{
			ID:     info.ID,
			Object: "RecordType",
			Fields: map[string]Value{
				"Name":            StringValue(info.Name),
				"DeveloperName":   StringValue(info.DeveloperName),
				"NamespacePrefix": StringValue(namespacePrefix),
				"SobjectType":     StringValue(objectName),
				"IsActive":        BooleanValue(info.Active),
				"IsPersonType":    BooleanValue(recordTypeIsPersonType(objectName, info)),
				"Description":     StringValue(info.Description),
			},
		})
		ctx.existingRecordTypes[seedKey] = info.ID
	}
	org.Objects[objectName] = object
}

func recordTypeIDReusable(id ID, seedKey, fallbackSeedKey string, used map[ID]bool, usedObjects, usedRecordTypes map[ID]string, objectName string) bool {
	if id == "" || !used[id] {
		return true
	}
	if existingKey := usedRecordTypes[id]; existingKey != "" {
		return existingKey == seedKey || (fallbackSeedKey != "" && existingKey == fallbackSeedKey)
	}
	return strings.EqualFold(usedObjects[id], objectName)
}

func recordTypeSeedKey(objectName, developerName, namespace string) string {
	return strings.ToLower(objectName) + "\x00" + strings.ToLower(developerName) + "\x00" + strings.ToLower(namespace)
}

func recordTypeSeedNamespace(record Record) string {
	value, ok := record.Fields["NamespacePrefix"]
	if !ok || value.Kind != ValueString {
		return ""
	}
	return strings.TrimSpace(value.String)
}

func recordTypeIsPersonType(objectName string, info RecordTypeInfo) bool {
	return strings.EqualFold(objectName, "Account") && info.PersonAccount
}

func recordTypeNamespacePrefix(org OrgState, info RecordTypeInfo) string {
	if org.Namespace == "" || strings.EqualFold(info.DeveloperName, "Master") {
		return ""
	}
	return org.Namespace
}

func nextUnusedRecordTypeID(used map[ID]bool, start uint64) (ID, uint64) {
	next := start
	for {
		id := ID("012" + leftPadBase36(next, 12))
		next++
		if !used[id] {
			return id, next
		}
	}
}

// ResetData removes the org's data. Rows that stand for metadata stay.
func ResetData(org *OrgState) {
	resetData(org, keepMetadataRecords)
}

// ClearAllRecords also removes the metadata rows, for a fixture load that
// replaces them.
func ClearAllRecords(org *OrgState) {
	resetData(org, func(string, ObjectState) map[ID]Record { return make(map[ID]Record) })
}

func resetData(org *OrgState, keep func(string, ObjectState) map[ID]Record) {
	org.replacements++
	org.localJobs = nil
	org.localClaim = nil
	for name, object := range org.Objects {
		object.SetRecords(keep(name, object))
		object.PurgedIDs = nil
		org.Objects[name] = object
	}
	org.IDSequences = make(map[string]uint64)
	EnsureDeterministicPlatformData(org)
}

// ProjectMetadataSource marks materialized rows without a package source unit.
// Fixtures do not supply this internal field.
const ProjectMetadataSource = "glade:project-metadata"

func resetMetadataObject(name string, object ObjectState) bool {
	switch name {
	case "ApexClass", "ApexTrigger", "ApexPage", "ApexComponent", "StaticResource", "NamedCredential", "Folder", "Report", "Dashboard", "Document", "EmailTemplate", "EventBusSubscriber":
		return true
	}
	return IsCustomMetadataDefinition(object.Definition) || hasSuffixFold(name, "__mdt")
}

// MarkProjectMetadata also recognizes unmarked rows saved by older versions.
// An ID collision or a matching display name alone does not establish ownership.
func MarkProjectMetadata(org *OrgState, project OrgState) {
	for name, source := range project.Objects {
		if len(source.Records) == 0 || !resetMetadataObject(name, source) {
			continue
		}
		target := org.Objects[name]
		var mutable *ObjectState
		for id, original := range source.Records {
			if original.MetadataSourceUnit == "" && !IsCustomMetadataDefinition(source.Definition) && !hasSuffixFold(name, "__mdt") {
				continue
			}
			row, ok := target.Records[id]
			if !ok || row.MetadataSourceUnit != "" || !reflect.DeepEqual(row.Fields, original.Fields) {
				continue
			}
			if mutable == nil {
				mutable, _ = EnsureMutableObjectRecords(org, name)
			}
			row.MetadataSourceUnit = ProjectMetadataSource
			mutable.PutRecord(id, row)
		}
		if mutable != nil {
			org.Objects[name] = *mutable
		}
	}
}

func keepMetadataRecords(name string, object ObjectState) map[ID]Record {
	kept := make(map[ID]Record)
	if resetMetadataObject(name, object) {
		for id, record := range object.Records {
			if record.MetadataSourceUnit != "" {
				kept[id] = record.Clone()
			}
		}
	}
	return kept
}

// ProjectEmailTemplateID identifies the row materialized from a registry entry.
func ProjectEmailTemplateID(index int) ID {
	return ID(fmt.Sprintf("00X%012d", index+100001))
}

func ResetNonPlatformData(org *OrgState) {
	org.replacements++
	if !IsPlatformObject("AsyncApexJob") {
		org.localJobs = nil
		org.localClaim = nil
	}
	for name, object := range org.Objects {
		if IsPlatformObject(name) {
			continue
		}
		previous := object.Records
		object.SetRecords(keepMetadataRecords(name, object))
		object.PurgedIDs = nil
		if name == "Group" {
			// Organization groups are setup rows; regular and role groups are data.
			for id, record := range previous {
				switch record.Fields["Type"].String {
				case "Organization", "AllCustomerPortal", "PRMOrganization":
					object.PutRecord(id, record.Clone())
				}
			}
		}
		org.Objects[name] = object
		if name != "Group" {
			delete(org.IDSequences, name)
		}
	}
	ensureOrganizationGroups(org)
}

func ResetPlatformData(org *OrgState) {
	org.replacements++
	if IsPlatformObject("AsyncApexJob") {
		org.localJobs = nil
		org.localClaim = nil
	}
	for name, object := range org.Objects {
		if !IsPlatformObject(name) {
			continue
		}
		object.SetRecords(make(map[ID]Record))
		object.PurgedIDs = nil
		org.Objects[name] = object
		delete(org.IDSequences, name)
	}
	EnsureDeterministicPlatformData(org)
}

func IsPlatformObject(name string) bool {
	switch name {
	case "Organization", "Profile", "UserLicense", "PermissionSetLicense", "UserRole", "User", "UserLogin", "PermissionSet", "PermissionSetAssignment", "FieldPermissions", "ObjectPermissions", "SetupEntityAccess", "RecordType", "Site", "Network", "NetworkMember", "PlatformCachePartition", "OpportunityStage", "LeadStatus", "TaskStatus", "TaskPriority":
		return true
	default:
		return false
	}
}

func prefixesForOrg(org OrgState) map[string]string {
	prefixes := make(map[string]string, len(org.Objects))
	for name, object := range org.Objects {
		prefix := object.Definition.KeyPrefix
		if prefix == "" {
			prefix = StandardKeyPrefix(name)
		}
		if prefix != "" {
			prefixes[name] = prefix
		}
	}
	assigned := AssignDeterministicPrefixes(objectNamesFromOrg(org), prefixes)
	names := objectNamesFromOrg(org)
	sort.Strings(names)
	nextCustomSetting := 0
	for _, name := range names {
		object := org.Objects[name]
		if object.Definition.KeyPrefix == "" && IsCustomSettingDefinition(object.Definition) {
			prefix := CustomSettingPrefix(nextCustomSetting)
			nextCustomSetting++
			for prefixInUse(assigned, prefix) {
				prefix = CustomSettingPrefix(nextCustomSetting)
				nextCustomSetting++
			}
			assigned[name] = prefix
		}
	}
	for name, prefix := range assigned {
		prefixes[name] = prefix
	}
	return prefixes
}

func objectNamesFromOrg(org OrgState) []string {
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	return names
}

func ensureObject(org *OrgState, name, prefix string, fields map[string]Field) {
	object := org.Objects[name]
	if ensureObjectIsComplete(object, prefix, fields) {
		return
	}
	object.Definition = object.Definition.Clone()
	if object.Definition.APIName == "" {
		object.Definition.APIName = name
	}
	if object.Definition.KeyPrefix == "" {
		object.Definition.KeyPrefix = prefix
	}
	if name == "PermissionSet" || (name == "RecordType" && org.HasFeatureReadOnly("PersonAccounts")) {
		// Capture project fields before platform seeding adds generated fields.
		snapshotConfiguredStandardPolicyFields(&object.Definition)
	}
	if object.Definition.Fields == nil {
		object.Definition.Fields = make(map[string]Field)
	}
	// Relations is ordered, so add fields by name rather than map order.
	fieldNames := make([]string, 0, len(fields))
	for fieldName := range fields {
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Strings(fieldNames)
	for _, fieldName := range fieldNames {
		field := fields[fieldName]
		existingKey := ""
		if _, ok := object.Definition.Fields[fieldName]; ok {
			existingKey = fieldName
		} else {
			for candidate := range object.Definition.Fields {
				if strings.EqualFold(candidate, fieldName) {
					existingKey = candidate
					break
				}
			}
		}
		if existingKey == "" {
			object.Definition.Fields[fieldName] = field
		} else if field.Required && !object.Definition.Fields[existingKey].Required {
			existing := object.Definition.Fields[existingKey]
			existing.Required = true
			object.Definition.Fields[existingKey] = existing
		}
		if field.Type == FieldReference && field.RelationshipName != "" && len(field.ReferenceTo) > 0 && !hasParentRelationship(object.Definition.Relations, field.RelationshipName) {
			childRelationship := field.ChildRelationshipName
			if childRelationship == "" && strings.HasSuffix(field.APIName, "__c") && !strings.HasSuffix(field.RelationshipName, "__r") {
				childRelationship = field.RelationshipName + "__r"
			}
			object.Definition.Relations = append(object.Definition.Relations, Relationship{
				Field:              field.APIName,
				ParentObjects:      append([]string(nil), field.ReferenceTo...),
				ParentRelationship: field.RelationshipName,
				ChildRelationship:  childRelationship,
				Polymorphic:        len(field.ReferenceTo) > 1,
			})
		}
	}
	if object.Records == nil {
		object.SetRecords(make(map[ID]Record))
	}
	org.Objects[name] = object
}

func hasParentRelationship(relations []Relationship, name string) bool {
	for _, relation := range relations {
		if strings.EqualFold(relation.ParentRelationship, name) {
			return true
		}
	}
	return false
}

// defaultAutomatedProcessUserID keeps the seeded platform user out of the
// zero-padded decimal Ids that test code fabricates for records it never
// inserts. Org user Ids are not sequential, so a fabricated User Id matches
// no user.
const defaultAutomatedProcessUserID = ID("005000000000lo1")

func automatedProcessSeed(automatedProcessUserID, orgID ID) Record {
	automatedProcessProfileID := ID("00e000000000009")
	return Record{
		ID:     automatedProcessUserID,
		Object: "User",
		Fields: map[string]Value{
			"Username":          StringValue("autoproc@" + displayOrgID(string(orgID))),
			"FirstName":         StringValue("Automated"),
			"LastName":          StringValue("Process"),
			"Name":              StringValue(AutomatedProcessName),
			"Alias":             StringValue(AutomatedProcessAlias),
			"Email":             StringValue("automated-process@example.invalid"),
			"ProfileId":         IDValue(automatedProcessProfileID),
			"IsActive":          BooleanValue(true),
			"UserType":          StringValue("AutomatedProcess"),
			"LocaleSidKey":      StringValue("en_US"),
			"LanguageLocaleKey": StringValue("en_US"),
			"TimeZoneSidKey":    StringValue("America/Los_Angeles"),
			"EmailEncodingKey":  StringValue("UTF-8"),
		},
	}
}

func platformOrgID(org *OrgState) ID {
	if id := strings.TrimSpace(org.OrgID); id != "" {
		return ID(id)
	}
	return DefaultOrgID
}

// RemoveSeededAutomatedProcessUser reports whether it removed the untouched
// seed. Imported users and edits at the seed ID belong to the store.
func RemoveSeededAutomatedProcessUser(org *OrgState) bool {
	if org == nil {
		return false
	}
	user, ok := org.Objects["User"].Records[defaultAutomatedProcessUserID]
	if !ok {
		return false
	}
	seed := automatedProcessSeed(defaultAutomatedProcessUserID, platformOrgID(org))
	// Older imports left the previous org's generated username on the seed.
	login, _ := user.GetField("Username")
	if login.String != seed.Fields["Username"].String {
		_, previous, _ := strings.Cut(login.String, "@")
		if len(previous) != 18 || !strings.HasPrefix(previous, DefaultOrgID[:3]) ||
			ValidateID(ID(previous)) != nil || ID(previous).HasInvalidChecksum() {
			return false
		}
		seed = automatedProcessSeed(defaultAutomatedProcessUserID, ID(previous))
	}
	stampSeedSystemFields(&seed)
	// Reseeding can leave the same field under a second spelling.
	for key, value := range user.Fields {
		if expected, found := seed.GetField(key); found && reflect.DeepEqual(expected, value) {
			seed.Fields[key] = expected
		}
	}
	if !reflect.DeepEqual(user, seed) {
		return false
	}
	users, _ := EnsureMutableObjectRecords(org, "User")
	users.DeleteRecord(defaultAutomatedProcessUserID)
	org.Objects["User"] = *users
	return true
}

// replaceStaleOrganizationRecords keeps the single Organization row in step
// with the org ID. When a fixture changes the org ID, the row seeded under the
// previous ID moves to the new one (keeping its field values) instead of
// leaving a second Organization record behind.
func replaceStaleOrganizationRecords(org *OrgState, orgID ID) {
	object, ok := org.Objects["Organization"]
	if !ok || len(object.Records) == 0 {
		return
	}
	// Seed updates must not mutate records shared with runtime snapshots.
	if object.RecordsShared || object.IndexesShared {
		EnsureMutableObjectRecords(org, "Organization")
		object = org.Objects["Organization"]
	}
	_, current := object.Records[orgID]
	changed := false
	for id, record := range object.Records {
		if id == orgID {
			continue
		}
		if !current {
			moved := record.Clone()
			moved.ID = orgID
			object.PutRecord(orgID, moved)
			current = true
		}
		object.DeleteRecord(id)
		changed = true
	}
	if changed {
		org.Objects["Organization"] = object
	}
}

// Only the seeder supplies a missing edition. Project and SQLite refreshes
// may update that default while it still matches its recorded source value.
func reconcileSeedOrganizationEdition(org *OrgState, seedMissing bool) {
	id := ID(strings.TrimSpace(org.OrgID))
	if id == "" {
		id = ID(DefaultOrgID)
	}
	const field = "OrganizationType"
	key, record, found := LookupRecordByID(org.Objects["Organization"].Records, id)
	if !found || record.HasExplicitNull(field) {
		return
	}
	value, present := record.GetField(field)
	if present {
		source, generated := record.InsertDefaults[field]
		if !generated || source.Kind != ValueString || value.Kind != ValueString || value.String != source.String {
			return
		}
	} else if !seedMissing {
		return
	}
	edition := "Developer Edition"
	if org.HasFeature(project.StandardFieldEditionEnterprise) {
		edition = "Enterprise Edition"
	}
	if value.String == edition {
		return
	}
	EnsureMutableObjectRecords(org, "Organization")
	object := org.Objects["Organization"]
	record = object.Records[key].Clone()
	record.Fields[field] = StringValue(edition)
	record.MarkInsertDefault(field, record.Fields[field])
	object.PutRecord(key, record)
	org.Objects["Organization"] = object
}

func putSeedRecord(org *OrgState, objectName string, record Record) {
	if org.Objects[objectName].RecordsShared || org.Objects[objectName].IndexesShared {
		EnsureMutableObjectRecords(org, objectName)
	}
	object := org.Objects[objectName]
	if object.Records == nil {
		object.SetRecords(make(map[ID]Record))
	}
	if existing, exists := object.Records[record.ID]; exists {
		ownFields := existing.Fields == nil
		if ownFields {
			existing.Fields = make(map[string]Value)
		}
		for field, value := range record.Fields {
			if _, ok := existing.Fields[field]; !ok {
				if !ownFields {
					existing.Fields = maps.Clone(existing.Fields)
					ownFields = true
				}
				existing.Fields[field] = value
			}
		}
		stampSeedSystemFields(&existing)
		object.PutRecord(record.ID, existing)
		org.Objects[objectName] = object
		return
	}
	seeded := record.Clone()
	stampSeedSystemFields(&seeded)
	object.PutRecord(record.ID, seeded)
	org.Objects[objectName] = object
}

const deterministicSeedSystemTimestamp = "2000-01-01T00:00:00Z"

func stampSeedSystemFields(record *Record) {
	if record == nil {
		return
	}
	if record.System.CreatedDate == "" {
		record.System.CreatedDate = seedSystemDateTime(record, "CreatedDate")
	}
	if record.System.LastModifiedDate == "" {
		record.System.LastModifiedDate = seedSystemDateTime(record, "LastModifiedDate")
	}
	if record.System.SystemModstamp == "" {
		record.System.SystemModstamp = seedSystemDateTime(record, "SystemModstamp")
	}
	if record.System.CreatedByID == "" {
		record.System.CreatedByID = ID(DefaultUserID)
	}
	if record.System.LastModifiedByID == "" {
		record.System.LastModifiedByID = ID(DefaultUserID)
	}
}

func seedSystemDateTime(record *Record, fieldName string) string {
	if record != nil {
		if value, ok := record.GetField(fieldName); ok && value.Kind == ValueDateTime && strings.TrimSpace(value.String) != "" {
			return value.String
		}
	}
	return deterministicSeedSystemTimestamp
}

func cloneValues(in map[string]Value) map[string]Value {
	if in == nil {
		return nil
	}
	out := make(map[string]Value, len(in))
	for key, value := range in {
		out[key] = value.Clone()
	}
	return out
}

func copySequences(in map[string]uint64) map[string]uint64 {
	if in == nil {
		return nil
	}
	out := make(map[string]uint64, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

// Seed policy and static-only schema evidence are inputs to project loading.
// Neither is an org capability.
func orgCapabilityFeatures(features []string) []string {
	var kept []string
	for i, feature := range features {
		if feature == project.SiteCapabilityOnly || feature == project.QuotesDisabled ||
			strings.HasPrefix(feature, project.StaticOnlyShapeFeaturePrefix) {
			if kept == nil {
				kept = append(make([]string, 0, len(features)), features[:i]...)
			}
			continue
		}
		if kept != nil {
			kept = append(kept, feature)
		}
	}
	if kept == nil {
		return features
	}
	return kept
}
