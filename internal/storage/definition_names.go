package storage

import (
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

// SetNameVerification makes every kept answer about a name compare itself with
// a fresh one and panic when they differ. The package tests turn it on.
func SetNameVerification(on bool) (restore func()) {
	previous := verifyNameCaches
	verifyNameCaches = on
	return func() { verifyNameCaches = previous }
}

// VerifiesNames reports whether SetNameVerification is on.
func VerifiesNames() bool { return verifyNameCaches }

// definitionNames keeps what names mean on one object definition: the field a
// spelling stands for, the relationships a name can follow. The answers follow
// from the definition's fields and relationships, a namespace and the name, so
// every test that shares the definition shares them.
type definitionNames struct {
	fields    map[string]Field
	relations []Relationship
	count     int
	owners    atomic.Int32

	fieldNames nameCache[definitionName, fieldNameAnswer]
	links      nameCache[definitionName, DefinitionAnswer]
	parents    nameCache[definitionName, parentsAnswer]

	// Two kinds of objects have relationships that no field declares.
	apiName  string
	metadata map[string]string
}

type definitionName struct {
	question        uint8
	namespace, name string
}

// A kept text can become an Apex value, a record field or a map key, and a heap
// reading counts a text once for all that share its bytes. So an answer gives
// the bytes that a fresh one would have: those of the definition, those of the
// caller's name, or bytes of its own.
type fieldNameAnswer struct {
	name string
	ok   bool
	from textOrigin
	at   int // where name starts in the caller's name
}

type textOrigin uint8

const (
	fromDefinition textOrigin = iota
	fromCaller
	builtAnew
)

func (a fieldNameAnswer) forCaller(name string) string {
	switch a.from {
	case fromCaller:
		return name[a.at : a.at+len(a.name)]
	case builtAnew:
		return strings.Clone(a.name)
	}
	return a.name
}

// keptFieldName says where the bytes of a fresh answer about name come from.
func keptFieldName(definition *ObjectDefinition, name, resolved string, ok bool) fieldNameAnswer {
	if resolved == "" {
		return fieldNameAnswer{ok: ok}
	}
	if at, inside := textInside(name, resolved); inside {
		return fieldNameAnswer{name: strings.Clone(resolved), ok: ok, from: fromCaller, at: at}
	}
	for field := range definition.Fields {
		if sameText(field, resolved) {
			return fieldNameAnswer{name: field, ok: ok}
		}
	}
	return fieldNameAnswer{name: strings.Clone(resolved), ok: ok, from: builtAnew}
}

func sameText(a, b string) bool {
	return len(a) == len(b) && unsafe.StringData(a) == unsafe.StringData(b)
}

// textInside reports whether part shares its bytes with a piece of text, and
// where that piece starts.
func textInside(text, part string) (int, bool) {
	start, at := uintptr(unsafe.Pointer(unsafe.StringData(text))), uintptr(unsafe.Pointer(unsafe.StringData(part)))
	if at < start || at+uintptr(len(part)) > start+uintptr(len(text)) {
		return 0, false
	}
	return int(at - start), true
}

type parentsAnswer struct {
	relations []Relationship
	named     []int // the relationships whose name is the caller's text
}

// forCaller gives those relationships the text of this caller.
func (a parentsAnswer) forCaller(name string) []Relationship {
	if len(a.named) == 0 {
		return a.relations
	}
	relations := slices.Clone(a.relations)
	for _, i := range a.named {
		relations[i].ParentRelationship = name
	}
	return relations
}

// DefinitionAnswer is what a caller of AskDefinition wants to know about a name.
type DefinitionAnswer struct {
	Name  string
	Index int
	OK    bool
}

// definitionNameLimit bounds the spellings kept per definition and question.
const definitionNameLimit = 4096

// knownDefinitions finds the kept names by the definition's field map. An
// entry holds the map, so no other map can have its address.
var knownDefinitions struct {
	names sync.Map // unsafe.Pointer to *definitionNames
	mu    sync.Mutex
}

func fieldMapAddress(fields map[string]Field) unsafe.Pointer {
	return reflect.ValueOf(fields).UnsafePointer()
}

// KeepDefinitionNames starts to keep the names of definitions that nobody
// changes in place any more. It stops when owner is gone.
func KeepDefinitionNames[T any](owner *T, definitions ...ObjectDefinition) {
	var kept []unsafe.Pointer
	knownDefinitions.mu.Lock()
	for _, definition := range definitions {
		if len(definition.Fields) == 0 {
			continue
		}
		key := fieldMapAddress(definition.Fields)
		names := &definitionNames{fields: definition.Fields, relations: definition.Relations, count: len(definition.Fields), apiName: definition.APIName, metadata: definition.Metadata}
		if known, loaded := knownDefinitions.names.LoadOrStore(key, names); loaded {
			names = known.(*definitionNames)
		}
		names.owners.Add(1)
		kept = append(kept, key)
	}
	knownDefinitions.mu.Unlock()
	if len(kept) > 0 {
		runtime.AddCleanup(owner, dropDefinitionNames, kept)
	}
}

func dropDefinitionNames(keys []unsafe.Pointer) {
	knownDefinitions.mu.Lock()
	defer knownDefinitions.mu.Unlock()
	for _, key := range keys {
		if known, ok := knownDefinitions.names.Load(key); ok && known.(*definitionNames).owners.Add(-1) == 0 {
			knownDefinitions.names.Delete(key)
		}
	}
}

// KeepOrgDefinitionNames does so for every object of an org whose schema is
// frozen, as long as an org of that generation lives.
func KeepOrgDefinitionNames(org *OrgState) {
	definitions := make([]ObjectDefinition, 0, len(org.Objects))
	for _, object := range org.Objects {
		definitions = append(definitions, object.Definition)
	}
	KeepDefinitionNames(org.ensureRuntimeGeneration(), definitions...)
}

// namesOf returns the kept names of a definition, or nil. A definition that
// has other relationships than the kept one, or got a field since, has none.
func namesOf(definition *ObjectDefinition) *definitionNames {
	if definition.Fields == nil {
		return nil
	}
	known, ok := knownDefinitions.names.Load(fieldMapAddress(definition.Fields))
	if !ok {
		return nil
	}
	names := known.(*definitionNames)
	if names.count != len(definition.Fields) || len(names.relations) != len(definition.Relations) ||
		unsafe.SliceData(names.relations) != unsafe.SliceData(definition.Relations) || names.apiName != definition.APIName ||
		reflect.ValueOf(names.metadata).Pointer() != reflect.ValueOf(definition.Metadata).Pointer() {
		return nil
	}
	return names
}

// KeepsDefinitionNames reports whether answers about the definition are kept.
func KeepsDefinitionNames(definition *ObjectDefinition) bool { return namesOf(definition) != nil }

func (n definitionName) owned() definitionName {
	n.namespace, n.name = strings.Clone(n.namespace), strings.Clone(n.name)
	return n
}

// resolveFieldNameKept answers for resolveInexactFieldName.
func resolveFieldNameKept(definition *ObjectDefinition, namespace, name string) (string, bool) {
	names := namesOf(definition)
	if names == nil {
		return resolveInexactFieldName(*definition, namespace, name)
	}
	key := definitionName{namespace: namespace, name: name}
	if answer, ok := names.fieldNames.load(key); ok {
		if verifyNameCaches {
			fresh, found := resolveInexactFieldName(*definition, namespace, name)
			if kept := keptFieldName(definition, name, fresh, found); fresh != answer.name || found != answer.ok || kept.from != answer.from || kept.at != answer.at {
				panic("storage: the kept field name for " + name + " differs")
			}
		}
		return answer.forCaller(name), answer.ok
	}
	resolved, ok := resolveInexactFieldName(*definition, namespace, name)
	names.fieldNames.store(key.owned(), keptFieldName(definition, name, resolved, ok), definitionNameLimit)
	return resolved, ok
}

// AskDefinition returns ask's answer about a name on a definition and keeps it
// if the definition is shared. The answer must follow from the definition's
// fields, relationships, name and metadata, the namespace and the name;
// question tells apart the callers' questions. A text in the answer must be one
// of the definition's own, not a piece of the caller's name or a new one, see
// fieldNameAnswer. Nobody may change the definition's field map or relationship
// list in place while it is shared.
func AskDefinition(definition *ObjectDefinition, question uint8, namespace, name string, ask func() DefinitionAnswer) DefinitionAnswer {
	names := namesOf(definition)
	if names == nil {
		return ask()
	}
	key := definitionName{question: question, namespace: namespace, name: name}
	if answer, ok := names.links.load(key); ok {
		if verifyNameCaches && ask() != answer {
			panic("storage: the kept answer about " + name + " differs")
		}
		return answer
	}
	answer := ask()
	names.links.store(key.owned(), answer, definitionNameLimit)
	return answer
}

// ParentRelationships is AskDefinition for the relationships a name can
// follow. Callers must not change them.
func ParentRelationships(definition *ObjectDefinition, namespace, name string, ask func() []Relationship) []Relationship {
	names := namesOf(definition)
	if names == nil {
		return ask()
	}
	key := definitionName{namespace: namespace, name: name}
	if answer, ok := names.parents.load(key); ok {
		if verifyNameCaches && !sameRelationships(ask(), answer.relations) {
			panic("storage: the kept parents for " + name + " differ")
		}
		return answer.forCaller(name)
	}
	relations := slices.Clip(ask())
	answer := parentsAnswer{relations: relations}
	for i := range relations {
		if sameText(relations[i].ParentRelationship, name) {
			if answer.named == nil {
				answer.relations = slices.Clone(relations)
			}
			answer.relations[i].ParentRelationship, answer.named = strings.Clone(name), append(answer.named, i)
		}
	}
	names.parents.store(key.owned(), answer, definitionNameLimit)
	return relations
}

func sameRelationships(left, right []Relationship) bool {
	return slices.EqualFunc(left, right, func(l, r Relationship) bool {
		return l.Field == r.Field && l.ParentRelationship == r.ParentRelationship && l.Polymorphic == r.Polymorphic &&
			slices.Equal(l.ParentObjects, r.ParentObjects)
	})
}
