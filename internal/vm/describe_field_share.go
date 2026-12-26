package vm

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/glade-sh/glade/internal/storage"
)

// Tests of one run ask for the same field describes, and nearly all of them get
// the same results: the schema is one, and most tests run as the same few users.
// describeShareFrame holds the results for the tests that agree in everything a
// result is made of. The first one builds it, the others put it into their own
// caches as if they had built it.
//
// What the running user may do is never taken from another test. Each test works
// it out itself for each describe (fieldDescribeRights), and asks for a result
// with exactly these answers. The rest of a result comes from the schema. Tests
// agree there when they have the same
//
//   - schema generation and definition of the object (sharedDescribeFor);
//   - calling context, state of the test, features and API version (describeFrame);
//   - key of the result (describeCacheKey), route and chain (describeShareFieldKey).
//
// The results are held weakly, like the field maps. Each VM holds those it used;
// one that no VM holds goes with the next garbage collection.
type describeShareFrame struct {
	mu     sync.Mutex
	fields map[describeShareFieldKey]weak.Pointer[describeShareField]
}

type describeShareFrameKey struct {
	frame    describeFrame // without its rows and grants
	features string
}

// describeShareFieldKey names one result. The key of the result can hold two
// spellings of a name for one, so the names stand beside it. The route decides a
// few picklists, the chain whether every caller has the API version for which a
// facet was captured, and the namespace the local name.
type describeShareFieldKey struct {
	key                      describeCacheKey
	object, field, requested string
	route, namespace         string
	chain                    bool
	rights                   fieldDescribeRights
}

// fieldDescribeRights is what a field describe says about the running user.
type fieldDescribeRights struct {
	accessible, createable, updateable bool
	// missesExplicitRead: the picklist of the field shows only with a grant.
	missesExplicitRead bool
}

// fieldDescribeRightsNow works out the rights of the running user to a field.
func (vm *VM) fieldDescribeRightsNow(key *describeCacheKey, object string, definition storage.ObjectDefinition, field storage.Field) fieldDescribeRights {
	may := func(method string) bool { return vm.currentUserDescribeFieldPermission(object, field.APIName, method) }
	writable := !describeFieldCalculated(field) && !field.AutoNumber
	rights := fieldDescribeRights{
		accessible: storage.FieldFlagValue(field.Accessible, true) && may("isAccessible"),
		createable: !key.LegacyProfileFieldCreateDenied && storage.FieldFlagValue(field.Createable, writable) && may("isCreateable"),
		updateable: storage.FieldFlagValue(field.Updateable, writable) && may("isUpdateable"),
	}
	if strings.EqualFold(field.APIName, "Id") && storage.IsCustomSettingDefinition(definition) {
		// NATIVE custom_profile_access L2Desc p6, L2Vad v5 (50.0-68.0).
		rights.createable, rights.updateable = false, false
	}
	if profile, major, named, known := vm.standardAPI68Context(); known && major == 68 && named {
		switch storage.StandardAPI68DescribeAccessRule(profile, object, field.APIName) {
		case "inaccessible":
			rights.accessible, rights.createable, rights.updateable = false, false, false
		case "explicit_read":
			read := vm.standardAPI68ExplicitFieldRead(object, field.APIName)
			rights.accessible, rights.missesExplicitRead = read, !read
			rights.createable = read && storage.FieldFlagValue(field.Createable, false)
			rights.updateable = read && storage.FieldFlagValue(field.Updateable, false)
		}
	}
	if key.QuoteReferenceReadDenied && !storage.StandardFieldPolicyPreservesConfiguredField(definition, field.APIName) {
		rights.accessible = false
	}
	if key.DeveloperLeadDescribeGrant {
		user := vm.fieldPermissionPrincipal()
		granted := func(method string) bool {
			return vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), object, field.APIName, method)
		}
		rights.accessible = rights.accessible && granted("isAccessible")
		rights.createable = rights.createable && granted("isCreateable")
		rights.updateable = rights.updateable && granted("isUpdateable")
	}
	return rights
}

// describeShareField is a result and the definition it was made from.
type describeShareField struct {
	source   uintptr
	describe Value
}

// describeShareFrameLimit bounds the frames of one schema generation.
const describeShareFrameLimit = 256

// fieldDescribeBuilds counts built field describes, so that tests can prove
// which describes build none.
var fieldDescribeBuilds atomic.Uint64

// sharedFieldDescribe returns the result another VM built for the same question.
// For a question without one it returns publish, which hands in the result this
// VM builds, or nil when the result is this VM's own.
func (vm *VM) sharedFieldDescribe(key describeShareFieldKey, definition storage.ObjectDefinition) (describe Value, found bool, publish func(Value)) {
	// The currencies of the org decide the default of CurrencyIsoCode.
	if vm.describeShare == nil || vm.testContext == nil || strings.EqualFold(key.field, "CurrencyIsoCode") || !keepsFieldDescribe(vm.Org.Namespace, key.object, key.field) || !keepsFieldDescribe(vm.Org.Namespace, key.object, key.requested) {
		return Null, false, nil
	}
	answers := vm.describeAnswersNow()
	if answers == nil {
		return Null, false, nil
	}
	share, source := vm.sharedDescribeFor(key.object, definition)
	if share == nil {
		return Null, false, nil
	}
	if answers.share == nil {
		answers.share = vm.describeShareFrameOf(share, vm.keptDescribes.frame)
	}
	frame := answers.share
	if frame == nil {
		return Null, false, nil
	}
	api := vm.currentMethod.APIVersion
	if api == "" {
		api = vm.Org.APIVersion
	}
	key.route, key.chain, key.namespace = vm.knowledgePicklistRoute(), vm.singleSourceAPIChain(api), vm.currentExecutionNamespace()
	frame.mu.Lock()
	held := frame.fields[key].Value()
	frame.mu.Unlock()
	if held != nil && held.source == source {
		if !vm.takeSharedDescribe(held) {
			return Null, false, nil
		}
		return held.describe, true, nil
	}
	return Null, false, func(built Value) {
		held := &describeShareField{source: source, describe: built}
		vm.takeSharedDescribe(held)
		frame.mu.Lock()
		frame.fields[key] = weak.Make(held)
		frame.mu.Unlock()
	}
}

// takeSharedDescribe notes that this VM uses a result, and holds it. It reports
// false for one the VM took before: its caches have lost it since, as they do
// when a grant is saved. The next describe then has picklist entries of its own,
// which are not === to the ones before, and texts of its own, which the heap
// counts beside them. So the VM builds that describe itself.
func (vm *VM) takeSharedDescribe(held *describeShareField) bool {
	if _, taken := vm.describeShareTaken[held]; taken {
		return false
	}
	if vm.describeShareTaken == nil {
		vm.describeShareTaken = make(map[*describeShareField]struct{})
	}
	vm.describeShareTaken[held] = struct{}{}
	return true
}

// describeShareFrameOf finds or opens the frame of the share for the context of
// this VM. It returns nil when the share holds enough of them. The rows a frame
// names decide rights, which each test works out itself, or the default user of
// a test without one; that test is not compared with others.
func (vm *VM) describeShareFrameOf(share *describeShareCache, frame describeFrame) *describeShareFrame {
	if frame.defaultRows != (rowsState{}) {
		return nil
	}
	frame.features, frame.featureCount = nil, 0
	frame.rows, frame.grants = [len(describeRowObjects)]rowsState{}, permissionSourcesKey{}
	key := describeShareFrameKey{frame: frame, features: strings.Join(vm.Org.Features, "\x00")}
	share.mu.Lock()
	defer share.mu.Unlock()
	held := share.describes[key]
	if held == nil && len(share.describes) < describeShareFrameLimit {
		held = &describeShareFrame{fields: make(map[describeShareFieldKey]weak.Pointer[describeShareField])}
		if share.describes == nil {
			share.describes = make(map[describeShareFrameKey]*describeShareFrame)
		}
		share.describes[key] = held
	}
	return held
}

// shareDescribeFields marks the tokens and entries a field describe holds as
// shared: code that writes a field of one takes a copy first.
func shareDescribeFields(describe Value) {
	mark := func(value *Value) bool {
		if value.Kind != ValueObject || value.Fields == nil || value.classInstance {
			return false
		}
		switch value.Type {
		case "Schema.SObjectType", "Schema.SObjectField", "Schema.PicklistEntry", "Schema.FilteredLookupInfo":
			value.fieldsShared = true
			return true
		}
		return false
	}
	for name, value := range describe.Fields {
		for i := range value.Coll.GetList() {
			mark(&value.Coll.GetList()[i])
		}
		if mark(&value) {
			describe.Fields[name] = value
		}
	}
}

// ownDescribeCollections gives a VM fields and collections of its own for a
// describe it shares, as if it had built it. The getters hand out copies, but
// Apex can name a collection of the result (d.picklistValues) and change it in
// place, and the test sees the change in its next describe. The tokens and
// entries stay shared; a write to one takes a copy first.
func ownDescribeCollections(describe Value) Value {
	describe.Fields = maps.Clone(describe.Fields)
	for _, name := range [...]string{"picklistValues", "referenceTo"} {
		if value := describe.Fields[name]; len(value.Coll.GetList()) != 0 {
			value.SetList(slices.Clone(value.Coll.GetList()))
			describe.Fields[name] = value
		}
	}
	if value := describe.Fields["controllerValues"]; value.Kind == ValueMap {
		value.SetMap(maps.Clone(value.Coll.GetMap()))
		value.SetMapKeys(maps.Clone(value.Coll.GetMapKeys()))
		value.SetMapOrder(slices.Clone(value.Coll.GetMapOrder()))
		describe.Fields["controllerValues"] = value
	}
	if info := describe.Fields["filteredLookupInfo"]; info.Kind == ValueObject {
		if names := info.Fields["controllingFields"]; len(names.Coll.GetList()) != 0 {
			names.SetList(slices.Clone(names.Coll.GetList()))
			info.Fields = maps.Clone(info.Fields)
			info.Fields["controllingFields"] = names
			describe.Fields["filteredLookupInfo"] = info
		}
	}
	return describe
}

// verifySharedFieldDescribe compares a shared result with the one this VM builds.
func verifySharedFieldDescribe(object, field string, shared, built Value) {
	if !sameDescribeValue(shared, built) {
		differs := ""
		for name, value := range built.Fields {
			if other, ok := shared.Fields[name]; !ok || !sameDescribeValue(other, value) {
				differs += " " + name
			}
		}
		panic(verificationFault("shared describe of " + object + "." + field + " differs in" + differs))
	}
}

// FieldDescribeBuilds returns how many field describes the process has built.
// Tests of other packages prove with it that a run shared them.
func FieldDescribeBuilds() uint64 { return fieldDescribeBuilds.Load() }
