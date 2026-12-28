package sema

import (
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/typesys"
)

// semaSchemaMentions is what the schema inference takes from one source: the
// names that can stand for an object, in the order the scans meet them. It
// depends on the source and on the names of the project's objects, not on what
// other sources add to them. semaReplaySchemaMentions then does with it what
// semaProjectReferencedSchemaFieldsFromFacts does with the source.
type semaSchemaMentions struct {
	names  []string // everything below refers to names by position
	loops  []int32  // for-each types and explicit packaged types
	vars   []semaSchemaVariableMention
	fields []semaSchemaFieldMention
}

// semaSchemaVariableMention is a name followed by another one. start and end
// are its offsets: a name that was taken for a variable is not a type itself.
type semaSchemaVariableMention struct {
	start, end        int32
	typeName, varName int32
}

type semaSchemaFieldMention struct {
	kind      semaSchemaMentionKind
	object    int32 // the object, or the variable that holds one
	field     int32
	fieldType int32
	parent    int32 // the variable in "Lookup__c = parent.Id", or -1
}

type semaSchemaMentionKind int32

const (
	semaMentionLiteral  semaSchemaMentionKind = iota // new Object(field = value)
	semaMentionToken                                 // Object.SObjectType.fields.field
	semaMentionVariable                              // variable.field
	semaMentionStatic                                // Object.field
)

// semaSchemaMentionNames decides which names are worth a mention: every name
// the context knows before the first source, every object-like name, and every
// spelling of a standard object. An object that a source adds has an
// object-like name, so no other name can start to be one.
type semaSchemaMentionNames struct {
	ctx *semaProjectReferencedSchemaContext
}

var semaFoldedStandardSObjectNames = sync.OnceValue(func() map[string]struct{} {
	out := make(map[string]struct{})
	for name := range semaProjectReferencedStandardSObjectNames() {
		out[strings.ToLower(name)] = struct{}{}
	}
	return out
})

func (n semaSchemaMentionNames) candidate(name string, known map[string]semaSchemaNameKind) semaSchemaNameKind {
	if kind, ok := known[name]; ok {
		return kind
	}
	kind := semaNoObjectName
	if _, found := n.ctx.schemaObjectIndex(name, false); found || semaProjectReferencedSchemaObjectLikeName(name) {
		kind = semaObjectName
	} else if _, standard := semaFoldedStandardSObjectNames()[strings.ToLower(name)]; standard {
		kind = semaLaterObjectName
	}
	known[name] = kind
	return kind
}

type semaSchemaNameKind uint8

const (
	semaNoObjectName semaSchemaNameKind = iota
	semaObjectName
	// semaLaterObjectName is a name that means an object once a source has
	// added it.
	semaLaterObjectName
)

// PackageObjectDeclarations returns explicit schema types in Apex with
// comments and strings masked. A query alone is not a package stub.
func PackageObjectDeclarations(source string) []string {
	if !strings.Contains(source, "__") {
		return nil
	}
	var result []string
	for i := 0; i < len(source); {
		if source[i] == '[' {
			body := source[semaQueryStart(source, i+1):]
			if startsWithQueryKeyword(body, "SELECT") || startsWithQueryKeyword(body, "FIND") {
				if end := semaMatchingBracket(source, i); end >= 0 {
					i = end + 1
					continue
				}
			}
		}
		start, end, ok := semaProjectReferencedScanIdentifierAt(source, i)
		if !ok {
			i++
			continue
		}
		i = end
		name := source[start:end]
		if !semaHasNamespaceToken(name) || !semaProjectReferencedSchemaObjectLikeName(name) {
			continue
		}
		prev := semaProjectReferencedPreviousNonSpace(source, start)
		constructor := prev >= 2 && strings.EqualFold(source[prev-2:prev+1], "new") && (prev == 2 || !semaProjectReferencedIdentifierPart(source[prev-3]))
		if packageMethodReturn(source, end) {
			continue
		}
		if constructor || semaProjectReferencedLooksLikeGenericTypeArgument(source, start, end) || semaProjectReferencedLooksLikeTypeReference(source, start, end) {
			result = append(result, name)
		}
	}
	return result
}

// Follow array suffixes and enclosing generic arguments up to the declarator.
// A method returning a query result does not supply a package stub.
func packageMethodReturn(source string, end int) bool {
	for at := semaProjectReferencedSkipSpaces(source, end); at < len(source); at = semaProjectReferencedSkipSpaces(source, at+1) {
		switch source[at] {
		case '>':
		case '[':
			at = semaProjectReferencedSkipSpaces(source, at+1)
			if at == len(source) || source[at] != ']' {
				return false
			}
		case ',':
			// A map key can be followed by another generic type.
			for at++; at < len(source) && source[at] != '>'; at++ {
				c := source[at]
				if !semaProjectReferencedIdentifierPart(c) && !isWhitespace(c) && !strings.ContainsRune(".<,[]", rune(c)) {
					return false
				}
			}
			if at == len(source) {
				return false
			}
		default:
			_, after, ok := semaProjectReferencedScanIdentifierAt(source, at)
			open := semaProjectReferencedSkipSpaces(source, after)
			return ok && open < len(source) && source[open] == '('
		}
	}
	return false
}

// scan records object and field uses for schema inference.
func (n semaSchemaMentionNames) scan(scan string) *semaSchemaMentions {
	m := &semaSchemaMentions{}
	known := make(map[string]semaSchemaNameKind)
	positions := make(map[string]int32)
	name := func(text string) int32 {
		at, ok := positions[text]
		if !ok {
			at = int32(len(m.names))
			positions[text] = at
			// The text is a copy of the whole source.
			m.names = append(m.names, strings.Clone(text))
		}
		return at
	}
	seenLoop := make(map[string]bool)
	for _, text := range PackageObjectDeclarations(scan) {
		if !seenLoop[text] {
			seenLoop[text] = true
			m.loops = append(m.loops, name(text))
		}
	}
	for i := 0; i < len(scan); {
		start, end, ok := semaProjectReferencedScanIdentifier(scan, i)
		if !ok {
			break
		}
		if text := scan[start:end]; !seenLoop[text] && semaProjectReferencedSchemaObjectLikeName(text) && semaProjectReferencedLooksLikeForRangeTypeReference(scan, start, end) {
			seenLoop[text] = true
			m.loops = append(m.loops, name(text))
		}
		i = end
	}
	variables := make(map[string]bool)
	for i := 0; i < len(scan); {
		start, end, ok := semaProjectReferencedScanIdentifier(scan, i)
		if !ok {
			i++
			continue
		}
		i = end
		typeName := scan[start:end]
		if strings.EqualFold(typeName, "new") {
			continue
		}
		j := semaProjectReferencedSkipSpaces(scan, end)
		if j >= len(scan) || scan[j] == '.' {
			continue
		}
		if j+1 < len(scan) && scan[j] == '[' && scan[j+1] == ']' {
			j = semaProjectReferencedSkipSpaces(scan, j+2)
		}
		varStart, varEnd, varOK := semaProjectReferencedScanIdentifier(scan, j)
		if !varOK || n.candidate(typeName, known) == semaNoObjectName {
			continue
		}
		variable := normalizeName(scan[varStart:varEnd])
		variables[variable] = true
		m.vars = append(m.vars, semaSchemaVariableMention{start: int32(start), end: int32(varEnd), typeName: name(typeName), varName: name(variable)})
	}
	seenField := make(map[semaSchemaFieldMention]bool)
	add := func(kind semaSchemaMentionKind, object, field, fieldType string, parent int32) {
		mention := semaSchemaFieldMention{kind: kind, object: name(object), field: name(field), fieldType: name(fieldType), parent: parent}
		// A repetition says nothing new, unless the name may have become an
		// object in between.
		if !seenField[mention] || kind != semaMentionVariable && known[object] == semaLaterObjectName {
			seenField[mention] = true
			m.fields = append(m.fields, mention)
		}
	}
	for i := 0; i < len(scan); {
		start, end, ok := semaProjectReferencedScanIdentifier(scan, i)
		if !ok {
			break
		}
		next := end
		if literalEnd := n.scanLiteral(scan, start, end, known, variables, name, add); literalEnd > next {
			next = literalEnd
		}
		if chainEnd := n.scanChain(scan, start, end, known, variables, add); chainEnd > next {
			next = chainEnd
		}
		i = next
	}
	return m
}

// scanLiteral mirrors semaCollectProjectReferencedSObjectLiteralAt.
func (n semaSchemaMentionNames) scanLiteral(scan string, start, end int, known map[string]semaSchemaNameKind, variables map[string]bool, name func(string) int32, add func(semaSchemaMentionKind, string, string, string, int32)) int {
	object, objectEnd := scan[start:end], end
	j := semaProjectReferencedSkipSpaces(scan, end)
	if strings.EqualFold(object, "new") {
		objectStart, nextEnd, ok := semaProjectReferencedScanIdentifier(scan, j)
		if !ok {
			return end
		}
		object, objectEnd = scan[objectStart:nextEnd], nextEnd
		j = semaProjectReferencedSkipSpaces(scan, objectEnd)
	}
	if j >= len(scan) || scan[j] != '(' || n.candidate(object, known) == semaNoObjectName {
		return end
	}
	closing, ok := semaProjectReferencedMatchingParen(scan, j)
	if !ok {
		return end
	}
	semaProjectReferencedForEachSObjectLiteralNamedArg(scan[j+1:closing], func(arg semaProjectReferencedNamedArg) {
		parent := int32(-1)
		if variable := semaProjectReferencedSObjectIDValue(arg.value); variable != "" && variables[normalizeName(variable)] {
			parent = name(normalizeName(variable))
		}
		add(semaMentionLiteral, object, arg.name, semaProjectReferencedSchemaFieldTypeFromValue(arg.value), parent)
	})
	return objectEnd
}

// scanChain mirrors semaCollectProjectReferencedMemberFieldAt.
func (n semaSchemaMentionNames) scanChain(scan string, start, end int, known map[string]semaSchemaNameKind, variables map[string]bool, add func(semaSchemaMentionKind, string, string, string, int32)) int {
	var parts [5]string
	count := 1
	parts[0] = scan[start:end]
	j := semaProjectReferencedSkipSpaces(scan, end)
	for j < len(scan) && scan[j] == '.' {
		partStart, partEnd, ok := semaProjectReferencedScanIdentifierAt(scan, semaProjectReferencedSkipSpaces(scan, j+1))
		if !ok {
			break
		}
		if count < len(parts) {
			parts[count] = scan[partStart:partEnd]
		}
		count++
		end = partEnd
		j = semaProjectReferencedSkipSpaces(scan, end)
	}
	switch {
	case count < 2:
	case count >= 5 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[3], "fields"):
		add(semaMentionToken, parts[2], parts[4], "", -1)
	case count >= 4 && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[2], "fields"):
		add(semaMentionToken, parts[0], parts[3], "", -1)
	case j < len(scan) && scan[j] == '(':
	default:
		if variable := normalizeName(parts[0]); variables[variable] {
			add(semaMentionVariable, variable, parts[1], "", -1)
		}
		if n.candidate(parts[0], known) != semaNoObjectName {
			add(semaMentionStatic, parts[0], parts[1], "", -1)
		}
	}
	return end
}

// semaReplaySchemaMentions applies one source's mentions to the context.
func semaReplaySchemaMentions(ctx *semaProjectReferencedSchemaContext, m *semaSchemaMentions) {
	for _, object := range m.loops {
		ctx.schemaObjectIndex(m.names[object], true)
	}
	var variables map[int32]string
	taken := int32(0)
	for _, v := range m.vars {
		if v.start < taken {
			continue
		}
		object := m.names[v.typeName]
		if idx, ok := ctx.knownSchemaObjectIndex(object); ok {
			object = ctx.objects[idx].Name
		} else if !semaProjectReferencedSchemaObjectLikeName(object) {
			continue
		}
		if variables == nil {
			variables = make(map[int32]string)
		}
		variables[v.varName] = object
		taken = v.end
	}
	var literals, members []semaProjectReferencedSchemaFieldReference
	var lookupSeen map[semaProjectReferencedLookupFieldReference]struct{}
	seenLiteral := make(map[semaProjectReferencedSchemaFieldReference]struct{}, len(m.fields))
	seenMember := make(map[semaProjectReferencedSchemaFieldReference]struct{}, len(m.fields))
	isObject := func(name string) bool {
		_, ok := ctx.knownSchemaObjectIndex(name)
		return ok || semaProjectReferencedSchemaObjectLikeName(name)
	}
	for _, f := range m.fields {
		reference := semaProjectReferencedSchemaFieldReference{objectName: m.names[f.object], fieldName: m.names[f.field], fieldType: m.names[f.fieldType]}
		switch f.kind {
		case semaMentionLiteral:
			if !isObject(reference.objectName) {
				continue
			}
			if f.parent >= 0 {
				if parent, ok := variables[f.parent]; ok {
					lookup := semaProjectReferencedLookupFieldReference{objectName: reference.objectName, fieldName: reference.fieldName, parentObjectName: parent}
					if _, seen := lookupSeen[lookup]; !seen {
						if lookupSeen == nil {
							lookupSeen = make(map[semaProjectReferencedLookupFieldReference]struct{})
						}
						lookupSeen[lookup] = struct{}{}
						semaRecordProjectReferencedLookupSchemaField(ctx, reference.objectName, reference.fieldName, parent)
					}
				}
			}
			semaAppendProjectReferencedSchemaFieldReference(&literals, seenLiteral, reference)
		case semaMentionToken:
			semaAppendProjectReferencedSchemaFieldReference(&members, seenMember, reference)
		case semaMentionVariable:
			if object, ok := variables[f.object]; ok {
				reference.objectName = object
				semaAppendProjectReferencedSchemaFieldReference(&members, seenMember, reference)
			}
		case semaMentionStatic:
			if isObject(reference.objectName) {
				semaAppendProjectReferencedSchemaFieldReference(&members, seenMember, reference)
			}
		}
	}
	for _, field := range literals {
		semaRecordProjectReferencedSchemaFieldWithType(ctx, field.objectName, field.fieldName, field.fieldType)
	}
	for _, field := range members {
		semaRecordProjectReferencedSchemaFieldWithType(ctx, field.objectName, field.fieldName, field.fieldType)
	}
}

// semaSchemaMentionsOf returns the mentions of each type's source, found on all
// processors. A nil entry has no source.
func semaSchemaMentionsOf(ctx *semaProjectReferencedSchemaContext, types []typesys.TypeSymbol, sources *semaSources) []*semaSchemaMentions {
	facts := sources.factsForTypes(types)
	found := make([]*semaSchemaMentions, len(types))
	semaFoldedStandardSObjectNames()
	semaOnAllProcessors(len(types), func(i int) {
		if facts[i] != nil {
			found[i] = semaSchemaMentionNames{ctx}.scan(facts[i].schemaScanSource())
		}
	})
	return found
}
