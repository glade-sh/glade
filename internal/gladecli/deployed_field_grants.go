package gladecli

import (
	"cmp"
	_ "embed"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A permission set or profile can grant a field only if the org has it, the
// field is not required, and the field is not one value inside another (a part
// of a compound field, or a permission or preference of a user, profile or
// organization).
//
// NATIVE field_grants internal/apextest/testdata/conformance/deployed_components/field_grants.tsv deploy 50.0, 62.0, 68.0

type grantAnswer int

const (
	grantUnknown grantAnswer = iota // Glade does not know the field.
	grantAllowed
	grantMissing
	grantRequired
	grantInvalid
)

//go:embed plain_developer_fields.tsv
var plainDeveloperFields string

// plainDeveloperStandardFields holds, by lower-case name, the standard fields
// for which the plain org's answer differs from the catalog's: true for one it
// has. One grant of each field of the common objects was deployed.
//
// NATIVE field_grants internal/gladecli/plain_developer_fields.tsv deploy 50.0, 62.0, 68.0
var plainDeveloperStandardFields = sync.OnceValue(func() map[string]bool {
	fields := make(map[string]bool)
	for line := range strings.Lines(plainDeveloperFields) {
		if cells := strings.Fields(line); len(cells) == 2 {
			fields[strings.ToLower(cells[0])] = cells[1] == "present"
		}
	}
	return fields
})

type customObjectGrants struct{ required, allowed []string }

// customObjectGrantFields holds the standard fields each kind of custom object
// always has.
var customObjectGrantFields = map[string]customObjectGrants{
	"object":  {required: []string{"id", "createdbyid", "createddate", "lastmodifiedbyid", "lastmodifieddate", "systemmodstamp"}, allowed: []string{"name", "isdeleted"}},
	"setting": {required: []string{"id", "createdbyid", "createddate", "lastmodifiedbyid", "lastmodifieddate", "systemmodstamp"}, allowed: []string{"name", "isdeleted", "setupownerid"}},
	"type":    {required: []string{"id", "createdbyid", "createddate", "lastmodifiedbyid", "lastmodifieddate", "systemmodstamp", "developername", "masterlabel", "language"}, allowed: []string{"label", "namespaceprefix", "qualifiedapiname"}},
	"event":   {required: []string{"id", "createdbyid", "createddate"}, allowed: []string{"replayid", "eventuuid"}},
}

// requiredThoughNillable lists the standard fields the org treats as required
// although their describe says they can be empty.
var requiredThoughNillable = []string{"account.name", "lead.company", "opportunity.forecastcategoryname"}

// valuePrefixes name the fields that are one permission or preference each.
var valuePrefixes = []string{"Permissions", "Preferences", "UserPermissions", "UserPreferences", "EmailPreferences"}

// grantAnswerFor says how the org answers a grant of a field of an object it
// has.
func (d *componentDeployment) grantAnswerFor(object, field string) grantAnswer {
	name := strings.ToLower(field)
	switch {
	case strings.HasSuffix(name, "__c"):
		return d.customFieldGrant(object, name)
	case strings.HasSuffix(name, "__s"):
		if d.hasField(object, field) {
			return grantInvalid
		}
		return grantMissing
	case isCustomObjectName(object):
		return d.customObjectGrant(object, name)
	}
	return d.standardFieldGrant(object, field)
}

func (d *componentDeployment) customFieldGrant(object, name string) grantAnswer {
	if !d.hasField(object, name) {
		return grantMissing
	}
	field := d.fields[strings.ToLower(object)+"."+name]
	if metadataTrue(field.Value("required")) || field.Value("type") == "MasterDetail" {
		return grantRequired
	}
	return grantAllowed
}

func (d *componentDeployment) customObjectGrant(object, name string) grantAnswer {
	key := strings.ToLower(object)
	at := slices.IndexFunc(d.composed, func(composed project.ComposedObject) bool { return strings.EqualFold(composed.Name, object) })
	if at < 0 {
		return grantUnknown
	}
	declared := d.metadata(d.composed[at].File)
	kind := ""
	switch {
	case strings.HasSuffix(key, "__mdt"):
		kind = "type"
	case strings.HasSuffix(key, "__e"):
		kind = "event"
	case !strings.HasSuffix(key, "__c"):
		return grantUnknown
	case declared.Value("customSettingsType") != "":
		kind = "setting"
	default:
		kind = "object"
	}
	fields := customObjectGrantFields[kind]
	if field, ok := customRelationshipFields[name]; ok {
		name = field
	}
	switch {
	case kind == "setting" && name == "name" && declared.Value("customSettingsType") == "List":
		return grantRequired
	case slices.Contains(fields.required, name):
		return grantRequired
	case slices.Contains(fields.allowed, name):
		return grantAllowed
	case kind != "object":
		return grantMissing
	}
	switch name {
	case "ownerid":
		if d.detailObject(key) {
			return grantMissing
		}
		return grantRequired
	case "lastactivitydate":
		if metadataTrue(declared.Value("enableActivities")) {
			return grantAllowed
		}
	case "lastvieweddate", "lastreferenceddate":
		if d.declaredTabs[key] {
			return grantAllowed
		}
	case "recordtypeid":
		if d.hasRecordType(key) {
			return grantAllowed
		}
	}
	return grantMissing
}

// customRelationshipFields gives the field that each relationship name of a
// custom object stands for in a grant.
var customRelationshipFields = map[string]string{
	"createdby": "createdbyid", "lastmodifiedby": "lastmodifiedbyid", "owner": "ownerid",
	"recordtype": "recordtypeid", "setupowner": "setupownerid",
}

func (d *componentDeployment) hasRecordType(key string) bool {
	for name := range d.recordTypes {
		if strings.HasPrefix(name, key+".") {
			return true
		}
	}
	return false
}

// detailObject reports a custom object with a master-detail field: it has the
// owner of its parent.
func (d *componentDeployment) detailObject(key string) bool {
	for name, field := range d.fields {
		if strings.HasPrefix(name, key+".") && field.Value("type") == "MasterDetail" {
			return true
		}
	}
	return false
}

func (d *componentDeployment) standardFieldGrant(object, field string) grantAnswer {
	if name := strings.ToLower(field); name == "recordtypeid" || name == "recordtype" {
		// A standard object has the field once it has a record type.
		if d.hasRecordType(strings.ToLower(object)) {
			return grantAllowed
		}
		return grantMissing
	}
	features := d.index.OrgShapeFeatures
	present, listed := plainDeveloperStandardFields()[strings.ToLower(object+"."+field)]
	listed = listed && d.plain
	if listed && !present {
		return grantMissing
	}
	if !listed && (storage.StandardFieldAbsentFromDeveloperShape(object, field, features) ||
		storage.StandardObjectUnsuppliedFieldRejected(object, field, features) ||
		storage.StandardObjectFieldRequiresFeature(object, field)) {
		return grantMissing
	}
	definition, ok := storage.StandardObjectDefinition(object)
	if !ok {
		return grantUnknown
	}
	name, ok := storage.ResolveFieldName(definition, "", field)
	if !ok {
		// The relationship name stands for the field.
		for candidate, known := range definition.Fields {
			if known.RelationshipName != "" && strings.EqualFold(known.RelationshipName, field) {
				return d.standardFieldGrant(object, candidate)
			}
		}
	}
	if !ok {
		return grantUnknown
	}
	known := definition.Fields[name]
	key := strings.ToLower(object + "." + name)
	switch {
	case slices.Contains(requiredThoughNillable, key):
		return grantRequired
	case known.CompoundFieldName != "" || known.Type == storage.FieldBoolean && isValueField(name):
		return grantInvalid
	case strings.EqualFold(name, "Id"):
		return grantRequired
	case known.Type != storage.FieldBoolean && isFalse(known.Nillable) && isFalse(known.Permissionable):
		return grantRequired
	}
	return grantAllowed
}

func isFalse(flag *bool) bool { return flag != nil && !*flag }

func isValueField(name string) bool {
	return slices.ContainsFunc(valuePrefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

func metadataTrue(value string) bool { return value == "true" || value == "1" }

type fieldGrant struct {
	name, object, field string
	unreadable          bool
}

// fieldGrantProblem returns the first problem of the grants of a file whose
// names all resolve.
func (d *componentDeployment) fieldGrantProblem(root *project.MetadataNode) string {
	var objects []string
	grants := make(map[string][]fieldGrant)
	skipped := d.skippedGrants(root)
	for _, node := range root.Children {
		if node.Comment || node.Name != "fieldPermissions" || skipped[node] {
			continue
		}
		name := node.Value("field")
		object, field, ok := strings.Cut(name, ".")
		if !ok {
			continue
		}
		key := strings.ToLower(object)
		if grants[key] == nil {
			objects = append(objects, key)
		}
		grant := fieldGrant{name, object, field, metadataTrue(node.Value("editable")) && !metadataTrue(node.Value("readable"))}
		// The last grant of a field counts, at the place of the first.
		if at := slices.IndexFunc(grants[key], func(other fieldGrant) bool { return strings.EqualFold(other.name, name) }); at >= 0 {
			grants[key][at] = grant
		} else {
			grants[key] = append(grants[key], grant)
		}
	}
	slices.Sort(objects)
	for _, key := range objects {
		sortGrants(grants[key])
		for _, grant := range grants[key] {
			switch d.grantAnswerFor(grant.object, grant.field) {
			case grantRequired:
				return "You cannot deploy to a required field: " + grant.name
			case grantInvalid:
				return "Invalid field permission field name " + d.objectAPIName(grant.object) + " field " + grant.name
			}
			if grant.unreadable {
				return "A field has to be readable to be editable"
			}
		}
	}
	return ""
}

// objectAPIName returns an object's name as the org spells it.
func (d *componentDeployment) objectAPIName(name string) string {
	if canonical, ok := storage.ResolveKnownStandardObjectName(name); ok {
		return canonical
	}
	for _, object := range d.composed {
		if strings.EqualFold(object.Name, name) {
			return object.Name
		}
	}
	return name
}

// sortGrants puts the grants of one object in the order the org checks them:
// that of a Java HashMap keyed by the lower-case field name. It has 16 slots
// and doubles when it is more than three quarters full; a slot keeps the order
// of the file.
func sortGrants(grants []fieldGrant) {
	slots := uint32(16)
	for uint32(len(grants)) > slots/4*3 {
		slots *= 2
	}
	slot := func(grant fieldGrant) uint32 {
		var hash uint32
		for _, unit := range utf16.Encode([]rune(strings.ToLower(grant.name))) {
			hash = 31*hash + uint32(unit)
		}
		return (hash ^ hash>>16) & (slots - 1)
	}
	slices.SortStableFunc(grants, func(a, b fieldGrant) int { return cmp.Compare(slot(a), slot(b)) })
}
