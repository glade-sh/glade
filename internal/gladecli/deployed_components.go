package gladecli

import (
	"bytes"
	_ "embed"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	addressFieldTypeCode      = "GLADEPROJECT008"
	componentNamespaceCode    = "GLADEPROJECT009"
	unresolvedComponentCode   = "GLADEPROJECT010"
	standardFieldCode         = "GLADEPROJECT011"
	metadataValueCode         = "GLADEPROJECT012"
	fieldGrantCode            = "GLADEPROJECT013"
	metadataPropertyCode      = "GLADEPROJECT014"
	addressFieldTypeMessage   = "Invalid data type."
	componentNamespaceMessage = "Cannot create a new component with the namespace: %.  Only components in the same namespace as the organization can be created through the API"
	missingSharingRuleMessage = "Required field is missing: sharingCriteriaRules"

	maximumCustomFieldsMessage = "reached maximum number of custom fields: You have reached the maximum number of custom fields. See Purge Deleted Custom Fields in Salesforce Help to learn how to free up any deleted custom fields."
)

// deployedComponents reports the metadata components a source deployment
// rejects, and returns the index the target org compiles Apex against: one
// without the rejected fields and objects. Each rejected component stops
// existing for every other component of the deployment, so Apex that names it
// and permission sets that grant it fail as well.
//
// Two org facts decide what can be rejected:
//   - a custom Address field needs a setting that no org shape input of the
//     project names (project.CustomAddressFieldSettingAbsent);
//   - an org the project proves plain, with no namespace and no package
//     (project.PlainDeveloperOrgHasNoNamespace), holds only the custom
//     components this project declares. Any other name there is missing, and a
//     component with a namespace prefix cannot be created.
//
// A project that proves neither keeps every component it declares, and an
// undeclared custom name stays open: the target org may supply it.
//
// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:2-58 deploy 50.0-68.0
func deployedComponents(index typesys.Index, p project.Project) (typesys.Index, []diagnostic.Diagnostic) {
	d := componentDeployment{
		p:            p,
		plain:        (apexversion.Range{Since: 50, Until: 69}).Allows(p.RequestedSourceVersion()) && project.PlainDeveloperOrgHasNoNamespace(p),
		addressOff:   hasCustomAddressField(index) && project.CustomAddressFieldSettingAbsent(p),
		index:        index,
		objects:      make(map[string]bool),
		fields:       make(map[string]*project.MetadataNode),
		rejected:     make(map[string]bool),
		recordTypes:  make(map[string]bool),
		declaredTabs: make(map[string]bool),
	}
	switch {
	case d.plain || d.addressOff:
		d.composed = project.ComposeObjects(p)
	case (apexversion.Range{Since: 50, Until: 69}).Allows(p.RequestedSourceVersion()):
		wanted := d.objectsToCompose()
		if len(wanted) == 0 {
			return index, nil
		}
		d.composed = project.ComposeNamedObjects(p, func(name string) bool { return wanted[strings.ToLower(name)] })
	default:
		return index, nil
	}
	d.checkObjects()
	d.checkCustomMetadataValues()
	if d.plain {
		d.checkTabs()
		d.checkPermissions(p.PermissionSetFiles, "permissionset", permissionSetReferences)
		d.checkPermissions(p.ProfileFiles, "profile", profileReferences)
		d.checkCustomPermissions()
		d.checkSharingRules()
	} else if len(d.rejected) != 0 {
		d.checkRejectedFieldPermissions()
	}
	if !d.plain && len(d.rejected) == 0 {
		return index, d.diagnostics
	}
	return d.compiledIndex(), d.diagnostics
}

// objectsToCompose returns, in lower case, the objects that can hold a problem
// every org reports: those with a label on a standard field, those no org can
// deploy, and the types of custom metadata records.
func (d *componentDeployment) objectsToCompose() map[string]bool {
	wanted := make(map[string]bool)
	for _, path := range d.p.FieldFiles {
		if strings.Contains(strings.TrimSuffix(filepath.Base(path), ".field-meta.xml"), "__") {
			continue
		}
		if data, err := d.p.ReadFile(path); err == nil && bytes.Contains(data, []byte("label")) {
			wanted[strings.ToLower(filepath.Base(project.ObjectFolder(path)))] = true
		}
	}
	for _, path := range d.p.ObjectFiles {
		name := componentName(path, "object")
		if neverDeployedObject(name) || fixedObject(name) {
			wanted[strings.ToLower(name)] = true
			continue
		}
		if data, err := d.p.ReadFile(path); err == nil && bytes.Contains(data, []byte("<fields>")) {
			wanted[strings.ToLower(name)] = true
		}
	}
	for _, record := range d.index.CustomMetadataRecords {
		wanted[strings.ToLower(record.ObjectName)] = true
	}
	return wanted
}

// neverDeployedObject reports an object that Apex can name and no org can
// deploy: the share, feed and history objects and the case team objects. The
// names were refused alike by a plain org and by one with person accounts,
// multiple currencies, teams, territories and communities.
//
// NATIVE never_deployed_object internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func neverDeployedObject(name string) bool {
	name = strings.ToLower(name)
	if base, suffix, ok := cutLast(name, "__"); ok {
		return base != "" && slices.Contains([]string{"share", "feed", "history", "changeevent"}, suffix)
	}
	return plainDeveloperStandardObjects()[name].field == "missing"
}

// fixedObject reports the change event of a standard object, or
// AggregateResult: an object every org has and none can customize.
//
// NATIVE fixed_object internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func fixedObject(name string) bool {
	if strings.EqualFold(name, "AggregateResult") {
		return true
	}
	base, ok := strings.CutSuffix(strings.ToLower(name), "changeevent")
	if !ok || strings.Contains(base, "__") {
		return false
	}
	_, known := storage.ResolveKnownStandardObjectName(base)
	return known
}

func cutLast(text, separator string) (before, after string, found bool) {
	at := strings.LastIndex(text, separator)
	if at < 0 {
		return text, "", false
	}
	return text[:at], text[at+len(separator):], true
}

func hasCustomAddressField(index typesys.Index) bool {
	return slices.ContainsFunc(index.Objects, func(object schema.Object) bool {
		return slices.ContainsFunc(object.Fields, func(field schema.Field) bool {
			return field.File != "" && schema.IsCustomAddressField(field)
		})
	})
}

type componentDeployment struct {
	p                 project.Project
	plain, addressOff bool
	index             typesys.Index
	composed          []project.ComposedObject
	// Accepted components, and rejected fields, by lower-case full name.
	objects, rejected, recordTypes, declaredTabs map[string]bool
	// fields holds the accepted fields.
	fields      map[string]*project.MetadataNode
	diagnostics []diagnostic.Diagnostic
}

func (d *componentDeployment) report(code, file, message string, line, column int) {
	item := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, File: file}
	if line > 0 {
		// The org counts lines in the file the deployment tool composes, so
		// this is not a range in the project's own file.
		item.NativePosition = &diagnostic.Position{Line: line, Column: column}
	}
	d.diagnostics = append(d.diagnostics, item)
}

func componentNamespaceText(namespace string) string {
	return strings.Replace(componentNamespaceMessage, "%", namespace, 1)
}

// foreignName returns the namespace prefix of a component name. suffixed names
// end in a type suffix such as __c.
func foreignName(name string, suffixed bool) (string, bool) {
	parts := strings.Split(name, "__")
	if suffixed && len(parts) != 3 || !suffixed && len(parts) != 2 || slices.Contains(parts, "") {
		return "", false
	}
	return parts[0], true
}

var customObjectSuffixes = []string{"__c", "__mdt", "__e", "__b", "__x", "__kav"}

func isCustomObjectName(name string) bool {
	name = strings.ToLower(name)
	return slices.ContainsFunc(customObjectSuffixes, func(suffix string) bool { return strings.HasSuffix(name, suffix) })
}

// unavailableObject reports an object name the plain org does not have. A name
// that is neither custom nor a known standard object is unavailable too.
func (d *componentDeployment) unavailableObject(name string) bool {
	if isCustomObjectName(name) {
		return !d.objects[strings.ToLower(name)]
	}
	if _, present := plainDeveloperStandardObjects()[strings.ToLower(name)]; present {
		return false
	}
	return sema.StandardObjectUnavailableInOrg(d.index.OrgShapeFeatures, name)
}

// missingObject reports an object name the metadata deployment cannot resolve:
// an unavailable object, or one such as AccountShare that only Apex can name.
func (d *componentDeployment) missingObject(name string) bool {
	return neverDeployedObject(name) || d.plain && !fixedObject(name) && d.unavailableObject(name)
}

func (d *componentDeployment) checkObjects() {
	skip := make(map[string]bool)
	for _, object := range d.composed {
		if object.File == "" {
			continue
		}
		if fixedObject(object.Name) {
			if object.OwnMetadata {
				d.report(unresolvedComponentCode, object.File, "Can't deploy non-customizable CustomObject named: "+object.Name, 0, 0)
				skip[object.Name] = true
			}
			continue
		}
		if !d.plain && !neverDeployedObject(object.Name) {
			d.objects[strings.ToLower(object.Name)] = true
			continue
		}
		switch namespace, foreign := foreignName(object.Name, true); {
		case isCustomObjectName(object.Name) && foreign:
			d.report(componentNamespaceCode, object.File, componentNamespaceText(namespace), 0, 0)
			skip[object.Name] = true
		case isCustomObjectName(object.Name):
			d.objects[strings.ToLower(object.Name)] = true
		case object.OwnMetadata && d.missingObject(object.Name):
			// An object file with nothing of its own deploys only its parts.
			d.report(unresolvedComponentCode, object.File, "'"+object.Name+"' does not resolve to a valid sObject type, fullName must end with: __b, __c, __e, __kav, __mdt, __x", 0, 0)
			skip[object.Name] = true
		}
	}
	for _, object := range d.composed {
		// The children of a rejected object have no result of their own.
		if skip[object.Name] {
			for _, child := range object.Children {
				if child.Element == "fields" {
					d.rejected[strings.ToLower(object.Name+"."+child.Name)] = true
				}
			}
			continue
		}
		missing := d.missingObject(object.Name)
		for _, child := range object.Children {
			name := strings.ToLower(object.Name + "." + child.Name)
			code, message := d.childProblem(object.Name, child, missing)
			if message != "" {
				d.report(code, child.File, message, child.Line, child.Column)
				// A refused change leaves a standard field as it is.
				if child.Element == "fields" && strings.Contains(child.Name, "__") {
					d.rejected[name] = true
				}
				continue
			}
			switch child.Element {
			case "fields":
				d.fields[name] = child.Node
			case "recordTypes":
				d.recordTypes[name] = true
			}
		}
	}
}

// plainObjectCustomization says how the plain org answers a custom field and a
// record type on one of its standard objects, and a lookup to it.
type plainObjectCustomization struct {
	name, field, recordType, lookup string
}

//go:embed plain_developer_objects.tsv
var plainDeveloperObjects string

// plainDeveloperStandardObjects holds the standard objects of the plain org by
// lower-case name. "missing" marks the ones, such as AccountShare, that Apex
// can name and the metadata deployment cannot; others are entities that only
// the deployment resolves. One field and one record type were deployed on each
// known standard object, at 50.0, 62.0 and 68.0 alike, and one lookup to each
// at 50.0 and 68.0; the objects the org
// does not have are conformance/deployed_components/missing_standard_objects.txt.
var plainDeveloperStandardObjects = sync.OnceValue(func() map[string]plainObjectCustomization {
	objects := make(map[string]plainObjectCustomization)
	for line := range strings.Lines(plainDeveloperObjects) {
		if cells := strings.Fields(line); len(cells) == 4 {
			objects[strings.ToLower(cells[0])] = plainObjectCustomization{cells[0], cells[1], cells[2], cells[3]}
		}
	}
	return objects
})

func (c plainObjectCustomization) problem(child project.ComposedChild) string {
	switch child.Element {
	case "fields":
		// The file of a standard field customizes it on any object.
		if !strings.HasSuffix(strings.ToLower(child.Name), "__c") {
			return ""
		}
		switch c.field {
		case "cannot-add":
			return "Cannot add custom fields to entity: " + c.name
		case "entity-picklist":
			return "Entity Enumeration Or ID: bad value for restricted picklist field: " + c.name
		case "maximum":
			return maximumCustomFieldsMessage
		}
	case "recordTypes":
		switch c.recordType {
		case "type-picklist":
			return "SObject Type Name: bad value for restricted picklist field: " + c.name
		case "not-allowed":
			return "You are not allowed to modify record types on " + c.name
		case "business-process":
			if child.Node.Value("businessProcess") == "" {
				return "Required field is missing: businessProcess"
			}
		}
	}
	return ""
}

// childProblem returns the problem of one part of an object. missing says the
// org does not have the object.
func (d *componentDeployment) childProblem(object string, child project.ComposedChild, missing bool) (code, message string) {
	if missing {
		switch child.Element {
		case "businessProcesses":
			message = "Unable to find the SObject type for the business process '" + object + "." + child.Name + "'"
		case "recordTypes":
			message = "Unable to find the SObject type for the record type '" + object + "." + child.Name + "'"
		case "compactLayouts":
			message = "referring to invalid entity object."
		case "fieldSets":
			message = "In field: name - no CustomObject named " + object + " found"
		default:
			message = "Entity '" + object + "' not found."
		}
		return unresolvedComponentCode, message
	}
	if fixedObject(object) {
		if child.Element == "fields" {
			return unresolvedComponentCode, "Cannot add custom fields to entity: " + object
		}
		return "", ""
	}
	if d.plain {
		if child.Element == "indexes" && !strings.HasSuffix(strings.ToLower(object), "__b") {
			return unresolvedComponentCode, "Indexes are only supported for Big Objects."
		}
		suffixed := child.Element == "fields" || child.Element == "sharingReasons" || child.Element == "indexes"
		if namespace, foreign := foreignName(child.Name, suffixed); foreign {
			return componentNamespaceCode, componentNamespaceText(namespace)
		}
	}
	if d.plain {
		if message := plainDeveloperStandardObjects()[strings.ToLower(object)].problem(child); message != "" {
			return unresolvedComponentCode, message
		}
	}
	if child.Element != "fields" {
		return "", ""
	}
	if !strings.Contains(child.Name, "__") {
		if child.Node.Child("label") == nil {
			return "", ""
		}
		// The org looks for the field only when the file gives no type.
		if child.Node.Child("type") == nil && !isCustomObjectName(object) && !sema.StandardFieldPresent(d.index.OrgShapeFeatures, object, child.Name) {
			return standardFieldCode, "Could not resolve standard field's name."
		}
		return standardFieldCode, "Cannot specify label on standard field"
	}
	if !strings.HasSuffix(strings.ToLower(child.Name), "__c") {
		return "", ""
	}
	fieldType := child.Node.Value("type")
	if d.addressOff && fieldType == "Address" {
		return addressFieldTypeCode, addressFieldTypeMessage
	}
	if d.plain && (fieldType == "Lookup" || fieldType == "MasterDetail") {
		if parent := child.Node.Value("referenceTo"); parent != "" {
			target := plainDeveloperStandardObjects()[strings.ToLower(parent)]
			switch {
			case target.lookup == "missing" || d.missingObject(parent):
				return unresolvedComponentCode, "referenceTo value of '" + parent + "' does not resolve to a valid sObject type"
			case target.lookup == "domain-picklist":
				return unresolvedComponentCode, "Domain: bad value for restricted picklist field: " + target.name
			case target.lookup == "interface":
				return unresolvedComponentCode, "Cannot add a master/detail or lookup relationship child to entity interface " + target.name
			}
		}
	}
	return "", ""
}

// compiledIndex returns the index without the rejected fields and the objects
// the org does not have. The withheld names stop source inference from
// restoring a rejected field.
func (d *componentDeployment) compiledIndex() typesys.Index {
	index := d.index
	index.CustomSchemaClosed = d.plain
	index.Objects = make([]schema.Object, 0, len(d.index.Objects))
	for _, object := range d.index.Objects {
		if d.plain && d.unavailableObject(object.Name) {
			index.RejectedComponents = append(index.RejectedComponents, object.Name)
			continue
		}
		var withheld []string
		dropped := func(field schema.Field) bool {
			owner := field.CompoundFieldName
			if owner == "" {
				owner = field.Name
			}
			return d.rejected[strings.ToLower(object.Name+"."+owner)]
		}
		for _, field := range object.Fields {
			if dropped(field) {
				withheld = append(withheld, field.Name)
				if base, ok := strings.CutSuffix(field.Name, "__c"); ok && len(field.ReferenceTo) != 0 {
					withheld = append(withheld, base+"__r")
				}
			}
		}
		if len(withheld) != 0 {
			object.Fields = slices.DeleteFunc(slices.Clone(object.Fields), dropped)
			object.WithheldFields = append(slices.Clip(object.WithheldFields), withheld...)
			for _, name := range withheld {
				index.RejectedComponents = append(index.RejectedComponents, object.Name+"."+name)
			}
		}
		index.Objects = append(index.Objects, object)
	}
	return index
}

func componentName(path, kind string) string {
	return strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), "-meta.xml"), "."+kind)
}

func (d *componentDeployment) metadata(path string) *project.MetadataNode {
	data, err := d.p.ReadFile(path)
	if err != nil {
		return nil
	}
	root, err := project.ParseMetadata(data)
	if err != nil {
		return nil
	}
	return root
}

func (d *componentDeployment) checkTabs() {
	for _, path := range d.p.TabFiles {
		name := componentName(path, "tab")
		if tab := d.metadata(path); tab != nil && tab.Value("customObject") == "true" && d.missingObject(name) {
			d.report(unresolvedComponentCode, path, "In field: fullName - no CustomObject named "+name+" found", 0, 0)
			continue
		}
		d.declaredTabs[strings.ToLower(name)] = true
	}
}

func (d *componentDeployment) checkCustomPermissions() {
	for _, path := range d.p.CustomPermissionFiles {
		if namespace, foreign := foreignName(componentName(path, "customPermission"), false); foreign {
			d.report(componentNamespaceCode, path, componentNamespaceText(namespace), 0, 0)
		}
	}
}

// permissionReference names the element of a permission set or profile that
// refers to another component. The org resolves one kind of reference at a
// time and reports the first name it cannot resolve.
type permissionReference struct {
	element, field, kind string
	// positioned references are reported after the element's opening tag,
	// others at the file.
	positioned bool
}

var (
	permissionSetReferences = []permissionReference{
		{"objectPermissions", "object", "CustomObject", false},
		{"tabSettings", "tab", "CustomTab", false},
		{"recordTypeVisibilities", "recordType", "RecordType", true},
		{"fieldPermissions", "field", "CustomField", false},
		{"customPermissions", "name", "CustomPermission", false},
		{"pageAccesses", "apexPage", "ApexPage", false},
		{"classAccesses", "apexClass", "ApexClass", false},
	}
	profileReferences = []permissionReference{
		{"recordTypeVisibilities", "recordType", "RecordType", true},
		{"fieldPermissions", "field", "CustomField", false},
		{"tabVisibilities", "tab", "CustomTab", true},
		{"classAccesses", "apexClass", "ApexClass", false},
		{"customPermissions", "name", "CustomPermission", false},
		{"pageAccesses", "apexPage", "ApexPage", false},
		{"objectPermissions", "object", "CustomObject", false},
	}
)

func (d *componentDeployment) checkPermissions(files []string, suffix string, references []permissionReference) {
	names := map[string]map[string]bool{"CustomPermission": {}, "ApexPage": {}, "ApexClass": {}}
	for _, path := range d.p.CustomPermissionFiles {
		names["CustomPermission"][strings.ToLower(componentName(path, "customPermission"))] = true
	}
	for _, path := range d.p.VisualforcePageFiles {
		names["ApexPage"][strings.ToLower(componentName(path, "page"))] = true
	}
	for _, typ := range d.index.Types {
		names["ApexClass"][strings.ToLower(typ.Name)] = true
	}
	for _, path := range files {
		if namespace, foreign := foreignName(componentName(path, suffix), false); foreign && suffix == "permissionset" {
			d.report(componentNamespaceCode, path, componentNamespaceText(namespace), 0, 0)
			continue
		}
		root := d.metadata(path)
		if root == nil {
			continue
		}
		d.checkPermissionFile(path, root, references, names)
	}
}

func (d *componentDeployment) checkPermissionFile(path string, root *project.MetadataNode, references []permissionReference, names map[string]map[string]bool) {
	// NATIVE view_all_fields internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 63.0, 68.0
	version := d.p.RequestedSourceVersion()
	if !(apexversion.Range{Since: 63}).Allows(version) { // prereview:allow deploy.tsv has rows at 62.0 and 63.0 (grants-and-view-all-fields)
		for _, node := range root.Children {
			// The org gives the line of the permission and the column after the
			// tag of the unknown property.
			if property := node.Child("viewAllFields"); property != nil && !node.Comment && node.Name == "objectPermissions" {
				d.report(metadataPropertyCode, path, "Property 'viewAllFields' not valid in version "+version, node.Line, property.Column)
				return
			}
		}
	}
	skipped := d.skippedGrants(root)
	for _, reference := range references {
		for _, node := range root.Children {
			if node.Comment || node.Name != reference.element || skipped[node] {
				continue
			}
			target := node.Child(reference.field)
			if target == nil {
				continue
			}
			kind, missing := d.missingReference(reference.kind, target.Text, names)
			if missing == "" {
				continue
			}
			line, column := 0, 0
			if reference.positioned {
				line, column = node.Line, node.Column
			}
			tag := reference.field
			if tag == "name" {
				tag = "customPermission"
			}
			d.report(unresolvedComponentCode, path, "In field: "+tag+" - no "+kind+" named "+missing+" found", line, column)
			return
		}
		if reference.kind == "CustomField" {
			if message := d.fieldGrantProblem(root); message != "" {
				d.report(fieldGrantCode, path, message, 0, 0)
				return
			}
		}
	}
}

// skippedGrants returns the elements of a permission set that the org leaves out
// before it resolves names: the fieldPermissions with neither readable nor
// editable and the recordTypeVisibilities that are not visible. One enabled
// element of these two kinds keeps them all, and from API 63 an enabled
// objectPermissions without viewAllFields does too. A profile keeps every element.
//
// NATIVE disabled_grants internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 63.0, 68.0
func (d *componentDeployment) skippedGrants(root *project.MetadataNode) map[*project.MetadataNode]bool {
	if root.Name != "PermissionSet" {
		return nil
	}
	objectsCount := (apexversion.Range{Since: 63}).Allows(d.p.RequestedSourceVersion())
	skipped := make(map[*project.MetadataNode]bool)
	for _, node := range root.Children {
		grant := node.Name == "fieldPermissions" || node.Name == "recordTypeVisibilities"
		if !grant && (node.Name != "objectPermissions" || !objectsCount || slices.ContainsFunc(node.Children, func(child *project.MetadataNode) bool {
			return child.Name == "viewAllFields"
		})) {
			continue
		}
		if slices.ContainsFunc(node.Children, func(child *project.MetadataNode) bool {
			return !child.Comment && (child.Text == "true" || child.Text == "1")
		}) {
			return nil
		}
		skipped[node] = grant
	}
	return skipped
}

// missingReference returns the kind and name of the component a permission
// names and the org does not have. A standard field or tab Glade does not list
// stays open.
func (d *componentDeployment) missingReference(kind, name string, names map[string]map[string]bool) (string, string) {
	key := strings.ToLower(name)
	switch kind {
	case "CustomObject":
		if d.missingObject(name) {
			return kind, name
		}
	case "CustomTab":
		if !strings.HasPrefix(key, "standard-") && !d.declaredTabs[key] {
			return kind, name
		}
	case "RecordType":
		if object, _, ok := strings.Cut(key, "."); ok && object != "personaccount" && !d.recordTypes[key] {
			return kind, name
		}
	case "CustomField":
		object, field, ok := strings.Cut(name, ".")
		if !ok {
			return "", ""
		}
		if d.missingObject(object) {
			return "CustomObject", object
		}
		if d.grantAnswerFor(object, field) == grantMissing {
			return kind, name
		}
	default:
		if !names[kind][key] {
			return kind, name
		}
	}
	return "", ""
}

func (d *componentDeployment) hasField(object, field string) bool {
	return schema.CustomFieldDeclared(object, field, func(owner, name string) (string, bool) {
		field, ok := d.fields[strings.ToLower(owner+"."+name)]
		return field.Value("type"), ok
	})
}

// checkRejectedFieldPermissions covers an org whose other components are
// unknown: only a grant of a field this deployment rejects is certain to fail.
func (d *componentDeployment) checkRejectedFieldPermissions() {
	for _, files := range [][]string{d.p.PermissionSetFiles, d.p.ProfileFiles} {
		for _, path := range files {
			root := d.metadata(path)
			if root == nil {
				continue
			}
			skipped := d.skippedGrants(root)
			for _, node := range root.Children {
				if name := node.Value("field"); node.Name == "fieldPermissions" && d.rejected[strings.ToLower(name)] && !skipped[node] {
					d.report(unresolvedComponentCode, path, "In field: field - no CustomField named "+name+" found", 0, 0)
					break
				}
			}
		}
	}
}

func (d *componentDeployment) checkSharingRules() {
	groups := make(map[string]bool)
	for _, path := range d.p.GroupFiles {
		groups[strings.ToLower(componentName(path, "group"))] = true
	}
	for _, path := range d.p.OwnerSharingRuleFiles {
		object := componentName(path, "sharingRules")
		root := d.metadata(path)
		if root == nil {
			continue
		}
		if d.missingObject(object) {
			if rule := root.Child("sharingCriteriaRules"); rule != nil {
				d.report(unresolvedComponentCode, path, "Need to specify full name, Current Name: "+rule.Value("fullName")+", Required Delimiter: .", 0, 0)
			} else {
				d.report(unresolvedComponentCode, path, missingSharingRuleMessage, 0, 0)
			}
			continue
		}
		for _, rule := range root.Children {
			if rule.Name != "sharingOwnerRules" {
				continue
			}
			for _, end := range []string{"sharedTo", "sharedFrom"} {
				members := rule.Child(end)
				if group := members.Value("group"); group != "" && !groups[strings.ToLower(group)] {
					d.report(unresolvedComponentCode, path, "In field: group - no Group named "+group+" found", members.Line, members.Column)
					break
				}
			}
		}
	}
}
