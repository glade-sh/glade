package vm

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A describe of a field or an object is worked out from the schema, the source
// that asks and the running user. The describe caches of the VM hold the
// results, but their key (describeCacheKey) spells out some sixty answers about
// these three, and finding it took longer than anything Apex does with the
// result. keptDescribes finds the same result by comparing what the answers are
// made of. It never holds a result the caches would not return.
//
// What decides a key, and where it is found here:
//
//	the schema, namespace and objects of the org     metadataCacheLifetime
//	the org's features and API version               describeFrame.features, orgAPI
//	the source: API version, namespace, trigger,
//	whether a class or a test class runs             describeSource
//	asynchronous work, the state of the test,
//	depth of the runAs blocks                        describeFrame
//	the user, the user's profile and locale          describeUser, rows of Profile
//	permission sets, groups, muting, sessions that
//	activate a set, what a job or a runAs block
//	sees of them                                     permissionSourcesKey
//	a request whose user is held to the grants       describeFrame.restricted
//	grants on fields                                 rows of FieldPermissions
//
// A few objects and fields ask for more, such as the source version of every
// caller, the country of the org or the first describe of a transaction. keepsFieldDescribe and
// keepsObjectDescribe leave them to the long way.
type keptDescribes struct {
	frame   describeFrame
	now     *describeAnswers
	frames  map[describeFrame]*describeAnswers
	callers map[describeCaller]describeSource
	caller  describeCaller
	source  describeSource
	// plainUser is the last user object describeUserSpelled looked at.
	plainUser   unsafe.Pointer
	plainFields int
	// blocks counts the runAs blocks that began or ended. One of them sets aside
	// describes of custom objects, so object results belong to their block.
	blocks uint64
}

// describeAnswers holds the results one frame got, by the names a token holds.
type describeAnswers struct {
	fields  map[describedField]Value
	objects map[string]describedObject
	blocks  uint64
	// share is the frame that holds the results of other tests in this context.
	share *describeShareFrame
}

type describedField struct{ object, field string }

type describedObject struct {
	name     string
	describe Value
}

// The frames and the calling contexts one VM keeps.
const (
	describeFrameLimit  = 64
	describeCallerLimit = 4096
)

type describeFrame struct {
	source             describeSource
	user               describeUser
	grants             permissionSourcesKey
	rows               [len(describeRowObjects)]rowsState
	defaultRows        rowsState
	features           unsafe.Pointer
	featureCount       int
	orgAPI, async      string
	runner             string
	runAs, packages    int
	inTest             bool
	draining, seesData bool
	explicitUserMode   bool
	restricted         bool
}

// describeRowObjects are read for a key besides permissionSourceObjects. Of the
// User rows only the one of the user matters (describeUser), unless there is no
// user object: then defaultRows names the rows the default user is chosen from.
var describeRowObjects = [...]string{"Profile", "FieldPermissions"}

// describeCaller is what tells one calling context from another.
type describeCaller struct {
	context                            *typeContext
	class, methodClass, api, namespace string
	trigger                            bool
}

// describeSource is what a describe key asks about the calling context.
type describeSource struct {
	api, callerNamespace, namespace string
	saved, inClass, trigger         bool
	found, platform, anonymous      bool
	test                            bool
}

// describeUser is what a describe key asks about the user: the fields of the
// user object, and the locale and language of the stored row where the object
// has none.
type describeUser struct {
	kind                         ValueKind
	id, profile, profileName     string
	locale, language             string
	hasLocale, hasLanguage       bool
	storedLocale, storedLanguage describeStoredText
}

type describeStoredText struct {
	kind storage.ValueKind
	text string
}

// GLADE_KEPT_DESCRIBES=off finds every describe the long way. With verify every
// kept one is also found the long way, and the process stops if they differ.
var keptDescribesOff, verifyKeptDescribes = os.Getenv("GLADE_KEPT_DESCRIBES") == "off", os.Getenv("GLADE_KEPT_DESCRIBES") == "verify"

// SetKeptDescribeVerification turns the comparison on. The package tests do.
func SetKeptDescribeVerification(on bool) (restore func()) {
	describes, sources := verifyKeptDescribes, verifyPermissionSources
	verifyKeptDescribes, verifyPermissionSources = on, on
	return func() { verifyKeptDescribes, verifyPermissionSources = describes, sources }
}

// describeAnswersNow returns the results kept for the present frame, or nil
// when something that decides a key cannot be named.
func (vm *VM) describeAnswersNow() *describeAnswers {
	vm.ensureMetadataCacheGeneration()
	source, ok := vm.describeSourceNow()
	if !ok {
		return nil
	}
	frame := describeFrame{
		source: source, features: unsafe.Pointer(unsafe.SliceData(vm.Org.Features)), featureCount: len(vm.Org.Features),
		orgAPI: vm.Org.APIVersion, async: vm.currentAsyncKind, runner: vm.permRunnerUserID, explicitUserMode: vm.explicitUserModeAccess,
		restricted: vm.restrictedRequestUser(),
	}
	user := &vm.executionUser
	if test := vm.testContext; test != nil {
		if test.CurrentUser.Kind == "" {
			return nil
		}
		user = &test.CurrentUser
		frame.inTest, frame.draining, frame.seesData = true, test.Draining, test.SeeAllData
		frame.runAs, frame.packages = test.RunAsDepth, test.PackageRunAsDepth
	}
	kept := vm.keptDescribes
	if fields := *(*unsafe.Pointer)(unsafe.Pointer(&user.Fields)); fields != kept.plainUser || len(user.Fields) != kept.plainFields {
		if !describeUserSpelled(user) {
			return nil
		}
		kept.plainUser, kept.plainFields = fields, len(user.Fields)
	}
	if frame.user, ok = vm.describeUserOf(user); !ok {
		return nil
	}
	if frame.user.kind != ValueObject {
		if frame.defaultRows, ok = vm.rowsOf("User"); !ok {
			return nil
		}
	}
	if frame.grants, ok = vm.describeGrantsOf(frame.user.id); !ok {
		return nil
	}
	for i, object := range describeRowObjects {
		if frame.rows[i], ok = vm.rowsOf(object); !ok {
			return nil
		}
	}
	answers := kept.now
	if answers == nil || kept.frame != frame {
		if answers = kept.frames[frame]; answers == nil {
			if kept.frames == nil || len(kept.frames) >= describeFrameLimit {
				kept.frames = make(map[describeFrame]*describeAnswers)
			}
			answers = &describeAnswers{fields: make(map[describedField]Value)}
			kept.frames[frame] = answers
		}
		kept.frame, kept.now = frame, answers
	}
	if answers.objects == nil || answers.blocks != kept.blocks {
		answers.objects, answers.blocks = make(map[string]describedObject), kept.blocks
	}
	return answers
}

func (vm *VM) describeSourceNow() (describeSource, bool) {
	if vm.Org == nil || keptDescribesOff {
		return describeSource{}, false
	}
	context := vm.typeContextHere()
	if context == nil {
		return describeSource{}, false
	}
	method := &vm.currentMethod
	caller := describeCaller{
		context: context, class: vm.currentClass, methodClass: method.ClassName,
		api: method.APIVersion, namespace: method.Namespace, trigger: vm.currentTrigger,
	}
	kept := vm.keptDescribes
	if kept == nil {
		kept = &keptDescribes{callers: make(map[describeCaller]describeSource)}
		vm.keptDescribes = kept
	}
	if kept.caller == caller {
		return kept.source, true
	}
	source, ok := kept.callers[caller]
	if !ok {
		source = describeSource{
			api: caller.api, callerNamespace: vm.currentCallerNamespace(), namespace: caller.namespace,
			saved: caller.methodClass != "", inClass: caller.class != "", trigger: caller.trigger,
		}
		if source.inClass {
			class, found := vm.lookupClass(caller.class)
			source.found, source.platform = found, class.PlatformType
			source.anonymous = methodHasModifier(class.Modifiers, AnonymousClassModifier)
			source.test = vm.currentClassIsTest()
		}
		if len(kept.callers) >= describeCallerLimit {
			clear(kept.callers)
		}
		kept.callers[caller] = source
	}
	kept.caller, kept.source = caller, source
	return source, true
}

// describeUserOf reads what a describe key asks of the user object, straight
// from its fields: Apex can change them between two describes. A null counts as
// absent, as it does for the readers of a key. It reports false for a user
// without an Id and for a field that holds something else than a text.
func (vm *VM) describeUserOf(user *Value) (describeUser, bool) {
	out := describeUser{kind: user.Kind}
	if user.Kind != ValueObject {
		out.id = user.Text
		return out, true
	}
	text := func(name string) (string, bool, bool) {
		switch value, found := user.Fields[name]; {
		case !found || value.Kind == ValueNull:
			return "", false, true
		case value.Kind == ValueString:
			return value.Text, true, true
		default:
			text := stringField(*user, name)
			return text, true, text != ""
		}
	}
	var ok bool
	if out.id, _, ok = text("Id"); !ok || out.id == "" {
		return out, false
	}
	if out.profile, _, ok = text("ProfileId"); !ok {
		return out, false
	}
	if out.locale, out.hasLocale, ok = text("LocaleSidKey"); !ok {
		return out, false
	}
	if out.language, out.hasLanguage, ok = text("LanguageLocaleKey"); !ok {
		return out, false
	}
	if profile, found := user.Fields["Profile"]; found {
		out.profileName = stringField(profile, "Name")
	}
	if out.hasLocale && out.hasLanguage {
		return out, true
	}
	_, row, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(out.id))
	stored := func(name string) describeStoredText {
		value, held := row.Fields[name]
		if !held {
			value, held = row.GetField(name)
		}
		if !found || !held {
			return describeStoredText{}
		}
		return describeStoredText{value.Kind, value.String}
	}
	if !out.hasLocale {
		out.storedLocale = stored("LocaleSidKey")
	}
	if !out.hasLanguage {
		out.storedLanguage = stored("LanguageLocaleKey")
	}
	return out, true
}

// describeUserSpelled reports a user object that holds the names describeUserOf
// reads in no other spelling, which stringField would find too.
func describeUserSpelled(user *Value) bool {
	for field := range user.Fields {
		plain := storage.StripAnyNamespaceToken(field)
		for _, name := range [...]string{"Id", "ProfileId", "Profile", "LocaleSidKey", "LanguageLocaleKey"} {
			if len(plain) == len(name) && field != name && strings.EqualFold(plain, name) {
				return false
			}
		}
	}
	return true
}

// describeGrantsOf names the permission sets of the user as the rows give them.
func (vm *VM) describeGrantsOf(userID string) (permissionSourcesKey, bool) {
	if userID == "" {
		key := permissionSourcesKey{}
		for i, object := range permissionSourceObjects {
			var ok bool
			if key.rows[i], ok = vm.rowsOf(object); !ok {
				return key, false
			}
		}
		return key, true
	}
	held := vm.permissionSourcesOf(userID, false)
	return held.key, held.key.user != ""
}

// keepsFieldDescribe reports a field whose describe key asks for nothing beyond
// the frame.
func keepsFieldDescribe(namespace, object, field string) bool {
	if dot := strings.LastIndexByte(field, '.'); dot >= 0 {
		field = field[dot+1:]
	}
	field = storage.StripNamespaceToken(namespace, strings.TrimSpace(field))
	switch {
	case field == "", !describesByFrame(object),
		// The global describe, the callers up the stack and the country of the
		// org decide the targets.
		strings.EqualFold(field, "WhatId"), strings.EqualFold(field, "RowCause"),
		strings.EqualFold(object, "ThreatDetectionFeedback") && strings.EqualFold(field, "UserId"),
		// The first describe of a transaction decides its picklist.
		strings.EqualFold(object, "User") && strings.EqualFold(field, "LocaleSidKey"),
		strings.EqualFold(object, "Name") && strings.EqualFold(field, "Type"),
		storage.StandardFeaturePicklistField(object, field):
		return false
	}
	_, _, feature := storage.StandardFeaturePicklistCanonicalKey(object, field)
	return !feature
}

// keepsObjectDescribe reports an object whose describe key asks for nothing
// beyond the frame. A custom metadata type also asks for object grants, and
// ungranted record types for the callers.
func keepsObjectDescribe(object string, definition storage.ObjectDefinition) bool {
	return describesByFrame(object) && !hasSuffixFold(definition.APIName, "__mdt") &&
		definition.Metadata[dml.ScratchUngrantedRecordTypesKey] == "" &&
		definition.Metadata[plainTestInventoryTokenField] == "" && definition.Metadata[measuredGlobalInventoryField] == ""
}

// describesByFrame is false for objects whose key follows the version a source
// was saved at, the version or sharing of each caller, or the date.
func describesByFrame(object string) bool {
	switch {
	case strings.EqualFold(object, "Network"), strings.EqualFold(object, "Promotion"), storage.CapturedStandardDescribeUndeletable(object):
		return false
	}
	_, reference := storage.ResolveNamedApexReferenceObjectName(object)
	return !reference
}

// dropKeptDescribes runs when the describe caches lose or replace a result.
func (vm *VM) dropKeptDescribes() { vm.keptDescribes = nil }

// keptDescribesEnterBlock runs as a runAs block of a user begins and ends.
func (vm *VM) keptDescribesEnterBlock() {
	if vm.keptDescribes != nil {
		vm.keptDescribes.blocks++
	}
}

// verifyKeptDescribe compares a kept result with the one the long way gives.
func verifyKeptDescribe(what string, kept, again Value, err error) {
	if err != nil || !sameDescribeValue(kept, again) {
		panic(verificationFault(fmt.Sprintf("kept describe of %s: %v, again %v (%v)", what, kept, again, err)))
	}
}

// sameDescribeValue compares two values except for their identity: some lists
// and tokens of a describe are made for each call.
func sameDescribeValue(a, b Value) bool {
	entries := func(a, b map[string]Value) bool {
		if len(a) != len(b) {
			return false
		}
		if heapMapAddr(a) == heapMapAddr(b) {
			return true
		}
		for key, value := range a {
			other, ok := b[key]
			if !ok || !sameDescribeValue(value, other) {
				return false
			}
		}
		return true
	}
	if !entries(a.Fields, b.Fields) || !entries(a.Coll.GetMap(), b.Coll.GetMap()) || !entries(a.Coll.GetMapKeys(), b.Coll.GetMapKeys()) || len(a.Coll.GetList()) != len(b.Coll.GetList()) || len(a.Coll.GetSet()) != len(b.Coll.GetSet()) {
		return false
	}
	for i := range a.Coll.GetList() {
		if !sameDescribeValue(a.Coll.GetList()[i], b.Coll.GetList()[i]) {
			return false
		}
	}
	if !slices.Equal(a.Coll.GetMapOrder(), b.Coll.GetMapOrder()) || !reflect.DeepEqual(a.Coll.GetSet(), b.Coll.GetSet()) {
		return false
	}
	a.Ref = b.Ref
	a.Fields = b.Fields
	a.Coll = b.Coll // What is left of it says who keeps it.
	a.fieldsShared = b.fieldsShared
	return reflect.DeepEqual(a, b)
}
