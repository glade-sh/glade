package soql

import (
	"slices"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/storage"
)

// A parent that sharing hides from the reader shows its name and nothing else,
// also to a filter, a sort and GROUP BY: every other field is null. The child
// keeps its lookup, and an aggregate function reads the stored values.
//
// NATIVE hidden_parent_access/org.tsv q1 to q5 and rest.tsv, 50.0, 62.0, 67.0
// and 68.0. external_sharing/org.tsv XfCcBTest kin: a second relationship of a
// hidden parent is null, a filter on the names matches.
// hierarchy_sharing/org.tsv H01-H04: without its name the parent is null.

// ReadsPath reports whether q or a query inside it reads a relationship path.
func (q Query) ReadsPath() bool {
	dotted := func(field string) bool { return strings.IndexByte(field, '.') >= 0 }
	return len(q.Typeofs) != 0 || slices.ContainsFunc(q.Fields, dotted) || slices.ContainsFunc(q.GroupBy, dotted) ||
		slices.ContainsFunc(q.Order, func(order OrderSpec) bool { return dotted(order.Field) }) ||
		conditionReads(q.Where, func(c *Condition) bool {
			return dotted(c.Field) || c.Formula != nil && (dotted(c.Formula.Left) || dotted(c.Formula.Right)) || c.Subquery != nil && c.Subquery.ReadsPath()
		}) ||
		slices.ContainsFunc(q.ChildQueries, func(child ChildQuery) bool { return child.Query.ReadsPath() })
}

func conditionReads(condition *Condition, reads func(*Condition) bool) bool {
	if condition == nil {
		return false
	}
	if reads(condition) {
		return true
	}
	for i := range condition.And {
		if conditionReads(&condition.And[i], reads) {
			return true
		}
	}
	for i := range condition.Or {
		if conditionReads(&condition.Or[i], reads) {
			return true
		}
	}
	return false
}

// ReadsParents reports whether q itself, without its child queries, reads a path
// to an object that test accepts.
func (q Query) ReadsParents(org *storage.OrgState, objectName string, test func(object string) bool) bool {
	reads := func(expression, relationship string) bool {
		if relationship == "" && strings.IndexByte(expression, '.') < 0 {
			return false
		}
		// An expression names its paths between parentheses and commas.
		for path := range strings.FieldsFuncSeq(expression, func(r rune) bool {
			return r != '.' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			if relationship != "" {
				path = relationship + "." + path
			}
			if strings.IndexByte(path, '.') >= 0 && pathReadsParent(org, objectName, path, test) {
				return true
			}
		}
		return false
	}
	for _, field := range q.Fields {
		if reads(field, "") {
			return true
		}
	}
	for _, field := range q.GroupBy {
		if reads(field, "") {
			return true
		}
	}
	for _, order := range q.Order {
		if reads(order.Field, "") {
			return true
		}
	}
	if conditionReads(q.Where, func(c *Condition) bool {
		return reads(c.Field, "") || c.Formula != nil && (reads(c.Formula.Left, "") || reads(c.Formula.Right, "")) ||
			c.Subquery != nil && c.Subquery.ReadsParents(org, c.Subquery.Object, test)
	}) {
		return true
	}
	for _, spec := range q.Typeofs {
		for _, fields := range spec.When {
			for _, field := range fields {
				if reads(field, spec.Relationship) {
					return true
				}
			}
		}
		for _, field := range spec.Else {
			if reads(field, spec.Relationship) {
				return true
			}
		}
	}
	return false
}

func pathReadsParent(org *storage.OrgState, objectName, path string, test func(object string) bool) bool {
	canonical, ok := storage.ResolveObjectName(*org, objectName)
	if !ok {
		return false
	}
	definition := org.Objects[canonical].Definition
	if base, ok := stripQualifiedCurrentObjectField(*org, definition, path); ok {
		path = base
	}
	relationship, rest, ok := strings.Cut(path, ".")
	if !ok {
		return false
	}
	for _, relation := range matchingParentRelations(org, definition, relationship) {
		for _, parent := range relation.ParentObjects {
			name, ok := storage.ResolveObjectName(*org, parent)
			if ok && (test(name) || pathReadsParent(org, name, rest, test)) {
				return true
			}
		}
	}
	return false
}

// hiddenParentShows reports whether a field of a hidden parent stays readable:
// its name, the parts that the name of a person consists of, and the object
// that a polymorphic lookup points to, which the Id of the lookup tells.
func hiddenParentShows(parent storage.ObjectDefinition, polymorphic bool, field string) bool {
	for _, name := range [...]string{"Name", "FirstName", "MiddleName", "LastName", "Suffix"} {
		if strings.EqualFold(field, name) {
			return true
		}
	}
	if polymorphic && strings.EqualFold(field, "Type") {
		return true
	}
	// CaseNumber names a Case.
	flag, known := storage.StandardFieldNameFlag(parent, field)
	return known && flag
}

// projectHiddenParent projects a path that reads more of a hidden parent than
// its name, and reports false for every other path. The parent is null, or
// keeps its name if one of the fields or of the TYPEOF branch selects it.
// output is the path under which the value goes out; hide makes a path null.
func projectHiddenParent(org storage.OrgState, record storage.Record, path, output string, fields []projectionField, typeof string, branch []string, hide func(path string)) bool {
	parts := strings.Split(path, ".")
	current := record
	for i, relationship := range parts[:len(parts)-1] {
		_, parent, ok := parentRelationshipRecord(org, current, relationship)
		if !ok {
			return false
		}
		if org.ParentVisible(parent.Object, callbackRecord(parent.Object, parent)) {
			current = parent
			continue
		}
		definition := org.Objects[parent.Object].Definition
		relations := matchingParentRelations(&org, org.Objects[current.Object].Definition, relationship)
		polymorphic := len(relations) != 0 && relations[0].Polymorphic
		shows := func(rest []string) bool {
			// The access of the user to the hidden parent is an answer of its own.
			// A REST query gives none without a row.
			return org.ParentAccess == nil && strings.EqualFold(rest[0], "UserRecordAccess") ||
				len(rest) == 1 && hiddenParentShows(definition, polymorphic, rest[0])
		}
		rest := parts[i+1:]
		if shows(rest) {
			return false
		}
		prefix := parts[:i+1]
		keeps := func(other string) bool {
			names := strings.Split(other, ".")
			return len(names) > len(prefix) && slices.EqualFunc(names[:len(prefix)], prefix, strings.EqualFold) && shows(names[len(prefix):])
		}
		kept := slices.ContainsFunc(fields, func(field projectionField) bool {
			if field.isExpr {
				return false
			}
			name := field.raw
			if base, ok := stripQualifiedCurrentObjectField(org, org.Objects[record.Object].Definition, name); ok {
				name = base
			}
			return keeps(name)
		}) || slices.ContainsFunc(branch, func(field string) bool { return keeps(typeof + "." + field) })
		at := strings.Join(prefix, ".")
		if !kept {
			hide(at)
			return true
		}
		if len(rest) == 1 && strings.EqualFold(rest[0], "Id") {
			// The lookup of the child holds the same Id.
			return false
		}
		hide(at + "." + strings.Split(output, ".")[i+1])
		return true
	}
	return false
}

// hideProjectedPath makes a path of the flat projection of an Apex query null and
// keeps the parents reached before it.
func hideProjectedPath(org storage.OrgState, record storage.Record, projected map[string]storage.Value) func(string) {
	return func(path string) {
		projectRelationshipIDs(org, record, path, projected)
		projected[path] = storage.NullValue()
	}
}

func withStoredParents(org storage.OrgState) storage.OrgState {
	org.ParentVisible = nil
	return org
}
