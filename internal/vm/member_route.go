package vm

import (
	"maps"
	"os"
	"strings"
	"sync"
	"sync/atomic"
)

// A member call on a platform object used to ask some thirty families of
// handlers, one after another, whether it is theirs. Nearly all of them decide
// by the type name of the receiver, some by the member name as well. That part
// of the answer is a route: it is worked out once for the two names and kept
// for all VMs. It only says who cannot answer. The families that can are asked
// in their old order, with everything else they look at.

// memberRouteVerify asks the families a route leaves out all the same and
// panics when one of them answers. The package tests turn it on.
var memberRouteVerify = os.Getenv("GLADE_MEMBER_ROUTES") == "verify"

// SetMemberRouteVerification turns the check of the routes on or off.
func SetMemberRouteVerification(on bool) (restore func()) {
	previous := memberRouteVerify
	memberRouteVerify = on
	return func() { memberRouteVerify = previous }
}

// platformMemberRoute is what the names of a type and of a member say about a
// call on a platform object.
type platformMemberRoute struct {
	// method is the spelling the handlers use, a constant. It is empty for a
	// member they do not name: the caller's own text stays then. A handler can
	// store it in a value, and the heap model counts a text once per address.
	method string
	// platformType is the case of the switch in callPlatformObjectMember.
	platformType string
	// early: a family before that switch may answer.
	early bool
	// surfaces: one of platformObjectMemberSurfaces may answer.
	surfaces bool
	// provisioning: a class that extends a UserProvisioning base has the member.
	provisioning bool
}

var platformMemberRoutes keptByName[platformMemberRoute]

func platformMemberRouteOf(typeName, method string) platformMemberRoute {
	return platformMemberRoutes.get(typeName, method, findPlatformMemberRoute)
}

func findPlatformMemberRoute(typeName, method string) platformMemberRoute {
	route := platformMemberRoute{platformType: typeName}
	if name, ok := platformObjectMemberName(typeName, method); ok {
		route.method, method = name, name
	}
	lower := strings.ToLower(typeName)
	if strings.HasPrefix(lower, "flow.interview.") {
		route.platformType = "Flow.Interview"
	}
	namespace, _, _ := strings.Cut(lower, ".")
	named := Value{Kind: ValueObject, Type: typeName}
	route.provisioning = provisioningMembers[strings.ToLower(method)]
	route.surfaces = route.provisioning || !isASCII(typeName) || surfaceNamespaces[namespace] || surfaceTypes[lower] ||
		packagedControllerUnsupportedMethod(typeName, method) || packagedControllerDefaultMethod(typeName, method) ||
		industryControllerUnsupportedInstance(typeName, method) || industryControllerDefaultInstance(typeName, method)
	route.early = route.surfaces || earlyNamespaces[namespace] || earlyTypes[lower] ||
		isExceptionType(typeName) || isIteratorValue(named) || databaseResultObjectLike(named) || componentApexRuntimeType(typeName)
	return route
}

// What the families before the switch in callPlatformObjectMemberOfType decide
// by, in lower case. An entry may let too many calls through to them, but a
// type that is missing here never reaches its family. The package tests ask
// the families for the types that are not listed and fail when one answers.
var (
	// surfaceNamespaces and surfaceTypes belong to platformObjectMemberSurfaces.
	surfaceNamespaces = newNameSet("sfsqlquery", "context", "datacloud", "commerce_inventory", "commerce_ordermanagement",
		"userprovisioning", "workflow", "txnsecurity", "social", "wave", "compression", "cartextension", "slack")
	surfaceTypes = newNameSet("orginstrumentationoperation", "orginstrumentationcontext", "orginstrumentationservice",
		"eventbus.eventpublishfailurecallback", "eventbus.eventpublishsuccesscallback")
	earlyNamespaces = newNameSet("connectapi", "approval", "commercepayments", "auth", "invocable", "site", "liveagent",
		"support", "chatteranswers", "richmessaging", "apptbooking", "nlppredictions", "quickaction", "canvas", "dataweave", "dom")
	earlyTypes = newNameSet("type", "apexpages.message", "sandboxcontext", "restrequest", "restresponse", "xmlstreamreader",
		"xmlstreamwriter", "database.unitofwork", "database.queryoptions", "database.queryoptionsbuilder", "system.jwetoken")
	// provisioningMembers are what a class that extends a UserProvisioning
	// base answers. Only for them is the class hierarchy searched.
	provisioningMembers = newNameSet("start", "execute", "finish", "flowinputpreprocessing", "flowpostprocessing",
		"postbatchprocessing", "geteventprefix", "getflowname", "getflownamespace", "getperbatchupl", "getperbatchupr",
		"getuprtonewuplmap", "hasflow", "hasfloworapex", "builddescribecall", "describe", "getpluginclassname")
)

func newNameSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// objectTypeRoute is what the name of a type says about a member call on an
// object of that type, before its class is looked up.
type objectTypeRoute struct {
	cart               bool // callCartObjectMember may answer
	queueableSignature bool // QueueableDuplicateSignature and its builder
	platformFirst      bool // the platform answers before a generated class does
	exception          bool
}

var objectTypeRoutes keptByName[objectTypeRoute]

func objectTypeRouteOf(typeName string) objectTypeRoute {
	return objectTypeRoutes.get(typeName, "", findObjectTypeRoute)
}

func findObjectTypeRoute(typeName, _ string) objectTypeRoute {
	_, cartList := cartListType(typeName)
	return objectTypeRoute{
		cart:               cartList || hasTypePrefixFold(typeName, "CartExtension"),
		queueableSignature: queueableDuplicateSignaturePlatformObjectType(typeName),
		platformFirst: visualEditorPlatformObjectType(typeName) || cachePartitionPlatformObjectType(typeName) ||
			authConfigurationPlatformObjectType(typeName) || metadataContainerPlatformObjectType(typeName) ||
			localRuntimeHarnessPlatformObjectType(typeName) || componentApexRuntimeType(typeName) ||
			generatedPlatformRuntimePrecedenceType(typeName),
		exception: isExceptionType(typeName),
	}
}

// maxKeptByName bounds a table: Apex can make up type names without end.
const maxKeptByName = 1 << 14

// keptByName keeps answers that depend on two names alone, for all VMs. Reading
// one takes no lock. A new one is held under the lock until as many questions
// went there as the table has answers; then both parts become the new table.
// A full table takes no more, and other names are worked out each time.
type keptByName[V any] struct {
	kept  atomic.Pointer[map[namePair]V]
	full  atomic.Bool
	mu    sync.Mutex
	fresh map[namePair]V
	asked int
}

type namePair struct{ first, second string }

func (t *keptByName[V]) get(first, second string, find func(first, second string) V) V {
	if kept := t.kept.Load(); kept != nil {
		if answer, ok := (*kept)[namePair{first, second}]; ok {
			return answer
		}
	}
	if t.full.Load() {
		return find(first, second)
	}
	return t.getFresh(first, second, find)
}

func (t *keptByName[V]) getFresh(first, second string, find func(first, second string) V) V {
	t.mu.Lock()
	defer t.mu.Unlock()
	var kept map[namePair]V
	if table := t.kept.Load(); table != nil {
		kept = *table
	}
	if answer, ok := kept[namePair{first, second}]; ok {
		return answer
	}
	answer, ok := t.fresh[namePair{first, second}]
	if !ok {
		// The names can be parts of a whole source text, which must not stay.
		first, second = strings.Clone(first), strings.Clone(second)
		answer = find(first, second)
		if t.full.Load() {
			return answer
		}
		if t.fresh == nil {
			t.fresh = make(map[namePair]V)
		}
		t.fresh[namePair{first, second}] = answer
	}
	t.asked++
	if full := len(kept)+len(t.fresh) >= maxKeptByName; full || t.asked > len(kept) {
		merged := make(map[namePair]V, len(kept)+len(t.fresh))
		maps.Copy(merged, kept)
		maps.Copy(merged, t.fresh)
		t.kept.Store(&merged)
		t.full.Store(full)
		t.fresh, t.asked = nil, 0
	}
	return answer
}
