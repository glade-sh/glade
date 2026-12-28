package storage

import (
	"maps"
	"slices"
	"strings"
)

// declaredPrefixesMarker is the entry of ObjectDefinition.Metadata with the
// prefixes that the project declares, ",pkg,other,". It lets every reader of
// an object, formulas and flows included, answer without the org. An object
// without it comes from no project and keeps each prefix apart.
const declaredPrefixesMarker = "gladeDeclaredPrefixes"

// WithDeclaredPrefixes marks an object of the project whose org this is.
func (org *OrgState) WithDeclaredPrefixes(definition ObjectDefinition) ObjectDefinition {
	names := append(slices.Clone(org.sourceNamespaces), org.Metadata.DeclaredPackages...)
	return definition.withDeclaredPrefixes("," + strings.ToLower(strings.Join(names, ",")) + ",")
}

// WithoutDeclaredPrefixes is the object without the mark, for a comparison
// with a definition of no project.
func (d ObjectDefinition) WithoutDeclaredPrefixes() ObjectDefinition {
	if _, marked := d.Metadata[declaredPrefixesMarker]; !marked {
		return d
	}
	return d.withDeclaredPrefixes("")
}

func (d ObjectDefinition) withDeclaredPrefixes(prefixes string) ObjectDefinition {
	d.Metadata = maps.Clone(d.Metadata)
	if prefixes == "" {
		delete(d.Metadata, declaredPrefixesMarker)
		if len(d.Metadata) == 0 {
			d.Metadata = nil
		}
		return d
	}
	if d.Metadata == nil {
		d.Metadata = make(map[string]string, 1)
	}
	d.Metadata[declaredPrefixesMarker] = prefixes
	return d
}

// ForEarlierCallers is the object as code saved before API 50 reads it: a
// declared prefix is read like any other, as in Glade 0.5.4.
func (d ObjectDefinition) ForEarlierCallers() ObjectDefinition {
	return d.withDeclaredPrefixes(",")
}

func (d ObjectDefinition) sameDeclaredPrefixes(other ObjectDefinition) bool {
	return d.Metadata[declaredPrefixesMarker] == other.Metadata[declaredPrefixesMarker]
}

// undeclaredPrefix is UndeclaredLocalName for a field of the object. The
// caller has found no field under the prefix.
func (d ObjectDefinition) undeclaredPrefix(name string) bool {
	declared := d.Metadata[declaredPrefixesMarker]
	prefix := name[:strings.Index(name, "__")]
	return declared != "" && namespaceToken(prefix) && !strings.Contains(name, ".") && !strings.Contains(declared, ","+strings.ToLower(prefix)+",")
}

// UndeclaredLocalName returns the short form of a custom name whose prefix the
// project declares nowhere. Salesforce refuses such a prefix. Glade reads the
// project's own object or field of that name, for source written for its own
// package without a namespace in sfdx-project.json.
func (org *OrgState) UndeclaredLocalName(name string) (string, bool) {
	prefix, local := foreignPrefix(org, name)
	return local, prefix != "" && !namesPrefix(org.Metadata.DeclaredPackages, prefix)
}

// DeclaredPackagePrefix returns the prefix of a custom name that belongs to a
// declared package, not to the project.
func (org *OrgState) DeclaredPackagePrefix(name string) string {
	if prefix, _ := foreignPrefix(org, name); namesPrefix(org.Metadata.DeclaredPackages, prefix) {
		return prefix
	}
	return ""
}

// foreignPrefix splits a custom name whose prefix no loaded project has.
func foreignPrefix(org *OrgState, name string) (prefix, local string) {
	local = StripAnyNamespaceToken(name)
	if local == name || strings.Contains(name, ".") {
		return "", ""
	}
	prefix = name[:strings.Index(name, "__")]
	if !namespaceToken(prefix) || strings.EqualFold(prefix, org.Namespace) || namesPrefix(org.sourceNamespaces, prefix) {
		return "", ""
	}
	return prefix, local
}

// namespaceToken reports letters, digits and underscores. The mark of a value,
// as in "sobjectfieldmap:acme__Thing__c", holds an object name and is none.
func namespaceToken(prefix string) bool {
	for _, r := range prefix {
		if r != '_' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return prefix != ""
}

func namesPrefix(names []string, prefix string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, prefix) })
}

// undeclaredLocalObject finds the object stored under the short name of
// UndeclaredLocalName. As in v0.5.4, that leaves out another package's object
// and the objects of a project with a namespace of its own.
func undeclaredLocalObject(org OrgState, name string) (string, bool) {
	local, ok := org.UndeclaredLocalName(name)
	if !ok {
		return "", false
	}
	if _, ok := org.Objects[local]; ok {
		return local, true
	}
	return ObjectNameFolding(org, local)
}

// ResolveQueryFieldName resolves a field of definition named in a query.
func ResolveQueryFieldName(org *OrgState, definition ObjectDefinition, name string) (string, bool) {
	if resolved, ok := ResolveFieldName(definition, org.Namespace, name); ok {
		return resolved, true
	}
	local, ok := org.UndeclaredLocalName(name)
	if !ok {
		return "", false
	}
	// Only a field stored under the short name, as for objects.
	if _, ok := definition.Fields[local]; ok {
		return local, true
	}
	resolved := ""
	for field := range definition.Fields {
		if (resolved == "" || field < resolved) && mayEqualFold(field, local) && strings.EqualFold(field, local) {
			resolved = field
		}
	}
	return resolved, resolved != ""
}

// ResolveQueryFieldDefinition is ResolveFieldDefinition for a query.
func ResolveQueryFieldDefinition(org *OrgState, definition ObjectDefinition, name string) (string, Field, bool) {
	if canonical, ok := ResolveQueryFieldName(org, definition, name); ok {
		name = canonical
	}
	return ResolveFieldDefinition(definition, org.Namespace, name)
}
