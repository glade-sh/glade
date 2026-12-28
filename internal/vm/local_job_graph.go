package vm

import (
	"bytes"
	"encoding/base64"
	"encoding/gob"
	"errors"
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The job graph uses a binary wire format. Both String values and map keys
// can contain bytes which a JSON encoder would replace.
type jobValueState struct {
	Number      numericValueOrigin
	DecimalBits uint64
	Week        uint8
	List        listOrigin
	FieldMap    sobjectFieldMapPolicy
	Exception   exceptionValueFlags
	Line        int32
	Display     uint16

	EmptyCurrency, HTTP, Project, Topic          bool
	Instance, Cursor                             bool
	Property, Lexical, Dependency, Address       bool
	SchemaID, SchemaBlank, SchemaLoaded, Cloned  bool
	IDDisplay, EmptyDimension, KeyText, ReadOnly bool
	NullKey, Membership, Element, Detached       bool
	Optional, Checked                            bool

	Projection         bool
	RecordID           storage.ID
	References         map[string]storage.ID
	Aliases            map[string]struct{}
	Query, LookupBytes int

	// Keys are the places of the entries of a map or the members of a set.
	Keys []string
}

func jobValueMetadata(v Value) jobValueState {
	state := jobValueState{
		Number: v.numericOrigin, DecimalBits: math.Float64bits(v.Decimal), Week: v.datetimeWeekTerm, List: v.listOrigin,
		FieldMap: v.sobjectFieldMapPolicy, Exception: v.exceptionFlags, Line: v.exceptionAnonymousCallerLine, Display: v.inventoryDisplayName,
		EmptyCurrency: v.soqlEmptyCurrencyDisplay, HTTP: v.platformHTTPDTO, Project: v.projectClass, Topic: v.cmsTopicFixtureObject,
		Instance: v.classInstance, Cursor: v.nativePaginationCursor, Property: v.jsonDecodedPropertyBacking, Lexical: v.lexicalClassLiteral,
		Dependency: v.dependencyClassLiteral, Address: v.jsonCompoundAddressClassLiteral, SchemaID: v.schemaIDConstructor,
		SchemaBlank: v.schemaBlankConstructor, SchemaLoaded: v.schemaLoadedConstructor, Cloned: v.sobjectClonedFromIdentifiedRecord,
		IDDisplay: v.idOriginalDisplay, EmptyDimension: v.reportEmptyDimension, KeyText: v.describeKeySetText, ReadOnly: v.describeKeySetReadOnly,
		NullKey: v.sobjectListNullMapKey, Membership: v.nativeListMembership, Element: v.nativeListElement, Detached: v.pluginBatchableDetached,
	}
	if p := v.soqlProjection; p != nil {
		state.Projection = true
		state.RecordID, state.References, state.Aliases = p.recordID, p.references, p.nullLabelAliases
		state.Query, state.LookupBytes = p.heapQuery, p.heapLookupBytes
	}
	if v.optionalChecked != nil && v.optionalChecked != &literalMarker {
		state.Optional, state.Checked = true, *v.optionalChecked
	}
	return state
}

func (s jobValueState) restore(v *Value) {
	v.numericOrigin, v.Decimal, v.datetimeWeekTerm, v.listOrigin = s.Number, math.Float64frombits(s.DecimalBits), s.Week, s.List
	v.sobjectFieldMapPolicy, v.exceptionFlags, v.exceptionAnonymousCallerLine, v.inventoryDisplayName = s.FieldMap, s.Exception, s.Line, s.Display
	v.soqlEmptyCurrencyDisplay, v.platformHTTPDTO, v.projectClass, v.cmsTopicFixtureObject = s.EmptyCurrency, s.HTTP, s.Project, s.Topic
	v.classInstance, v.nativePaginationCursor, v.jsonDecodedPropertyBacking, v.lexicalClassLiteral = s.Instance, s.Cursor, s.Property, s.Lexical
	v.dependencyClassLiteral, v.jsonCompoundAddressClassLiteral, v.schemaIDConstructor = s.Dependency, s.Address, s.SchemaID
	v.schemaBlankConstructor, v.schemaLoadedConstructor, v.sobjectClonedFromIdentifiedRecord = s.SchemaBlank, s.SchemaLoaded, s.Cloned
	v.idOriginalDisplay, v.reportEmptyDimension, v.describeKeySetText, v.describeKeySetReadOnly = s.IDDisplay, s.EmptyDimension, s.KeyText, s.ReadOnly
	v.sobjectListNullMapKey, v.nativeListMembership, v.nativeListElement, v.pluginBatchableDetached = s.NullKey, s.Membership, s.Element, s.Detached
	if s.Projection {
		v.soqlProjection = &soqlProjectionMetadata{recordID: s.RecordID, references: s.References, nullLabelAliases: s.Aliases, heapQuery: s.Query, heapLookupBytes: s.LookupBytes}
	}
	if s.Optional {
		v.optionalChecked = &s.Checked
	}
}

// Omit the declaration's backing slot before walking its value. A second,
// non-transient reference to the same object still retains that object.
func (vm *VM) jobFields(v Value) Value {
	copied := false
	for name := v.Type; name != ""; {
		class, ok := vm.lookupClass(name)
		if !ok {
			break
		}
		for _, field := range class.Fields {
			if field.Static || !jsonFieldIsTransient(field) {
				continue
			}
			owner := class.runtimeName()
			slot := vm.instanceFieldStorageName(v.Type, owner, field)
			lexical := vm.lexicalInstanceFieldStorageName(v, owner, field, field.Name)
			for key := range v.Fields {
				if !strings.EqualFold(key, slot) && (!isLexicalInstanceFieldStorage(lexical) || !strings.EqualFold(key, lexical)) {
					continue
				}
				if !copied {
					v.Fields = maps.Clone(v.Fields)
					copied = true
				}
				delete(v.Fields, key)
			}
		}
		name = vm.resolvedSuperClassName(class)
	}
	return v
}

func (vm *VM) jobSecrets() []string {
	secrets := []string{"local-session"}
	for _, request := range []Value{vm.restRequest, vm.currentPage} {
		for name, value := range StringMapEntries(request.Fields["headers"]) {
			switch strings.ToLower(name) {
			case "authorization", "proxy-authorization", "cookie", "x-sfdc-session", "x-glade-token":
				secrets = append(secrets, value)
				if strings.EqualFold(name, "cookie") {
					for _, part := range strings.Split(value, ";") {
						name, token, ok := strings.Cut(strings.TrimSpace(part), "=")
						if ok && (strings.EqualFold(name, "sid") || strings.HasPrefix(name, "glade_")) {
							secrets = append(secrets, token)
						}
					}
				} else if _, token, ok := strings.Cut(value, " "); ok {
					secrets = append(secrets, token)
				}
			}
		}
	}
	for _, label := range vm.Org.Metadata.Labels {
		if label.Protected {
			secrets = append(secrets, label.Value)
		}
	}
	return secrets
}

func (vm *VM) encodeLocalJob(p localJobPayload, object Value, stored *storage.LocalJob) (string, error) {
	var invalid bool
	reject := errors.New("cannot store delayed job containing session or credential data")
	secrets := vm.jobSecrets()
	check := func(text string) {
		for _, secret := range secrets {
			if secret != "" && (text == secret || len(secret) >= 8 && strings.Contains(text, secret)) {
				invalid = true
				return
			}
		}
	}
	check(p.Name)
	check(p.Signature)
	p.Nodes, p.Roots, _ = encodeValueGraph(map[string]Value{"object": object}, nil, func(v Value) Value {
		v = v.JSONBudgetSnapshot()
		if v.Kind == ValueObject {
			switch strings.ToLower(v.Type) {
			case "authsession", "namedcredential", "externalcredential", "protectedcredential", "userexternalcredential",
				"connectapi.namedcredential", "connectapi.namedcredentialinput", "connectapi.externalcredential", "connectapi.externalcredentialinput",
				"connectapi.credential", "connectapi.credentialinput", "connectapi.namedcredentialparameterinput", "connectapi.externalcredentialparameterinput":
				if class, ok := vm.lookupClass(v.Type); !ok || class.PlatformType {
					invalid = true
				}
			}
			if source := vm.anonymousJobSource; source != nil && stored.Declarations == "" {
				if class, ok := vm.lookupClass(v.Type); ok && methodHasModifier(class.Modifiers, AnonymousClassModifier) {
					check(source.declarations)
					stored.Declarations, stored.SourceAPI = source.declarations, source.api
				}
			}
			v = vm.jobFields(v)
		}
		check(v.Text)
		var keys []string
		switch v.Kind {
		case ValueSet:
			keys = storedSetHashes(v)
		case ValueMap:
			// Capture the actual key and value, never the insertion key.
			var pairs []Value
			for _, raw := range orderedValueMapKeys(v) {
				key := mapStoredKey(v, raw)
				keys = append(keys, storedMapKey(v, key, raw))
				pairs = append(pairs, key, v.Coll.GetMap()[raw])
			}
			v.Coll = NewColl(Coll{List: pairs})
		}
		for key := range v.Fields {
			check(key)
		}
		state := jobValueMetadata(v)
		state.Keys = keys
		p.State = append(p.State, state)
		return v
	})
	if invalid {
		return "", reject
	}
	for i := range p.Nodes {
		p.Nodes[i].Value.Coll = nil
		p.Nodes[i].Value.Ref = 0
	}
	var data bytes.Buffer
	if err := gob.NewEncoder(&data).Encode(p); err != nil {
		return "", errors.New("cannot encode delayed job state")
	}
	if _, err := p.object(); err != nil {
		return "", errors.New("cannot store delayed job with an unsupported Apex value")
	}
	return base64.StdEncoding.EncodeToString(data.Bytes()), nil
}

func decodeLocalJob(payload string) (localJobPayload, error) {
	var p localJobPayload
	data, err := base64.StdEncoding.DecodeString(payload)
	reader := bytes.NewReader(data)
	if err != nil || gob.NewDecoder(reader).Decode(&p) != nil || reader.Len() != 0 || len(p.State) != len(p.Nodes) {
		return p, errors.New("invalid delayed job state")
	}
	for i, state := range p.State {
		state.restore(&p.Nodes[i].Value)
	}
	return p, nil
}

// Resolve aliases and cycles without invoking user code. Map entries get
// temporary positions until their keys are complete.
func (p localJobPayload) object() (Value, error) {
	for i := range p.Nodes {
		n := &p.Nodes[i]
		if n.Value.Coll != nil || n.Value.Fields != nil || len(n.Map)+len(n.MapKeys)+len(n.MapOrder)+len(n.MapIdentityKeys) != 0 {
			return Null, errors.New("unexpected delayed job collection data")
		}
		if n.Value.Kind != ValueMap {
			continue
		}
		if len(n.List)%2 != 0 {
			return Null, errors.New("incomplete delayed job map entry")
		}
		n.Map, n.MapKeys = make(map[string]int), make(map[string]int)
		for j := 0; j < len(n.List); j += 2 {
			slot := strconv.Itoa(j / 2)
			n.MapOrder = append(n.MapOrder, slot)
			n.MapKeys[slot], n.Map[slot] = n.List[j], n.List[j+1]
		}
		n.List = nil
	}
	values, roots, _, err := decodeValueGraph(p.Nodes, p.Roots, nil)
	if err != nil {
		return Null, err
	}
	if len(roots) != 1 || roots["object"].Kind != ValueObject {
		return Null, errors.New("invalid delayed job receiver")
	}
	keys := make(map[uint64][]string)
	for i, v := range values {
		if v.Kind == ValueMap || v.Kind == ValueSet {
			keys[v.Ref] = p.State[i].Keys
		}
	}
	if err := restoreJobKeys(roots["object"], keys); err != nil {
		return Null, err
	}
	return roots["object"], nil
}
