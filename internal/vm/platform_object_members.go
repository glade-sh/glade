package vm

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) generatedPlatformStaticDefault(callee string, args []Value) (Value, bool) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok {
		dot := strings.LastIndex(callee, ".")
		if dot <= 0 || dot >= len(callee)-1 {
			return Null, false
		}
		className, methodName = callee[:dot], callee[dot+1:]
	}
	if value, handled := vm.generatedOptionalWrapperStaticDefault(className, methodName, args); handled {
		return value, true
	}
	if strings.EqualFold(className, "wave.QueryBuilder") {
		if value, handled := callWaveQueryBuilderStaticDefault(methodName, args); handled {
			return value, true
		}
	}
	if waveEnumLikeRuntimeType(className) && strings.EqualFold(methodName, "valueOf") {
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, false
		}
		value := Object(className)
		value.Text = args[0].Text
		value.Fields["ordinal"] = Int(0)
		return value, true
	}
	if waveEnumLikeRuntimeType(className) && strings.EqualFold(methodName, "ordinal") {
		if len(args) != 0 {
			return Null, false
		}
		return Int(0), true
	}
	if strings.EqualFold(className, "CartExtension.CartTestUtil") {
		if value, handled := vm.callCartExtensionCartTestUtilStaticDefault(methodName, args); handled {
			return value, true
		}
	}
	if strings.EqualFold(className, "Invocable.Action") {
		if action, handled := newInvocableAction(methodName, args); handled {
			return action, true
		}
	}
	if strings.EqualFold(className, "WebStoreContext") && strings.EqualFold(methodName, "getCommerceContext") {
		return Null, false
	}
	if (strings.EqualFold(className, "Cache.Partition") ||
		strings.EqualFold(className, "Cache.OrgPartition") ||
		strings.EqualFold(className, "Cache.SessionPartition")) &&
		strings.EqualFold(methodName, "validateCacheBuilder") {
		if len(args) != 1 {
			return Null, false
		}
		return Null, true
	}
	if (strings.EqualFold(className, "ConnectApi.Communities") || strings.EqualFold(className, "System.ConnectApi.Communities")) &&
		(strings.EqualFold(methodName, "getCommunity") || strings.EqualFold(methodName, "getCommunities")) {
		return Null, false
	}
	if !vm.generatedPlatformMethodFallbackType(className) {
		return Null, false
	}
	method, ok := vm.generatedPlatformMethodForArgs(className, methodName, args, true)
	if !ok {
		return Null, false
	}
	if !vm.generatedPlatformMethodAllowsDefault(method) {
		return Null, false
	}
	return vm.generatedPlatformMethodDefaultReturn(method, Null, args), true
}

func (vm *VM) callPushUpgradeCustomizationRepository(callee string, args []Value) (Value, bool, error) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !strings.EqualFold(className, "PushUpgradeCustomizationRepository") {
		return Null, false, nil
	}
	methodName = canonicalStdlibMemberName(methodName,
		"create",
		"deleteById",
		"deleteByIndex",
		"getCustomUpgradeAllowedForId",
		"getCustomUpgradeAllowedForIndex",
		"getCustomUpgradeTypeForId",
		"getCustomUpgradeTypeForIndex",
		"setCustomUpgradeAllowedForId",
		"setCustomUpgradeAllowedForIndex",
	)
	switch methodName {
	case "create",
		"deleteById",
		"deleteByIndex",
		"getCustomUpgradeAllowedForId",
		"getCustomUpgradeAllowedForIndex",
		"getCustomUpgradeTypeForId",
		"getCustomUpgradeTypeForIndex",
		"setCustomUpgradeAllowedForId",
		"setCustomUpgradeAllowedForIndex":
		return Null, true, unsupportedCallError("PushUpgradeCustomizationRepository." + methodName + " local push-upgrade customization repository service")
	default:
		return Null, true, unsupportedCallError(callee + " local push-upgrade customization repository surface")
	}
}

func stringValueOrEmpty(value Value) string {
	if value.Kind == ValueString {
		return value.Text
	}
	if text, ok := platformScalarObjectText(value); ok {
		return text
	}
	return ""
}

func (vm *VM) callAppLauncherControllerStatic(callee string, args []Value) (Value, bool, error) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !hasPrefixFold(className, "applauncher.") {
		return Null, false, nil
	}
	name := strings.ToLower(methodName)
	switch strings.ToLower(className) {
	case "applauncher.loginformcontroller":
		switch name {
		case "getforgotpasswordurl":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return String("/ForgotPassword"), true, nil
		case "getisselfregistrationenabled", "getisusernamepasswordenabled":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return Bool(true), true, nil
		case "getloginrightframeurl":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return String(""), true, nil
		case "getselfregistrationurl":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return String("/SelfRegister"), true, nil
		case "getusernamepasswordselfregenabled":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			out := typedMap("Map<String,Boolean>")
			out.Coll.GetMap()[mapKey(String("usernamePasswordEnabled"))] = Bool(true)
			out.Coll.GetMap()[mapKey(String("selfRegistrationEnabled"))] = Bool(true)
			return out, true, nil
		case "login", "logingetpagerefurl":
			if len(args) != 3 {
				return Null, true, fmt.Errorf("%s expects 3 arguments", callee)
			}
			return String(vm.appLauncherStartURL(args[2])), true, nil
		case "setexperienceid":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("%s expects 1 argument", callee)
			}
			return String(""), true, nil
		}
	case "applauncher.selfregistercontroller":
		switch name {
		case "getextrafields":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("%s expects 1 argument", callee)
			}
			return typedList("List<Map<String,Object>>"), true, nil
		case "isvalidpassword":
			if len(args) != 2 {
				return Null, true, fmt.Errorf("%s expects 2 arguments", callee)
			}
			password := ""
			confirm := ""
			if args[0].Kind == ValueString {
				password = args[0].Text
			}
			if args[1].Kind == ValueString {
				confirm = args[1].Text
			}
			return Bool(password != "" && password == confirm), true, nil
		case "selfregistergetredirecturl":
			if len(args) != 11 {
				return Null, true, fmt.Errorf("%s expects 11 arguments", callee)
			}
			return String(vm.appLauncherRegistrationRedirectURL(args[6], args[8])), true, nil
		case "commonselfregistergetredirecturl":
			if len(args) != 13 {
				return Null, true, fmt.Errorf("%s expects 13 arguments", callee)
			}
			return String(vm.appLauncherRegistrationRedirectURL(args[6], args[8])), true, nil
		case "setexperienceid":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("%s expects 1 argument", callee)
			}
			return String(""), true, nil
		case "selfregister":
			return Null, true, unsupportedCallError(callee + " local user registration service flow")
		}
	case "applauncher.sociallogincontroller":
		switch name {
		case "getauthproviders":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return typedList("List<AuthProvider>"), true, nil
		case "getsamlproviders":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
			}
			return typedList("List<SamlSsoConfig>"), true, nil
		case "getcommunitydomainssourl", "getsamlssourl", "getsamlssourlnocache", "getssourl":
			if len(args) != 2 {
				return Null, true, fmt.Errorf("%s expects 2 arguments", callee)
			}
			return String(vm.appLauncherSsoURL(methodName, args[0], args[1])), true, nil
		case "handleidp":
			return Null, true, unsupportedCallError(callee + " local identity provider callback flow")
		}
	case "applauncher.forgotpasswordcontroller":
		switch name {
		case "setexperienceid":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("%s expects 1 argument", callee)
			}
			return String(""), true, nil
		case "forgotpassword":
			if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueString {
				return Null, true, fmt.Errorf("%s expects username and redirect URL Strings", callee)
			}
			return Null, true, unsupportedCallError(callee + " local password reset flow")
		}
	}
	return Null, false, nil
}

func (vm *VM) appLauncherStartURL(value Value) string {
	if value.Kind == ValueString && strings.TrimSpace(value.Text) != "" {
		return value.Text
	}
	return "/"
}

func (vm *VM) appLauncherRegistrationRedirectURL(confirmURL, startURL Value) string {
	if confirmURL.Kind == ValueString && strings.TrimSpace(confirmURL.Text) != "" {
		return confirmURL.Text
	}
	return vm.appLauncherStartURL(startURL)
}

func (vm *VM) appLauncherSsoURL(methodName string, startURL, provider Value) string {
	path := "sso"
	switch strings.ToLower(methodName) {
	case "getsamlssourl", "getsamlssourlnocache":
		path = "saml"
	}
	providerName := stringValueOrEmpty(provider)
	if providerName == "" {
		providerName = "local"
	}
	query := url.Values{}
	query.Set("startURL", vm.appLauncherStartURL(startURL))
	return strings.TrimRight(vm.salesforceBaseURL(), "/") + "/services/auth/" + path + "/" + url.PathEscape(providerName) + "?" + query.Encode()
}

func (vm *VM) callConnectAPITestFixtureStatic(callee string, args []Value) (Value, bool, error) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !hasTypePrefixFold(className, "ConnectApi") {
		return Null, false, nil
	}
	if connectAPITestSetterName(methodName) {
		method, ok := vm.generatedPlatformStaticMethodByNameArity(className, methodName, len(args))
		if !ok || !strings.EqualFold(method.ReturnType, "void") || len(args) == 0 {
			return Null, false, nil
		}
		if vm.testContext == nil {
			return Null, true, nil
		}
		if vm.testContext.ConnectAPIFixtures == nil {
			vm.testContext.ConnectAPIFixtures = make(map[string]Value)
		}
		targetMethod := connectAPITestSetterTarget(methodName)
		vm.testContext.ConnectAPIFixtures[connectAPITestFixtureKey(className, targetMethod, args[:len(args)-1])] = args[len(args)-1]
		return Null, true, nil
	}
	if vm.testContext == nil || len(vm.testContext.ConnectAPIFixtures) == 0 {
		return Null, false, nil
	}
	if _, ok := vm.generatedPlatformStaticMethodByNameArity(className, methodName, len(args)); !ok {
		return Null, false, nil
	}
	value, ok := vm.testContext.ConnectAPIFixtures[connectAPITestFixtureKey(className, methodName, args)]
	if !ok {
		return Null, false, nil
	}
	return value, true, nil
}

func (vm *VM) callConnectAPIReadOnlyStaticDefault(callee string, args []Value) (Value, bool) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !connectAPIReadOnlyHarnessType(className) {
		return Null, false
	}
	method, ok := vm.generatedPlatformStaticMethodByNameArity(className, methodName, len(args))
	if !ok || !connectAPIReadOnlyHarnessReturn(method.ReturnType) {
		return Null, false
	}
	if strings.EqualFold(className, "ConnectApi.ChatterUsers") && strings.EqualFold(methodName, "getFollowings") {
		return Null, false
	}
	if !connectAPIReadOnlyHarnessMethodAllowed(className, methodName) {
		return Null, false
	}
	return vm.generatedPlatformMethodDefaultReturn(method, Null, args), true
}

func (vm *VM) callConnectAPIPrimaryUsageStaticOutcome(callee string, args []Value) (Value, bool, error) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !connectAPIPrimaryUsageClass(className) {
		return Null, false, nil
	}
	if connectAPIPrimaryUsageAllowedMethod(className, methodName) {
		return Null, false, nil
	}
	return Null, true, newExceptionError("ConnectApi.ConnectApiException", callee+" is not supported in local tests")
}

func connectAPIPrimaryUsageClass(className string) bool {
	switch strings.ToLower(strings.TrimSpace(className)) {
	case "connectapi.namedcredentials", "connectapi.userprofiles":
		return true
	default:
		return false
	}
}

func connectAPIPrimaryUsageAllowedMethod(className, methodName string) bool {
	classLower := strings.ToLower(strings.TrimSpace(className))
	methodLower := strings.ToLower(strings.TrimSpace(methodName))
	switch classLower {
	case "connectapi.namedcredentials":
		return methodLower == "getnamedcredentials" ||
			methodLower == "createexternalcredential" ||
			methodLower == "createnamedcredential" ||
			methodLower == "getexternalcredential"
	case "connectapi.userprofiles":
		return methodLower == "getuserprofile" ||
			methodLower == "getphoto" ||
			methodLower == "setphoto" ||
			methodLower == "deletephoto"
	default:
		return false
	}
}

func connectAPIReadOnlyHarnessType(typeName string) bool {
	switch strings.ToLower(typeName) {
	case "connectapi.chatterfeeds",
		"connectapi.chattergroups",
		"connectapi.chattermessages",
		"connectapi.chatterusers",
		"connectapi.chatterfavorites",
		"connectapi.chatter",
		"connectapi.topics",
		"connectapi.recommendations",
		"connectapi.actionlinks",
		"connectapi.actionplan",
		"connectapi.announcements",
		"connectapi.botversionactivation",
		"connectapi.cdpcalculatedinsight",
		"connectapi.cdpcatalog",
		"connectapi.cdpoptimizationconnectapi",
		"connectapi.cdpquery",
		"connectapi.cdpquickattributes",
		"connectapi.cdpsegment",
		"connectapi.communities",
		"connectapi.communitymoderation",
		"connectapi.commercebuyerexperience",
		"connectapi.commercecart",
		"connectapi.commercecatalog",
		"connectapi.commerceinventory",
		"connectapi.commercepromotions",
		"connectapi.commercesearch",
		"connectapi.commercestorepricing",
		"connectapi.commercewishlist",
		"connectapi.employeeprofiles",
		"connectapi.fieldset",
		"connectapi.knowledge",
		"connectapi.managedcontent",
		"connectapi.managedcontentchannels",
		"connectapi.managedcontentdelivery",
		"connectapi.managedtopics",
		"connectapi.managedcontentspaces",
		"connectapi.mentions",
		"connectapi.namedcredentials",
		"connectapi.navigationmenu",
		"connectapi.omnichannelinventoryservice",
		"connectapi.nextbestaction",
		"connectapi.ordersummary",
		"connectapi.personalization",
		"connectapi.recordalert",
		"connectapi.records",
		"connectapi.recordui",
		"connectapi.repricing",
		"connectapi.sharing",
		"connectapi.sites",
		"connectapi.smartdatadiscovery",
		"connectapi.einsteinllm",
		"connectapi.userprofiles",
		"connectapi.emailmergefieldservice",
		"connectapi.eventmanagementapis",
		"connectapi.evfsdk",
		"connectapi.example",
		"connectapi.exampleidlapifamily",
		"connectapi.externalmanagedaccount",
		"connectapi.flowapprovalprocesses",
		"connectapi.guardrail",
		"connectapi.manufacturingsamplemanagement",
		"connectapi.marketingintegration",
		"connectapi.orchestration",
		"connectapi.zones":
		return true
	default:
		return false
	}
}

func connectAPIReadOnlyHarnessMethodAllowed(typeName, methodName string) bool {
	name := strings.ToLower(methodName)
	switch strings.ToLower(typeName) {
	case "connectapi.cdpcalculatedinsight":
		return name == "getcalculatedinsight" ||
			name == "getcalculatedinsights" ||
			name == "refreshstatuscalculatedinsight" ||
			name == "validatecalculatedinsight"
	case "connectapi.cdpcatalog":
		return name == "getfieldlineage" || name == "getlineage"
	case "connectapi.cdpoptimizationconnectapi":
		switch name {
		case "getdatamodelobject", "getformulafunctions", "getoptimizationdatalakeobject",
			"getoptimizationdatalakeobjects", "getoptimizationdatamodelobjects",
			"getoptimizationdataspaces", "getoptimizationdefinitions",
			"getoptimizationformulaoperators", "getoptimizationorgvalues",
			"getsingleoptimizationdefinition", "getdatamodelobjectquerycount",
			"getoptimizationjobdetails", "getoptimizationjobstatusbyid",
			"getoptimizationjobsfordefinition", "postdatamodelobjectquerycount",
			"validateformulasyntax":
			return true
		default:
			return false
		}
	case "connectapi.cdpquery":
		switch name {
		case "getallmetadata", "getdatagraphmetadata", "getinsightsmetadata",
			"getmetadataentities", "getnextbatchmetadataentities", "getprofilemetadata",
			"getdatagraphdata", "getdatagraphdatawithlookupkeys", "nextbatchansisqlv2",
			"queryansisql", "queryansisqlv2", "querycalculatedinsights",
			"queryprofileapi", "querysql", "querysqlrows", "querysqlstatus",
			"universalidlookupbysourceid":
			return true
		default:
			return false
		}
	case "connectapi.cdpquickattributes":
		return name == "getquickattributebyidorname" || name == "getquickattributes"
	case "connectapi.cdpsegment":
		return name == "getsegment" ||
			name == "getsegmentbyid" ||
			name == "getsegments" ||
			name == "getsegmentsfilteredpaginated" ||
			name == "getsegmentspaginated"
	case "connectapi.einsteinllm":
		return name == "getoutputlanguages" || name == "getprompttemplates"
	case "connectapi.nextbestaction":
		return name == "getrecommendation" ||
			name == "getrecommendationreaction" ||
			name == "getrecommendationreactions"
	case "connectapi.personalization":
		return name == "getaudience" ||
			name == "getaudiencebatch" ||
			name == "getaudiences" ||
			name == "gettarget" ||
			name == "gettargetbatch" ||
			name == "gettargets"
	case "connectapi.smartdatadiscovery":
		return strings.HasPrefix(name, "get")
	case "connectapi.botversionactivation":
		return name == "getversionactivationinfo"
	case "connectapi.emailmergefieldservice":
		return name == "getmergefields"
	case "connectapi.eventmanagementapis":
		return strings.HasPrefix(name, "get")
	case "connectapi.evfsdk":
		return name == "geteventtypes"
	case "connectapi.example":
		return strings.HasPrefix(name, "get")
	case "connectapi.exampleidlapifamily":
		return strings.HasPrefix(name, "get")
	case "connectapi.externalmanagedaccount":
		return strings.HasPrefix(name, "get")
	case "connectapi.flowapprovalprocesses":
		return name == "getflowapprovalprocesswithstatus"
	case "connectapi.guardrail":
		return strings.HasPrefix(name, "get") || name == "postvalidateguardrail"
	case "connectapi.manufacturingsamplemanagement":
		return name == "getproductrequirementspecification" ||
			name == "getproductrequirementspecificationversion"
	case "connectapi.marketingintegration":
		return name == "getform"
	case "connectapi.orchestration":
		return name == "getorchestrationinstance"
	case "connectapi.chatter":
		return name == "getfollowers" || name == "getsubscription"
	case "connectapi.chatterfeeds":
		return connectAPIReadOnlyHarnessMethod(methodName) ||
			name == "iscommenteditablebyme" ||
			name == "isfeedelementeditablebyme" ||
			name == "ismodified" ||
			connectAPIChatterSoftNoOpMethod(name)
	case "connectapi.chattergroups":
		return connectAPIReadOnlyHarnessMethod(methodName) ||
			name == "follow" ||
			name == "requestgroupmembership"
	case "connectapi.chattermessages":
		return connectAPIReadOnlyHarnessMethod(methodName) ||
			name == "markconversationread"
	case "connectapi.chatterusers":
		return connectAPIReadOnlyHarnessMethod(methodName) ||
			name == "follow"
	case "connectapi.communities":
		return name == "getcommunities" || name == "getcommunitytemplates"
	case "connectapi.communitymoderation":
		return name == "getflagsoncomment" ||
			name == "getflagsonfeedelement" ||
			name == "getflagsonfeeditem"
	case "connectapi.actionlinks":
		return strings.HasPrefix(name, "getactionlink")
	case "connectapi.actionplan":
		return name == "getactionplantemplateitems"
	case "connectapi.commercebuyerexperience":
		return connectAPICommerceBuyerExperienceReadMethod(name)
	case "connectapi.commercecart":
		return connectAPICommerceCartReadMethod(name)
	case "connectapi.commerceinventory":
		return name == "getinventorylevels" ||
			name == "checkinventoryavailability"
	case "connectapi.commercepromotions":
		return name == "evaluate"
	case "connectapi.commercewishlist":
		return name == "getwishlist" ||
			name == "getwishlistitems" ||
			name == "getwishlistsummaries"
	case "connectapi.ordersummary":
		return name == "adjustpreview" ||
			name == "previewcancel" ||
			name == "previewcancelall" ||
			name == "previewchangeordersummary" ||
			name == "previewreturn"
	case "connectapi.repricing":
		return name == "productdetails" ||
			name == "searchproducts"
	default:
		if connectAPIMutationMethod(name) {
			return false
		}
		return connectAPIReadOnlyHarnessMethod(methodName)
	}
}

func connectAPICommerceBuyerExperienceReadMethod(name string) bool {
	switch name {
	case "calculateadjustmentaggregates",
		"getbuyerprofile", "getcommerceaccountaddress", "geteffectiveaccountdetail",
		"getorderdeliverygroupsummaries", "getorderitemsummaries",
		"getorderitemsummaryadjustments", "getordershipmentitems",
		"getordershipments", "getordersummaries", "getordersummary",
		"getordersummaryadjustments", "getpurchasedproducts", "lookupordersummary":
		return true
	default:
		return false
	}
}

func connectAPICommerceCartReadMethod(name string) bool {
	switch name {
	case "calculatecart",
		"getcartcollection", "getcartcompactsummary", "getcartcoupons",
		"getcartitempromotion", "getcartitems", "getcartpromotions",
		"getcartsummary", "getchildcartitems", "getproductcartitem",
		"getproductcartitems":
		return true
	default:
		return false
	}
}

func connectAPIChatterSoftNoOpMethod(name string) bool {
	switch name {
	case "likecomment",
		"likefeedelement",
		"likefeeditem",
		"sharefeedelement",
		"sharefeeditem",
		"voteonfeedelementpoll",
		"voteonfeedpoll":
		return true
	default:
		return false
	}
}

func connectAPIReadOnlyHarnessMethod(methodName string) bool {
	name := strings.ToLower(methodName)
	return strings.HasPrefix(name, "get") ||
		strings.HasPrefix(name, "search") ||
		strings.HasPrefix(name, "find") ||
		strings.HasPrefix(name, "list") ||
		strings.HasPrefix(name, "query")
}

func connectAPIMutationMethod(methodName string) bool {
	name := strings.ToLower(methodName)
	if strings.Contains(name, "authurl") {
		return true
	}
	for _, prefix := range []string{
		"add", "assign", "ban", "block", "create", "delete", "edit", "follow",
		"join", "leave", "like", "mute", "pin", "post", "publish", "remove",
		"send", "set", "subscribe", "unfollow", "unpublish", "update",
	} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func connectAPIReadOnlyHarnessReturn(returnType string) bool {
	return returnType != "" && !strings.EqualFold(returnType, "void")
}

func (vm *VM) generatedPlatformStaticMethodByNameArity(className, methodName string, arity int) (Method, bool) {
	methodsByName := lookupGeneratedPlatformMethods(strings.ToLower(className))
	if len(methodsByName) == 0 {
		return Method{}, false
	}
	for _, method := range methodsByName[strings.ToLower(methodName)] {
		if method.IsStatic && len(method.Params) == arity {
			return method, true
		}
	}
	return Method{}, false
}

func connectAPITestSetterName(methodName string) bool {
	return len(methodName) > len("setTest") && hasPrefixFold(methodName, "settest")
}

func connectAPITestSetterTarget(methodName string) string {
	target := methodName[len("setTest"):]
	if target == "" {
		return target
	}
	return strings.ToLower(target[:1]) + target[1:]
}

func connectAPITestFixtureKey(className, methodName string, args []Value) string {
	parts := []string{strings.ToLower(className), strings.ToLower(methodName)}
	for _, arg := range args {
		parts = append(parts, mapKeyWithSeen(arg, map[uint64]bool{}))
	}
	return strings.Join(parts, "\x00")
}

func (vm *VM) generatedOptionalWrapperStaticDefault(className, methodName string, args []Value) (Value, bool) {
	if !vm.generatedOptionalWrapperType(className) {
		return Null, false
	}
	switch strings.ToLower(methodName) {
	case "empty":
		if len(args) != 0 {
			return Null, false
		}
		return vm.newGeneratedOptionalWrapper(className, false, Null), true
	case "of":
		if len(args) != 1 {
			return Null, false
		}
		return vm.newGeneratedOptionalWrapper(className, true, args[0]), true
	default:
		return Null, false
	}
}

func (vm *VM) callCartExtensionCartTestUtilStaticDefault(methodName string, args []Value) (Value, bool) {
	if cart, handled := vm.cartTestFixture(methodName, args); handled {
		return cart, true
	}
	switch strings.ToLower(methodName) {
	case "createcart":
		if len(args) != 0 && len(args) != 1 {
			return Null, false
		}
	case "getcart":
		if len(args) != 1 {
			return Null, false
		}
	default:
		return Null, false
	}
	cart := vm.generatedPlatformDefaultValue("CartExtension.Cart", Null)
	if cart.Kind != ValueObject {
		cart = Object("CartExtension.Cart")
	}
	if strings.EqualFold(methodName, "createCart") && len(args) == 1 {
		cart.Fields["webStoreType"] = args[0]
	}
	if strings.EqualFold(methodName, "getCart") {
		cart.Fields["id"] = args[0]
	}
	return cart, true
}

func (vm *VM) newGeneratedOptionalWrapper(typeName string, present bool, value Value) Value {
	if generated, ok := lookupGeneratedPlatformTypeNamed(typeName); ok {
		object := vm.newGeneratedPlatformObject(generated)
		object.Fields["__optional_present"] = Bool(present)
		object.Fields["__optional_value"] = value
		object.Fields["isPresent"] = Bool(present)
		return object
	}
	object := Object(typeName)
	object.Fields["__optional_present"] = Bool(present)
	object.Fields["__optional_value"] = value
	object.Fields["isPresent"] = Bool(present)
	return object
}

func sfsqlquerySafeHarnessType(typeName string) bool {
	switch typeName {
	case "sfsqlquery.QueryHandle", "sfsqlquery.SqlStatement", "sfsqlquery.SqlRowIterator", "sfsqlquery.SqlQueueable":
		return true
	default:
		return false
	}
}

func sfsqlquerySynchronousMemberType(typeName string) bool {
	switch typeName {
	case "sfsqlquery.SqlStatement", "sfsqlquery.SqlRowIterator", "sfsqlquery.Row":
		return true
	default:
		return false
	}
}

func (vm *VM) constructSfsqlqueryHarnessValue(generated generatedPlatformType, args []Value, namedArgs map[string]Value) (Value, bool, error) {
	ctorArgs := args
	if len(generated.Constructors) != 0 {
		ctor, ok, ambiguous := vm.matchMethodByArgs(generated.Constructors, args)
		if !ok && len(namedArgs) != 0 {
			ctor, ctorArgs, ok, ambiguous = vm.matchGeneratedPlatformConstructorWithNamedArgs(generated, args, namedArgs)
		}
		if ambiguous {
			return Null, true, fmt.Errorf("ambiguous %s constructor with %d argument(s)", generated.Name, len(args))
		}
		if !ok {
			return Null, true, fmt.Errorf("%s constructor expects %s", generated.Name, generatedPlatformConstructorSummary(generated.Constructors))
		}
		object := vm.newGeneratedPlatformObject(generated)
		bindPassiveConstructorArgs(&object, ctor, ctorArgs)
		if err := vm.bindGeneratedPlatformNamedFields(&object, namedArgs); err != nil {
			return Null, true, err
		}
		vm.initializeSfsqlqueryHarnessObject(&object, ctorArgs)
		return object, true, nil
	}
	if len(args) != 0 {
		return Null, true, fmt.Errorf("%s constructor expects 0 arguments", generated.Name)
	}
	object := vm.newGeneratedPlatformObject(generated)
	if err := vm.bindGeneratedPlatformNamedFields(&object, namedArgs); err != nil {
		return Null, true, err
	}
	vm.initializeSfsqlqueryHarnessObject(&object, nil)
	return object, true, nil
}

func cartExtensionMockBackedRuntimeType(typeName string) bool {
	switch typeName {
	case "CartExtension.AbstractCartCalculator", "CartExtension.CartCalculate", "CartExtension.InventoryCartCalculator",
		"CartExtension.PricingCartCalculator", "CartExtension.PromotionsCartCalculator", "CartExtension.ShippingCartCalculator",
		"CartExtension.TaxCartCalculator", "CartExtension.SplitShipmentService":
		return true
	default:
		return false
	}
}

func (vm *VM) constructCartExtensionMockBackedValue(generated generatedPlatformType, args []Value, namedArgs map[string]Value) (Value, bool, error) {
	ctorArgs := args
	if len(generated.Constructors) != 0 {
		ctor, ok, ambiguous := vm.matchMethodByArgs(generated.Constructors, args)
		if !ok && len(namedArgs) != 0 {
			ctor, ctorArgs, ok, ambiguous = vm.matchGeneratedPlatformConstructorWithNamedArgs(generated, args, namedArgs)
		}
		if ambiguous {
			return Null, true, fmt.Errorf("ambiguous %s constructor with %d argument(s)", generated.Name, len(args))
		}
		if !ok {
			return Null, true, fmt.Errorf("%s constructor expects %s", generated.Name, generatedPlatformConstructorSummary(generated.Constructors))
		}
		object := vm.newGeneratedPlatformObject(generated)
		bindPassiveConstructorArgs(&object, ctor, ctorArgs)
		if err := vm.bindGeneratedPlatformNamedFields(&object, namedArgs); err != nil {
			return Null, true, err
		}
		return object, true, nil
	}
	if len(args) != 0 {
		return Null, true, fmt.Errorf("%s constructor expects 0 arguments", generated.Name)
	}
	object := vm.newGeneratedPlatformObject(generated)
	if err := vm.bindGeneratedPlatformNamedFields(&object, namedArgs); err != nil {
		return Null, true, err
	}
	return object, true, nil
}

func (vm *VM) initializeSfsqlqueryHarnessObject(object *Value, args []Value) {
	if object == nil || object.Kind != ValueObject {
		return
	}
	switch object.Type {
	case "sfsqlquery.SqlRowIterator":
		rows := typedList("List<ConnectApi.QuerySqlRow>")
		rows.SetList(append(rows.Coll.GetList(), cloneValueSlice(vm.sfsqlqueryRows)...))
		metadata := typedList("List<ConnectApi.QuerySqlMetadataItem>")
		metadata.SetList(append(metadata.Coll.GetList(), cloneValueSlice(vm.sfsqlqueryMetadata)...))
		object.Fields["rows"] = rows
		object.Fields["metadata"] = metadata
		object.Fields["index"] = Int(0)
		if len(args) > 0 && args[0].Kind == ValueObject {
			if _, queryID, ok := objectFieldValue(args[0], "queryId"); ok {
				object.Fields["queryId"] = queryID
			}
		}
	case "sfsqlquery.SqlQueueable":
		if len(args) > 0 {
			object.Fields["input"] = args[0]
			object.Fields["queryId"] = sfsqlqueryQueryID(args[0])
		}
		object.Fields["rows"] = typedList("List<sfsqlquery.Row>")
		object.Fields["metadata"] = typedList("List<ConnectApi.QuerySqlMetadataItem>")
		object.Fields["columnNames"] = typedList("List<String>")
	}
}

func cloneValueSlice(values []Value) []Value {
	out := make([]Value, 0, len(values))
	for _, value := range values {
		out = append(out, cloneValue(value))
	}
	return out
}

func (vm *VM) newSfsqlqueryQueryHandle(args []Value) (Value, error) {
	if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueString {
		return Null, fmt.Errorf("sfsqlquery.QueryHandle.create expects String queryId and String dataspace")
	}
	handle := Object("sfsqlquery.QueryHandle")
	handle.Fields["queryId"] = args[0]
	handle.Fields["dataspace"] = args[1]
	return handle, nil
}

func (vm *VM) newSfsqlquerySqlStatement(args []Value) (Value, error) {
	if len(args) != 2 || args[1].Kind != ValueString {
		return Null, fmt.Errorf("sfsqlquery.SqlStatement.create expects query input and String dataspace")
	}
	statement := Object("sfsqlquery.SqlStatement")
	if args[0].Kind == ValueString {
		statement.Fields["sql"] = args[0]
	} else {
		statement.Fields["query"] = args[0]
	}
	statement.Fields["dataspace"] = args[1]
	return statement, nil
}

func sfsqlqueryQueryID(input Value) Value {
	if input.Kind != ValueObject {
		return String("")
	}
	if _, queryID, ok := objectFieldValue(input, "queryId"); ok {
		return queryID
	}
	return String("")
}

func (vm *VM) callSfsqlqueryHarnessMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch receiver.Type {
	case "sfsqlquery.QueryHandle":
		return callSfsqlqueryQueryHandleMember(receiver, method, args)
	case "sfsqlquery.SqlStatement":
		return vm.callSfsqlquerySqlStatementMember(receiver, method, args)
	case "sfsqlquery.SqlRowIterator":
		return callSfsqlquerySqlRowIteratorMember(receiver, method, args)
	case "sfsqlquery.Row":
		if strings.EqualFold(method, "getObject") {
			value, err := sfsqlqueryRowObject(receiver, args)
			return value, receiver, false, true, err
		}
		return Null, receiver, false, false, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callSfsqlqueryQueryHandleMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch strings.ToLower(method) {
	case "withoffset":
		if len(args) != 1 || args[0].Kind != ValueInt {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.QueryHandle.withOffset expects Long")
		}
		receiver.Fields["offset"] = args[0]
		return receiver, receiver, true, true, nil
	case "withworkloadname":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.QueryHandle.withWorkloadName expects String")
		}
		receiver.Fields["workloadName"] = args[0]
		return receiver, receiver, true, true, nil
	case "tostring":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.QueryHandle.toString expects 0 arguments")
		}
		if _, queryID, ok := objectFieldValue(receiver, "queryId"); ok {
			return String(queryID.String()), receiver, false, true, nil
		}
		return String(""), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func (vm *VM) callSfsqlquerySqlStatementMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch strings.ToLower(method) {
	case "withworkloadname":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlStatement.withWorkloadName expects String")
		}
		receiver.Fields["workloadName"] = args[0]
		return receiver, receiver, true, true, nil
	case "execute":
		// Column metadata also identifies a configured page with zero rows.
		if len(args) != 0 || vm.testContext == nil || (len(vm.sfsqlqueryRows) == 0 && len(vm.sfsqlqueryMetadata) == 0) {
			return Null, receiver, false, true, unsupportedCallError("sfsqlquery.SqlStatement.execute local SQL service")
		}
		generated, ok := lookupGeneratedPlatformType("sfsqlquery.sqlrowiterator")
		if !ok {
			return Null, receiver, false, true, unsupportedCallError("sfsqlquery.SqlStatement.execute local SQL service")
		}
		value, _, err := vm.constructSfsqlqueryHarnessValue(generated, []Value{receiver}, nil)
		return value, receiver, false, true, err
	case "tostring":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlStatement.toString expects 0 arguments")
		}
		if _, sql, ok := objectFieldValue(receiver, "sql"); ok {
			return String(sql.String()), receiver, false, true, nil
		}
		return String(""), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callSfsqlquerySqlRowIteratorMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch strings.ToLower(method) {
	case "cancel":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.cancel expects 0 arguments")
		}
		receiver.Fields["cancelled"] = Bool(true)
		return Null, receiver, true, true, nil
	case "getcolumnnames":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.getColumnNames expects 0 arguments")
		}
		return sfsqlqueryColumnNames(receiver), receiver, false, true, nil
	case "getmetadata":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.getMetadata expects 0 arguments")
		}
		if _, metadata, ok := objectFieldValue(receiver, "metadata"); ok && metadata.Kind == ValueList {
			return cloneValue(metadata), receiver, false, true, nil
		}
		return typedList("List<ConnectApi.QuerySqlMetadataItem>"), receiver, false, true, nil
	case "getqueryid":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.getQueryId expects 0 arguments")
		}
		if _, queryID, ok := objectFieldValue(receiver, "queryId"); ok {
			return queryID, receiver, false, true, nil
		}
		return String(""), receiver, false, true, nil
	case "hasnext":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.hasNext expects 0 arguments")
		}
		return Bool(sfsqlqueryIteratorHasNext(receiver)), receiver, false, true, nil
	case "iterator":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.iterator expects 0 arguments")
		}
		return receiver, receiver, false, true, nil
	case "next":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.next expects 0 arguments")
		}
		if !sfsqlqueryIteratorHasNext(receiver) {
			return Null, receiver, false, true, unsupportedCallError("sfsqlquery.SqlRowIterator.next on exhausted mock rows")
		}
		_, rows, _ := objectFieldValue(receiver, "rows")
		_, indexValue, _ := objectFieldValue(receiver, "index")
		index := int(indexValue.Int)
		row := Object("sfsqlquery.Row")
		row.Fields["rawRow"] = cloneValue(rows.Coll.GetList()[index])
		if _, metadata, ok := objectFieldValue(receiver, "metadata"); ok {
			row.Fields["metadata"] = cloneValue(metadata)
		}
		receiver.Fields["index"] = Int(int64(index + 1))
		return row, receiver, true, true, nil
	case "tostring":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("sfsqlquery.SqlRowIterator.toString expects 0 arguments")
		}
		if _, queryID, ok := objectFieldValue(receiver, "queryId"); ok && queryID.Kind == ValueString {
			return String(queryID.Text), receiver, false, true, nil
		}
		return String(""), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func sfsqlqueryIteratorHasNext(receiver Value) bool {
	if _, cancelled, ok := objectFieldValue(receiver, "cancelled"); ok && cancelled.Kind == ValueBool && cancelled.Bool {
		return false
	}
	_, rows, ok := objectFieldValue(receiver, "rows")
	if !ok || rows.Kind != ValueList {
		return false
	}
	_, index, ok := objectFieldValue(receiver, "index")
	if !ok || index.Kind != ValueInt {
		return len(rows.Coll.GetList()) > 0
	}
	return int(index.Int) < len(rows.Coll.GetList())
}

func sfsqlqueryColumnNames(receiver Value) Value {
	out := typedList("List<String>")
	_, metadata, ok := objectFieldValue(receiver, "metadata")
	if !ok || metadata.Kind != ValueList {
		return out
	}
	for _, item := range metadata.Coll.GetList() {
		if item.Kind != ValueObject {
			continue
		}
		if _, name, ok := objectFieldValue(item, "name"); ok {
			out.SetList(append(out.Coll.GetList(), String(name.String())))
		}
	}
	return out
}

func sfsqlqueryRowObject(receiver Value, args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("sfsqlquery.Row.getObject expects a column name or index")
	}

	column := args[0]
	var index int64
	switch column.Kind {
	case ValueInt:
		index = column.Int
	case ValueString:
		_, metadata, _ := objectFieldValue(receiver, "metadata")
		index = -1
		for position, item := range metadata.Coll.GetList() {
			if _, name, ok := objectFieldValue(item, "name"); !ok || name.Kind != ValueString || name.Text != column.Text {
				continue
			}
			if index >= 0 {
				return Null, newExceptionError("System.IllegalArgumentException", "Duplicate column name: "+column.Text)
			}
			index = int64(position)
		}
		if index < 0 {
			return Null, newExceptionError("System.IllegalArgumentException", "Unknown column: "+column.Text)
		}
	default:
		return Null, newExceptionError("System.IllegalArgumentException", "Expected a column name or index")
	}

	_, raw, _ := objectFieldValue(receiver, "rawRow")
	_, cells, _ := objectFieldValue(raw, "row")
	if index < 0 || index >= int64(len(cells.Coll.GetList())) {
		return Null, newExceptionError("System.IllegalArgumentException", fmt.Sprintf("Column index out of bounds: %d", index))
	}
	return cells.Coll.GetList()[index], nil
}

func (vm *VM) callGeneratedOptionalWrapperMember(receiver Value, method string, args []Value) (Value, bool, error) {
	if receiver.Kind != ValueObject || !vm.generatedOptionalWrapperType(receiver.Type) {
		return Null, false, nil
	}
	// The optional objects returned in buyer action details require isPresent
	// on the same reference before get. A check also unlocks an empty value.
	switch strings.ToLower(method) {
	case "ispresent":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s.isPresent expects 0 arguments", receiver.Type)
		}
		if receiver.optionalChecked != nil {
			*receiver.optionalChecked = true
		}
		present, ok := receiver.Fields["__optional_present"]
		return Bool(ok && present.Kind == ValueBool && present.Bool), true, nil
	case "get":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s.get expects 0 arguments", receiver.Type)
		}
		if receiver.optionalChecked != nil {
			if !*receiver.optionalChecked {
				return Null, true, newExceptionError("CartExtension.OptionalNotCheckedException", "Script-thrown exception")
			}
			if value, ok := receiver.Fields["__optional_value"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		}
		present, ok := receiver.Fields["__optional_present"]
		if !ok || present.Kind != ValueBool || !present.Bool {
			return Null, true, unsupportedCallError(receiver.Type + ".get on empty optional wrapper")
		}
		if value, ok := receiver.Fields["__optional_value"]; ok {
			return value, true, nil
		}
		return Null, true, nil
	default:
		return Null, false, nil
	}
}

func (vm *VM) generatedOptionalWrapperType(typeName string) bool {
	if !strings.HasPrefix(typeName, "CartExtension.Optional") || strings.EqualFold(typeName, "CartExtension.OptionalNotCheckedException") {
		return false
	}
	return true
}

func (vm *VM) generatedPlatformInstanceDefault(receiverName string, receiver Value, methodName string, args []Value, result *Result) (Value, bool) {
	for _, receiverType := range vm.generatedPlatformReceiverTypes(receiverName, receiver) {
		if waveEnumLikeRuntimeType(receiverType) && strings.EqualFold(methodName, "ordinal") {
			if len(args) != 0 {
				return Null, false
			}
			return Int(0), true
		}
		if !vm.generatedPlatformMethodFallbackType(receiverType) && !strings.EqualFold(receiverType, "ApexPages.IdeaStandardSetController") {
			continue
		}
		method, ok := vm.generatedPlatformMethodForArgs(receiverType, methodName, args, false)
		if !ok {
			continue
		}
		if method.ClassName == "" {
			method.ClassName = slackTestHarnessRuntimeType(receiverType)
		}
		if value, handled := vm.generatedSlackTestHarnessDefaultReturn(method, receiver, args); handled {
			return value, true
		}
		if !vm.generatedPlatformMethodAllowsDefault(method) {
			continue
		}
		if strings.EqualFold(method.ClassName, "commercepayments.ClientSidePaymentAdapter") &&
			strings.EqualFold(apexMethodMemberName(method.Name), "processClientRequest") {
			continue
		}
		if strings.EqualFold(receiverType, "Invocable.Action") {
			if value, handled := vm.callInvocableActionMember(receiver, methodName, args, result); handled {
				return value, true
			}
		}
		if strings.EqualFold(receiverType, "ConnectApi.Communities") || strings.EqualFold(receiverType, "System.ConnectApi.Communities") {
			switch strings.ToLower(methodName) {
			case "getcommunity":
				value, err := vm.connectAPICommunity(args)
				return value, err == nil
			case "getcommunities":
				value, err := vm.connectAPICommunities(args)
				return value, err == nil
			}
		}
		return vm.generatedPlatformMethodDefaultReturn(method, receiver, args), true
	}
	return Null, false
}

func (vm *VM) callInvocableActionMember(receiver Value, methodName string, args []Value, executionResult *Result) (Value, bool) {
	switch {
	case strings.EqualFold(methodName, "addInvocation"):
		if len(args) != 0 {
			return Null, false
		}
		invocations := invocableActionInvocations(receiver)
		invocations.SetList(append(invocations.Coll.GetList(), typedMap("Map<String,Object>")))
		receiver.Fields["invocations"] = invocations
		return receiver, true
	case strings.EqualFold(methodName, "clearInvocations"):
		if len(args) != 0 {
			return Null, false
		}
		receiver.Fields["invocations"] = typedList("List<Map<String,Object>>")
		return receiver, true
	case strings.EqualFold(methodName, "setInvocationParameter"):
		if len(args) != 2 || args[0].Kind != ValueString {
			return Null, false
		}
		invocations := invocableActionInvocations(receiver)
		if len(invocations.Coll.GetList()) == 0 {
			invocations.SetList(append(invocations.Coll.GetList(), typedMap("Map<String,Object>")))
		}
		current := invocations.Coll.GetList()[len(invocations.Coll.GetList())-1]
		if current.Kind != ValueMap {
			current = typedMap("Map<String,Object>")
		}
		key := String(args[0].Text)
		encoded := mapKey(key)
		_, hadKey := current.Coll.GetMap()[encoded]
		current.Coll.GetMap()[encoded] = args[1]
		current.Coll.GetMapKeys()[encoded] = key
		if !hadKey {
			current.AddMapOrder(encoded)
		}
		vm.setListElement(invocations, len(invocations.Coll.GetList())-1, current)
		receiver.Fields["invocations"] = invocations
		return receiver, true
	case strings.EqualFold(methodName, "setInvocations"):
		if len(args) != 1 || args[0].Kind != ValueList {
			return Null, false
		}
		receiver.Fields["invocations"] = args[0]
		return receiver, true
	case strings.EqualFold(methodName, "getDescribe"):
		if len(args) != 0 {
			return Null, false
		}
		return invocableActionDescribeResults(receiver), true
	case strings.EqualFold(methodName, "getName"):
		if len(args) != 0 {
			return Null, false
		}
		// A standard action has a type and no name; a custom action has a name.
		// NATIVE Invocable.Action getName and getVersion apex_release_gates/org.tsv IaProbe66/IA1 anonymous 66.0 67.0
		if standard, ok := receiver.Fields["standard"]; ok && standard.Kind == ValueBool && standard.Bool {
			return typedNull("String"), true
		}
		return String(invocableActionDisplayName(receiver)), true
	case strings.EqualFold(methodName, "getNamespace"):
		if len(args) != 0 {
			return Null, false
		}
		return String(invocableActionStringField(receiver, "namespace")), true
	case strings.EqualFold(methodName, "getType"):
		if len(args) != 0 {
			return Null, false
		}
		return receiver.Fields["type"], true
	case strings.EqualFold(methodName, "getVersion"):
		if len(args) != 0 {
			return Null, false
		}
		if value, ok := receiver.Fields["version"]; !ok || value.Kind != ValueString {
			return typedNull("String"), true
		}
		return String(invocableActionStringField(receiver, "version")), true
	case strings.EqualFold(methodName, "isStandard"):
		if len(args) != 0 {
			return Null, false
		}
		if value, ok := receiver.Fields["standard"]; ok && value.Kind == ValueBool {
			return value, true
		}
		return Bool(false), true
	case strings.EqualFold(methodName, "invoke"):
		if len(args) != 0 {
			return Null, false
		}
		invocations := invocableActionInvocations(receiver)
		if len(invocations.Coll.GetList()) == 0 {
			invocations = List(typedMap("Map<String,Object>"))
			receiver.Fields["invocations"] = invocations
		}
		results := typedList("List<Invocable.Action.Result>")
		given := make([]Value, len(invocations.Coll.GetList()))
		for i, invocation := range invocations.Coll.GetList() {
			if given[i] = invocation; invocation.Kind != ValueMap {
				given[i] = typedMap("Map<String,Object>")
			}
		}
		// One call of an Apex method takes all invocations.
		var answers []invocationAnswer
		switch strings.ToLower(invocableActionType(receiver)) {
		case "flow", "quickaction", "chatterpost":
		default:
			answers = vm.invokeCustomApexAction(receiver, given, executionResult)
		}
		for i, invocation := range given {
			result := Object("Invocable.Action.Result")
			result.Fields["action"] = receiver
			result.Fields["errors"] = typedList("List<Invocable.Action.Error>")
			result.Fields["invocationParameters"] = invocation
			outputs := typedMap("Map<String,Object>")
			success := true
			var err error
			if answers != nil {
				outputs, success, err = answers[i].outputs, answers[i].err == nil, answers[i].err
			} else if !strings.EqualFold(invocableActionType(receiver), "chatterPost") {
				outputs, success, err = vm.invokeHostedAction(receiver, invocation, executionResult)
			} else {
				success = false
				err = unsupportedCallError("Invocable.Action.invoke hosted standard action " + invocableActionType(receiver))
			}
			result.Fields["outputParameters"] = outputs
			result.Fields["success"] = Bool(success)
			if err != nil {
				if _, flowFault := err.(*invocableFlowActionFault); !flowFault {
					result.Fields["outputParameters"] = Null
				}
				result.Fields["errors"] = invocableActionErrors(err)
				if _, missing := err.(*invocableMissingActionError); missing {
					result.Fields["errors"].Coll.GetList()[0].Fields["code"] = String("MISSING_RECORD")
				}
			}
			results.SetList(append(results.Coll.GetList(), result))
		}
		return results, true
	default:
		return Null, false
	}
}

// invokeHostedAction runs one invocation of a flow or of a quick action.
func (vm *VM) invokeHostedAction(action Value, invocation Value, result *Result) (Value, bool, error) {
	name := invocableActionDisplayName(action)
	if strings.EqualFold(invocableActionType(action), "flow") {
		return vm.invokeInvocableFlowAction(action, invocation, result)
	}
	if _, found := vm.quickActionByName(name); !found {
		return Null, false, &invocableMissingActionError{name: name}
	}
	return Null, false, unsupportedCallError("Invocable.Action.invoke hosted QuickAction action " + name)
}

// invocationAnswer is what one invocation of an Invocable.Action gets.
type invocationAnswer struct {
	outputs Value
	err     error
}

// invocableActionThrow is an exception of the method, with the text that a flow
// gives it too.
type invocableActionThrow struct {
	error
	detail string
}

func (e *invocableActionThrow) Error() string { return e.detail }
func (e *invocableActionThrow) Unwrap() error { return e.error }

// invokeCustomApexAction adapts the named parameters of every invocation to the
// record, scalar or request wrapper expected by a local @InvocableMethod, calls the
// method once with the list of them, in their order, and exposes the returned values
// as the output parameter map of the invocation at the same place.
//
// NATIVE flow_action_inputs/org.tsv FcInvoke c60 to c66 istest 62.0: an exception and a
// number that does not fit fail every invocation. A refused input fails its own, and
// the method is called for the others twice, as in a partial save.
func (vm *VM) invokeCustomApexAction(action Value, invocations []Value, result *Result) []invocationAnswer {
	answers := make([]invocationAnswer, len(invocations))
	every := func(outputs Value, err error) []invocationAnswer {
		for i := range answers {
			answers[i] = invocationAnswer{outputs, err}
		}
		return answers
	}
	name := invocableActionDisplayName(action)
	namespace := invocableActionStringField(action, "namespace")
	className := name
	if namespace != "" {
		className = namespace + "." + name
	}
	method, ok, err := vm.resolveFlowInvocableMethod(storage.FlowAction{
		Name:       name,
		ActionType: invocableActionType(action),
		ActionName: name,
		ClassName:  className,
	})
	if err != nil {
		return every(typedMap("Map<String,Object>"), err)
	}
	if !ok || len(method.Params) != 1 {
		return every(Null, &invocableMissingActionError{name: name})
	}
	elementType, ok := collectionElementType(method.Params[0].Type)
	if !ok {
		return every(typedMap("Map<String,Object>"), fmt.Errorf("custom Apex action %s parameter is not a list", name))
	}
	if result == nil {
		result = &Result{}
	}
	build := func(invocation Value) (Value, error) {
		var err error
		request := Object(elementType)
		requestType := vm.qualifyFlowActionElementType(method, elementType)
		if _, record := vm.invocableRecordInputType(requestType); !record && vm.flowActionPlainType(requestType) {
			request = typedNull(elementType)
			if invocation.Kind == ValueMap {
				for _, key := range invocation.Coll.GetMapOrder() {
					parameter := invocation.Coll.GetMapKeys()[key]
					if parameter.Kind != ValueString || !strings.EqualFold(parameter.Text, method.Params[0].Name) {
						return Null, unknownActionParameter(name, parameter.String())
					}
					if request, err = vm.invocableActionInput(elementType, invocation.Coll.GetMap()[key], name, "Parameter "+method.Params[0].Name, false); err != nil {
						return Null, err
					}
				}
			}
		} else {
			if class, ok := vm.lookupClass(requestType); ok && !class.PlatformType {
				// The action constructs each request before applying named inputs.
				// Omitted fields keep their initialized values, including null.
				request, err = vm.constructValueWithLiteral(requestType, nil, nil, result, false)
				if err != nil {
					return Null, err
				}
			}
			for _, encoded := range invocation.Coll.GetMapOrder() {
				keyValue, found := invocation.Coll.GetMapKeys()[encoded]
				if !found || keyValue.Kind != ValueString {
					continue
				}
				value := invocation.Coll.GetMap()[encoded]
				if len(invocation.Coll.GetMap()) == 1 {
					if recordInput, ok := vm.invocableRecordInput(elementType, method.Params[0].Name, keyValue.Text, value); ok {
						request = recordInput
						break
					}
					if value.Kind == ValueList && keyValue.Text == method.Params[0].Name {
						if _, record := vm.invocableRecordInputType(elementType); record {
							return Null, fmt.Errorf("Unable to convert value of type %s to Apex type %s for Apex action %s Parameter %s",
								runtimeValueTypeName(value), elementType, name, keyValue.Text)
						}
					}
				}
				value, err = vm.invocableRequestRecordListInput(requestType, keyValue.Text, value)
				if err != nil {
					return Null, err
				}
				if field, _, declared := vm.lookupField(requestType, keyValue.Text); declared {
					if value, err = vm.invocableActionInput(field.Type, value, name, "Variable "+field.Name, true); err != nil {
						return Null, err
					}
				} else if class, found := vm.lookupClass(requestType); found && flowActionDeclaresInputs(class) && vm.newRefusals() {
					return Null, unknownActionVariable(name, keyValue.Text)
				}
				vm.setObjectFieldValue(&request, keyValue.Text, value)
			}
		}
		return request, nil
	}
	input := typedList(method.Params[0].Type)
	var good []int
	for i, invocation := range invocations {
		request, err := build(invocation)
		var number *dml.FlowActionInputError
		if errors.As(err, &number) {
			return every(Null, err)
		}
		if err != nil {
			answers[i] = invocationAnswer{Null, err}
			continue
		}
		input.SetList(append(input.Coll.GetList(), request))
		good = append(good, i)
	}
	if len(good) == 0 {
		return answers
	}
	if len(good) < len(invocations) {
		// The first call is taken back with its writes. It gets a copy of the requests,
		// so that the second reads them as they were, and their constructors run once.
		point := vm.beginDMLRollbackPoint(true, false)
		_, err := vm.callMethod(method, []Value{cloneValueDetachedPreserveRefs(input)}, result)
		// NATIVE flow_action_answers/org.tsv 11.badId2: Limits count only the second
		// call. No row has the limits after a first call that throws.
		restore := vm.restoreSaveAttempt
		if err != nil {
			restore = vm.restoreDMLRollbackPoint
		}
		if rollbackErr := restore(point); err == nil {
			err = rollbackErr
		}
		vm.finishDMLRollbackPoint(point)
		if err != nil {
			for _, i := range good {
				answers[i] = invocationAnswer{typedMap("Map<String,Object>"), vm.invocableActionThrown(err)}
			}
			return answers
		}
	}
	// NATIVE flow_action_answers/org.tsv 12.boom_afterOwnInsert, 12.anon_boom2.
	// Only the method's writes are provisional. The caller keeps earlier DML.
	point := vm.beginDMLRollbackPoint(true, false)
	output, err := vm.callMethod(method, []Value{input}, result)
	if err != nil {
		if rollbackErr := vm.restoreDMLRollbackPoint(point); rollbackErr != nil {
			err = rollbackErr
		}
	}
	vm.finishDMLRollbackPoint(point)
	for place, i := range good {
		if err != nil {
			answers[i] = invocationAnswer{typedMap("Map<String,Object>"), vm.invocableActionThrown(err)}
			continue
		}
		answers[i].outputs = invocableActionOutputs(method, output, place)
	}
	return answers
}

// invocableActionThrown gives an exception of the method its code and text.
func (vm *VM) invocableActionThrown(err error) error {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		if detail := vm.flowApexFaultDetail(runtimeError(thrown.value, thrown.stack)); detail != "" {
			return &invocableActionThrow{err, detail}
		}
	}
	return err
}

// NATIVE flow_action_answers/org.tsv 9.AqOut and 9.AqOutW. An absent
// position has no map. A present null has the output key, even for wrappers.
func invocableActionOutputs(method Method, output Value, place int) Value {
	if output.Kind != ValueList || place >= len(output.Coll.GetList()) {
		return Null
	}
	item := output.Coll.GetList()[place]
	outputs := typedMap("Map<String,Object>")
	put := func(field string, value Value) {
		key := String(field)
		encoded := mapKey(key)
		outputs.Coll.GetMap()[encoded] = value
		outputs.Coll.GetMapKeys()[encoded] = key
		outputs.AddMapOrder(encoded)
	}
	if element, ok := collectionElementType(method.ReturnType); item.Kind == ValueNull || ok && invocablePrimitiveElement(element) {
		put("output", item)
	} else if item.Kind == ValueObject {
		for field, value := range item.Fields {
			if !strings.HasPrefix(field, "__") {
				put(field, value)
			}
		}
	}
	return outputs
}

func invocableActionErrors(err error) Value {
	errors := typedList("List<Invocable.Action.Error>")
	errorValue := Object("Invocable.Action.Error")
	errorValue.Fields["message"] = String(err.Error())
	switch fault := err.(type) {
	case *invocableFlowActionFault:
		errorValue.Fields["code"] = String(fault.code)
	case *invocableFlowActionParameterError:
		errorValue.Fields["code"] = String("UNKNOWN_EXCEPTION")
	case *dml.FlowActionRefusal:
		errorValue.Fields["code"] = String(fault.Code)
	case *invocableActionThrow:
		errorValue.Fields["code"] = String("APEX_FAILED")
	case *dml.FlowActionInputError:
		errorValue.Fields["code"] = String("UNKNOWN_EXCEPTION")
		errorValue.Fields["message"] = String("An error occurred. Try again, or contact Salesforce Customer Support and provide this error ID: 0-0 (0)")
	}
	errors.SetList(append(errors.Coll.GetList(), errorValue))
	return errors
}

func newInvocableAction(methodName string, args []Value) (Value, bool) {
	if !strings.EqualFold(methodName, "createCustomAction") && !strings.EqualFold(methodName, "createStandardAction") {
		return Null, false
	}
	action := Object("Invocable.Action")
	action.Fields["apiVersion"] = Null
	action.Fields["namespace"] = Null
	action.Fields["version"] = Null
	action.Fields["invokeFromLightningComponent"] = Bool(false)
	action.Fields["invocations"] = typedList("List<Map<String,Object>>")
	action.Fields["name"] = Null
	if len(args) > 0 {
		action.Fields["type"] = args[0]
	}
	if strings.EqualFold(methodName, "createCustomAction") {
		switch len(args) {
		case 2:
			action.Fields["name"] = args[1]
		case 3, 4:
			action.Fields["namespace"] = args[1]
			action.Fields["name"] = args[2]
			if len(args) == 4 {
				action.Fields["version"] = args[3]
			}
		}
		action.Fields["standard"] = Bool(false)
		return action, true
	}
	if len(args) > 1 {
		action.Fields["version"] = args[1]
	}
	action.Fields["standard"] = Bool(true)
	return action, true
}

func invocableActionInvocations(action Value) Value {
	if invocations, ok := action.Fields["invocations"]; ok && invocations.Kind == ValueList {
		return invocations
	}
	return typedList("List<Map<String,Object>>")
}

func callInvocableActionResultMember(receiver Value, methodName string, args []Value) (Value, bool) {
	switch {
	case strings.EqualFold(methodName, "clone"):
		if len(args) != 0 {
			return Null, false
		}
		cloned := cloneValue(receiver)
		cloned.Ref = newValueRef()
		return cloned, true
	case strings.EqualFold(methodName, "getAction"):
		if len(args) != 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, "action"); ok {
			return value, true
		}
		return Null, true
	case strings.EqualFold(methodName, "getErrors"):
		if len(args) != 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, "errors"); ok {
			return value, true
		}
		return typedList("List<Invocable.Action.Error>"), true
	case strings.EqualFold(methodName, "getInvocationParameters"):
		if len(args) != 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, "invocationParameters"); ok {
			return value, true
		}
		return typedMap("Map<String,Object>"), true
	case strings.EqualFold(methodName, "getOutputParameters"):
		if len(args) != 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, "outputParameters"); ok {
			return value, true
		}
		return typedMap("Map<String,Object>"), true
	case strings.EqualFold(methodName, "isSuccess"):
		if len(args) != 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, "success"); ok {
			return value, true
		}
		return Bool(false), true
	default:
		return Null, false
	}
}

func invocableActionDescribeResults(action Value) Value {
	name := invocableActionDisplayName(action)
	describe := Object("Invocable.Action.DescribeResult")
	describe.Fields["action"] = action
	describe.Fields["allowsTransactionControl"] = Bool(false)
	describe.Fields["capabilityTypes"] = typedList("List<String>")
	describe.Fields["category"] = String("")
	describe.Fields["configurationEditor"] = String("")
	describe.Fields["description"] = String("")
	describe.Fields["genericTypes"] = typedList("List<Invocable.Action.GenericType>")
	describe.Fields["hasCallout"] = Bool(false)
	describe.Fields["hasSystemGeneratedOutput"] = Bool(false)
	describe.Fields["iconId"] = String("")
	describe.Fields["iconName"] = String("")
	describe.Fields["inputs"] = invocableActionInputParameters(action)
	describe.Fields["label"] = String(name)
	describe.Fields["methodDescription"] = String("")
	describe.Fields["methodLabel"] = String(name)
	describe.Fields["methodName"] = String(name)
	describe.Fields["name"] = String(name)
	describe.Fields["outputs"] = typedList("List<Invocable.Action.OutputParameter>")
	describe.Fields["targetEntityName"] = String("")
	describe.Fields["type"] = String(invocableActionType(action))
	results := typedList("List<Invocable.Action.DescribeResult>")
	results.SetList(append(results.Coll.GetList(), describe))
	return results
}

func invocableActionInputParameters(action Value) Value {
	inputs := typedList("List<Invocable.Action.InputParameter>")
	invocations := invocableActionInvocations(action)
	if len(invocations.Coll.GetList()) == 0 {
		return inputs
	}
	invocation := invocations.Coll.GetList()[0]
	if invocation.Kind != ValueMap {
		return inputs
	}
	for _, encoded := range invocation.Coll.GetMapOrder() {
		key, ok := invocation.Coll.GetMapKeys()[encoded]
		if !ok || key.Kind != ValueString {
			continue
		}
		value := invocation.Coll.GetMap()[encoded]
		valueType := invocableActionParameterType(value)
		input := Object("Invocable.Action.InputParameter")
		input.Fields["additionalAttributes"] = typedList("List<Invocable.Action.AdditionalAttribute>")
		input.Fields["apexClass"] = String("")
		input.Fields["byteLength"] = Int(0)
		input.Fields["configuration"] = Bool(false)
		input.Fields["defaultValue"] = Null
		input.Fields["description"] = String("")
		input.Fields["label"] = key
		input.Fields["maxOccurs"] = Int(1)
		input.Fields["name"] = key
		input.Fields["picklistValues"] = typedList("List<Invocable.Action.PicklistValue>")
		input.Fields["placeholderText"] = String("")
		input.Fields["required"] = Bool(false)
		input.Fields["sObjectType"] = String("")
		input.Fields["setupReferenceType"] = typedList("List<String>")
		input.Fields["toolingType"] = String(valueType)
		input.Fields["type"] = String(valueType)
		inputs.SetList(append(inputs.Coll.GetList(), input))
	}
	return inputs
}

func invocableActionParameterType(value Value) string {
	if value.Type != "" {
		return value.Type
	}
	switch value.Kind {
	case ValueString:
		return "String"
	case ValueBool:
		return "Boolean"
	case ValueInt:
		return "Integer"
	case ValueDecimal:
		return "Double"
	case ValueList:
		return "List<Object>"
	case ValueMap:
		return "Map<String,Object>"
	case ValueObject:
		if value.Type != "" {
			return value.Type
		}
		return "Object"
	default:
		return "Object"
	}
}

func invocableActionDisplayName(action Value) string {
	if value, ok := action.Fields["name"]; ok && value.Kind == ValueString && value.Text != "" {
		return value.Text
	}
	return invocableActionType(action)
}

func invocableActionType(action Value) string {
	if value, ok := action.Fields["type"]; ok && value.Kind == ValueString {
		return value.Text
	}
	return ""
}

func invocableActionStringField(action Value, field string) string {
	if value, ok := action.Fields[field]; ok && value.Kind == ValueString {
		return value.Text
	}
	return ""
}

func (vm *VM) generatedPlatformMethodFallbackType(typeName string) bool {
	if generatedPlatformTopLevelPassiveTypeName(typeName) || commerceLocalHarnessRuntimeType(typeName) || packagedControllerDefaultType(typeName) || vm.generatedOptionalWrapperType(typeName) {
		return true
	}
	return vm.isPassivePlatformDTOType(typeName)
}

func (vm *VM) generatedPlatformMethodAllowsDefault(method Method) bool {
	if slackGeneratedPlatformPassiveDTOTypeName(method.ClassName) {
		return slackGeneratedPlatformPassiveDTOMethod(method)
	}
	return vm.generatedRuntimeDisposition(method, Null) == generatedRuntimePassiveDTO
}

func waveEnumLikeRuntimeType(typeName string) bool {
	return strings.EqualFold(typeName, "wave.NodeType") || strings.EqualFold(typeName, "wave.ProjectionType")
}

func commerceLocalHarnessRuntimeType(typeName string) bool {
	if strings.HasPrefix(typeName, "CommerceDxSampleapp.") {
		return true
	}
	switch typeName {
	case "WebStoreContext",
		"commerce_inventory.CommerceInventoryService",
		"commercepayments.ClientSidePaymentAdapter",
		"commerce_ordermanagement.ProductExpandService",
		"CartExtension.CheckoutPlaceOrder":
		return true
	default:
		return false
	}
}

func commerceLocalHarnessRuntimeMethod(className, methodName string) bool {
	name := strings.ToLower(methodName)
	if strings.HasPrefix(className, "CommerceDxSampleapp.") {
		return true
	}
	switch className {
	case "WebStoreContext":
		return name == "getcommercecontext"
	case "commerce_inventory.CommerceInventoryService":
		switch name {
		case "checkinventory", "getinventorylevel", "getreservation":
			return true
		default:
			return false
		}
	case "commercepayments.ClientSidePaymentAdapter":
		switch name {
		case "getclientcomponentname", "getclientconfiguration", "processclientrequest":
			return true
		default:
			return false
		}
	case "commerce_ordermanagement.ProductExpandService":
		return name == "returnreasons"
	case "CartExtension.CheckoutPlaceOrder":
		return name == "validate"
	default:
		return false
	}
}

func generatedPlatformTopLevelPassiveTypeName(typeName string) bool {
	switch {
	case strings.EqualFold(typeName, "Answers"),
		strings.EqualFold(typeName, "AppExchangeTrialTemplate"),
		strings.EqualFold(typeName, "AppExchangeUserPerms"),
		strings.EqualFold(typeName, "licensing.UserLicenseDefinition"),
		strings.EqualFold(typeName, "licensing.PlatformLicenseDefinition"):
		return true
	default:
		return false
	}
}

func packagedControllerDefaultType(typeName string) bool {
	switch typeName {
	case "SF_Archive.ArchiverAccessor",
		"ime_mrm.EventManagementBudgetApi", "ime_mrm.EventManagementManagedEventApi",
		"ime_mrm.EventManagementParticipantApi", "ime_mrm.EventManagementProductApi", "ime_mrm.EventManagementSubjectApi",
		"wavetemplate.Access", "wavetemplate.Answers", "wavetemplate.NetZeroBTE_Modifier",
		"wavetemplate.VcommBusinessChecklistRemoter", "wavetemplate.VcommBusinessConfigurationModifier",
		"wavetemplate.WaveTemplateConfigurationModifier", "wave.Dags", "wave.TrendedDatasetProcessor",
		"applauncher.AppLauncherSetupReordererController", "applauncher.ChangePasswordController",
		"applauncher.ForgotPasswordController", "setup_service_livemessage.MessagingChannelAppleDomainController",
		"setup_service_itsm_teams.EinsteinAgentFinalService", "regrelloapex.LoginFormController",
		"publicsectrsltn.GetAccountsAndContacts", "pref_center.PreferenceCenterApexHandler",
		"aiaccelerator.CustomFeatureExtractor",
		"aiaccelerator.SampleCustomFeatureExtractor", "sfdc_enablement.LearningItemEvaluationHandler",
		"sfdc_enablement.LearningItemSerializeDeserializer", "omnichannel.RouteWorkApexController",
		"mapslite.MapsLiteUtils", "mlplatform.PredictionServiceClient", "industries_clm.OpenInterface":
		return true
	default:
		return false
	}
}

func packagedControllerDefaultMethod(typeName, methodName string) bool {
	name := strings.ToLower(methodName)
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		name = name[dot+1:]
	}
	switch typeName {
	case "SF_Archive.ArchiverAccessor":
		switch {
		case strings.HasPrefix(name, "get"), strings.HasPrefix(name, "globalsearch"), strings.HasPrefix(name, "view"):
			return true
		case strings.HasPrefix(name, "performarchiverglobalsearch"):
			return true
		default:
			return false
		}
	case "ime_mrm.EventManagementBudgetApi", "ime_mrm.EventManagementManagedEventApi",
		"ime_mrm.EventManagementParticipantApi", "ime_mrm.EventManagementProductApi",
		"ime_mrm.EventManagementSubjectApi":
		return name == "call" || name == "invokemethod" || strings.HasPrefix(name, "get")
	case "wavetemplate.Access":
		return strings.HasPrefix(name, "check") || strings.HasPrefix(name, "get") || strings.Contains(name, "hasaccess")
	case "wavetemplate.Answers":
		return name == "get" || name == "put"
	case "wavetemplate.NetZeroBTE_Modifier", "wavetemplate.VcommBusinessChecklistRemoter",
		"wavetemplate.VcommBusinessConfigurationModifier", "wavetemplate.WaveTemplateConfigurationModifier":
		return true
	case "wave.Dags":
		return name == "getdags"
	case "wave.TrendedDatasetProcessor":
		return name == "getdescription" || name == "getlabel"
	case "applauncher.AppLauncherSetupReordererController":
		return name == "getmodel" || name == "saveorder"
	case "applauncher.ChangePasswordController":
		return name == "getpasswordpolicystatement"
	case "applauncher.ForgotPasswordController":
		return name == "setexperienceid"
	case "setup_service_livemessage.MessagingChannelAppleDomainController":
		return name == "getapplepaydomain"
	case "setup_service_itsm_teams.EinsteinAgentFinalService":
		return name == "einsteinsendmessage"
	case "regrelloapex.LoginFormController":
		return name == "getforgotpasswordurl" || name == "logingetpagerefurl"
	case "publicsectrsltn.GetAccountsAndContacts":
		return name == "invokemethod"
	case "pref_center.PreferenceCenterApexHandler":
		return name == "load" || name == "submit"
	case "aiaccelerator.CustomFeatureExtractor", "aiaccelerator.SampleCustomFeatureExtractor":
		return name == "extractfeatures"
	case "sfdc_enablement.LearningItemEvaluationHandler":
		return name == "evaluate"
	case "sfdc_enablement.LearningItemSerializeDeserializer":
		return name == "deserialize" || name == "serialize"
	case "omnichannel.RouteWorkApexController":
		return name == "isenabledskillbasedrouting" || name == "search"
	case "mapslite.MapsLiteUtils":
		return name == "accesscheck" || name == "userhasmaps"
	case "mlplatform.PredictionServiceClient":
		return name == "predictions"
	case "YubiAuthForAloha":
		return name == "validateyubikeylogin"
	case "industries_clm.OpenInterface":
		return name == "invokemethod"
	default:
		return false
	}
}

func (vm *VM) callPackagedControllerStatic(callee string, args []Value) (Value, bool, error) {
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok {
		return Null, false, nil
	}
	if packagedControllerUnsupportedMethod(className, methodName) {
		return Null, true, unsupportedCallError(callee)
	}
	if strings.EqualFold(className, "mapslite.MapsLiteUtils") && strings.EqualFold(methodName, "falconGeocodeRecords") {
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, true, fmt.Errorf("%s expects 1 String argument", callee)
		}
		return Null, true, unsupportedCallError(callee + " local maps geocode service flow")
	}
	if !packagedControllerDefaultMethod(className, methodName) {
		return Null, false, nil
	}
	method, ok := vm.generatedPlatformMethodForArgs(className, methodName, args, true)
	if !ok {
		return Null, false, nil
	}
	if strings.EqualFold(vm.resolveTypeNameInClass(method.ClassName, method.ReturnType), "String") {
		return String(""), true, nil
	}
	return vm.generatedPlatformMethodDefaultReturn(method, Null, args), true, nil
}

func (vm *VM) callPackagedControllerMember(receiver Value, methodName string, args []Value) (Value, Value, bool, bool, error) {
	className := receiver.Type
	if packagedControllerUnsupportedMethod(className, methodName) {
		return Null, receiver, false, true, unsupportedCallError(className + "." + methodName)
	}
	if !packagedControllerDefaultMethod(className, methodName) {
		return Null, receiver, false, false, nil
	}
	name := strings.ToLower(methodName)
	if strings.EqualFold(className, "wavetemplate.Answers") {
		switch name {
		case "put":
			if len(args) != 2 || args[0].Kind != ValueString {
				return Null, receiver, false, true, fmt.Errorf("wavetemplate.Answers.put expects String and Object")
			}
			if receiver.Fields == nil {
				receiver.Fields = map[string]Value{}
			}
			receiver.Fields["answer:"+strings.ToLower(args[0].Text)] = args[1]
			return Null, receiver, true, true, nil
		case "get":
			if len(args) != 1 || args[0].Kind != ValueString {
				return Null, receiver, false, true, fmt.Errorf("wavetemplate.Answers.get expects String")
			}
			if value, ok := receiver.Fields["answer:"+strings.ToLower(args[0].Text)]; ok {
				return value, receiver, false, true, nil
			}
			return Null, receiver, false, true, nil
		}
	}
	if strings.EqualFold(className, "aiaccelerator.SampleCustomFeatureExtractor") && name == "extractfeatures" {
		return typedMap("Map<String,Object>"), receiver, false, true, nil
	}
	method, ok := vm.generatedPlatformMethodForArgs(className, methodName, args, false)
	if !ok {
		return Null, receiver, false, false, nil
	}
	if strings.EqualFold(vm.resolveTypeNameInClass(method.ClassName, method.ReturnType), "String") {
		return String(""), receiver, false, true, nil
	}
	if isMapType(method.ReturnType) || strings.EqualFold(method.Name, "invokeMethod") || strings.EqualFold(method.Name, "call") {
		return industryMapResult(), receiver, false, true, nil
	}
	return vm.generatedPlatformMethodDefaultReturn(method, receiver, args), receiver, false, true, nil
}

func packagedControllerUnsupportedMethod(typeName, methodName string) bool {
	name := strings.ToLower(methodName)
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		name = name[dot+1:]
	}
	switch typeName {
	case "SF_Archive.ArchiverAccessor":
		return strings.HasPrefix(name, "forget") || strings.HasPrefix(name, "mask") || strings.HasPrefix(name, "performunarchive")
	case "applauncher.ChangePasswordController":
		return strings.HasPrefix(name, "changepass")
	case "setup_service_livemessage.MessagingChannelAppleDomainController":
		return name == "uploaddomainverificationcertificate"
	case "publicsectrsltn.AssessmentResponses":
		return name == "storeresponses"
	case "placequote.PlaceQuoteExecutor", "placequote.PlaceQuoteRLMApexProcessor",
		"RevSignaling.SignalingApexProcessor", "OrgMonitorFramework":
		return name == "execute" || name == "executeblacktabrequest"
	case "omnichannel.RouteWorkApexController":
		return name == "routework"
	case "embeddedMessaging.EmbeddedMessagingSessionHandler":
		return name == "handlerequestwithsfdcsession"
	default:
		return false
	}
}

func (vm *VM) generatedPlatformReceiverTypes(receiverName string, receiver Value) []string {
	candidates := []string{runtimeObjectType(receiver), receiver.Static, receiver.Type}
	if declaredType := vm.declaredReceiverType(receiverName); declaredType != "" {
		candidates = append(candidates, declaredType)
	}
	out := make([]string, 0, len(candidates))
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		key := strings.ToLower(candidate)
		if candidate == "" || seen[key] {
			continue
		}
		out = append(out, candidate)
		seen[key] = true
		if alias := slackTestHarnessRuntimeType(candidate); alias != candidate && !seen[strings.ToLower(alias)] {
			out = append(out, alias)
			seen[strings.ToLower(alias)] = true
		}
	}
	return out
}

func (vm *VM) generatedPlatformMethodForArgs(className, methodName string, args []Value, static bool) (Method, bool) {
	methodsByName := lookupGeneratedPlatformMethods(strings.ToLower(className))
	if len(methodsByName) == 0 {
		return Method{}, false
	}
	candidates := make([]Method, 0, len(methodsByName[strings.ToLower(methodName)]))
	for _, method := range methodsByName[strings.ToLower(methodName)] {
		if method.IsStatic != static {
			continue
		}
		candidates = append(candidates, method)
	}
	method, ok, ambiguous := vm.matchMethodByArgs(candidates, args)
	if ambiguous {
		return Method{}, false
	}
	if ok && method.ClassName == "" {
		method.ClassName = className
	}
	return method, ok
}

func (vm *VM) generatedPlatformMethodDefaultReturn(method Method, receiver Value, args []Value) Value {
	returnType := vm.resolveTypeNameInClass(method.ClassName, method.ReturnType)
	methodName := apexMethodMemberName(method.Name)
	if value, updated, mutated, handled := vm.reportsDTOAccessor(receiver, methodName, args); handled {
		if mutated {
			suffix, _ := passiveAccessorSuffix(methodName, "set")
			field := passiveAccessorFieldName(updated, suffix)
			vm.setGraphFieldValue(&receiver, field, updated.Fields[field])
		}
		return value
	}
	if value, handled, err := vm.callGeneratedOptionalWrapperMember(receiver, apexMethodMemberName(method.Name), args); handled && err == nil {
		return value
	}
	if receiver.Kind == ValueObject && strings.EqualFold(methodName, "clone") {
		if metadataCapturedDTOType(receiver.Type) || strings.EqualFold(receiver.Type, "Metadata.Metadata") {
			return cloneMetadataDTO(receiver)
		}
		cloned := cloneValue(receiver)
		cloned.Ref = newValueRef()
		return cloned
	}
	if receiver.Kind == ValueObject && strings.EqualFold(methodName, "getAsMap") {
		return passiveDTOMapValue(receiver)
	}
	if receiver.Kind == ValueObject {
		if suffix, ok := passiveAccessorSuffix(methodName, "get"); ok {
			if _, value, found := objectFieldValue(receiver, passiveAccessorFieldName(receiver, suffix)); found {
				return value
			}
		}
		if suffix, ok := passiveAccessorSuffix(methodName, "is"); ok {
			if _, value, found := objectFieldValue(receiver, passiveAccessorFieldName(receiver, suffix)); found {
				return value
			}
		}
		if suffix, ok := passiveAccessorSuffix(methodName, "set"); ok && len(args) == 1 {
			field := passiveAccessorFieldName(receiver, suffix)
			if !vm.assignSingleEmailRecipientField(&receiver, field, args[0]) {
				vm.setGraphFieldValue(&receiver, field, args[0])
			}
		}
	}
	switch strings.ToLower(returnType) {
	case "", "void":
		return Null
	case "boolean":
		return Bool(false)
	case "integer", "long":
		return Int(0)
	case "decimal", "double", "currency", "percent":
		return Decimal(0)
	}
	switch {
	case strings.EqualFold(returnType, "Object") && strings.EqualFold(methodName, "createResponse"):
		return Object("Object")
	case collectionBase(returnType) == "List":
		return typedList(returnType)
	case collectionBase(returnType) == "Set":
		value := Set()
		value.Type = returnType
		return value
	case isMapType(returnType):
		return typedMap(returnType)
	case receiver.Kind == ValueObject && strings.EqualFold(returnType, receiver.Type):
		bindGeneratedPlatformMethodArgs(&receiver, method, args)
		return receiver
	case receiver.Kind == ValueObject && vm.isPassivePlatformDTOType(returnType):
		value := vm.generatedPlatformDefaultValue(returnType, Null)
		if value.Kind == ValueObject {
			for field, fieldValue := range receiver.Fields {
				value.Fields[field] = fieldValue
			}
			bindGeneratedPlatformMethodArgs(&value, method, args)
		}
		return value
	case strings.EqualFold(method.ClassName, "CartExtension.CheckoutPlaceOrder") &&
		commerceLocalHarnessRuntimeMethod(method.ClassName, apexMethodMemberName(method.Name)):
		if generated, ok := lookupGeneratedPlatformTypeNamed(returnType); ok &&
			generated.Kind == apexast.DeclarationClass {
			return vm.newGeneratedPlatformObject(generated)
		}
		return Null
	default:
		return vm.generatedPlatformDefaultValue(returnType, Null)
	}
}

func (vm *VM) generatedSlackTestHarnessDefaultReturn(method Method, receiver Value, args []Value) (Value, bool) {
	name := strings.ToLower(method.Name)
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		name = name[dot+1:]
	}
	switch slackTestHarnessRuntimeType(method.ClassName) {
	case "Slack.State":
		if strings.HasPrefix(name, "clear") {
			return Null, true
		}
		if strings.HasPrefix(name, "create") {
			value := slackTestHarnessDefaultValue(method.ReturnType, vm.generatedPlatformDefaultValue(slackTestHarnessRuntimeType(method.ReturnType), Null))
			if value.Kind == ValueObject {
				bindGeneratedPlatformMethodArgs(&value, method, args)
				if name == "createusersession" {
					value.Fields["state"] = receiver
					if len(args) > 1 {
						value.Fields["openChannel"] = args[1]
					}
					value.Fields["messages"] = typedList("List<Slack.TestHarness.Message>")
					value.Fields["modalStack"] = typedList("List<Slack.TestHarness.Modal>")
				}
			}
			return value, true
		}
	case "Slack.UserSession":
		switch name {
		case "closeallmodals":
			if receiver.Kind == ValueObject {
				receiver.Fields["modalStack"] = typedList("List<Slack.TestHarness.Modal>")
			}
			return Null, true
		case "closemodal":
			if receiver.Kind == ValueObject {
				if stack, ok := receiver.Fields["modalStack"]; ok && stack.Kind == ValueList && len(stack.Coll.GetList()) > 0 {
					stack.SetList(stack.Coll.GetList()[:len(stack.Coll.GetList())-1])
					receiver.Fields["modalStack"] = stack
				}
			}
			return Null, true
		case "getapphome", "getopenchannel", "getstate", "gettopmodal", "getuser":
			if receiver.Kind == ValueObject {
				suffix := strings.TrimPrefix(name, "get")
				if _, value, found := objectFieldValue(receiver, passiveAccessorFieldName(receiver, suffix)); found {
					return value, true
				}
				if name == "gettopmodal" {
					if stack, ok := receiver.Fields["modalStack"]; ok && stack.Kind == ValueList && len(stack.Coll.GetList()) > 0 {
						return stack.Coll.GetList()[len(stack.Coll.GetList())-1], true
					}
					return Null, true
				}
			}
			return vm.generatedPlatformMethodDefaultReturn(method, receiver, args), true
		case "getmessagecount":
			if receiver.Kind == ValueObject {
				if messages, ok := receiver.Fields["messages"]; ok && messages.Kind == ValueList {
					return Int(int64(len(messages.Coll.GetList()))), true
				}
			}
			return Int(0), true
		case "getmessages", "getmodalstack":
			if receiver.Kind == ValueObject {
				suffix := strings.TrimPrefix(name, "get")
				if _, value, found := objectFieldValue(receiver, passiveAccessorFieldName(receiver, suffix)); found {
					return value, true
				}
			}
			return vm.generatedPlatformMethodDefaultReturn(method, receiver, args), true
		case "executeevent", "executeglobalshortcut", "executemessageshortcut", "executeslashcommand":
			return Null, true
		case "openapphome", "openchannel", "postmessage":
			value := slackTestHarnessDefaultValue(method.ReturnType, vm.generatedPlatformDefaultValue(slackTestHarnessRuntimeType(method.ReturnType), Null))
			if value.Kind == ValueObject {
				bindGeneratedPlatformMethodArgs(&value, method, args)
				if receiver.Kind == ValueObject {
					switch name {
					case "openapphome":
						receiver.Fields["appHome"] = value
					case "openchannel":
						receiver.Fields["openChannel"] = value
					case "postmessage":
						messages := typedList("List<Slack.TestHarness.Message>")
						if existing, ok := receiver.Fields["messages"]; ok && existing.Kind == ValueList {
							messages = existing
						}
						messages.SetList(append(messages.Coll.GetList(), value))
						receiver.Fields["messages"] = messages
					}
				}
			}
			return value, true
		}
	}
	return Null, false
}

func slackTestHarnessDefaultValue(typeName string, value Value) Value {
	if strings.HasPrefix(typeName, "Slack.TestHarness.") {
		if value.Kind == ValueObject {
			value.Type = typeName
			return value
		}
		return Object(typeName)
	}
	return value
}

func slackTestHarnessRuntimeType(typeName string) string {
	if strings.HasPrefix(typeName, "Slack.TestHarness.") {
		return "Slack." + strings.TrimPrefix(typeName, "Slack.TestHarness.")
	}
	return typeName
}

func bindGeneratedPlatformMethodArgs(object *Value, method Method, args []Value) {
	if object == nil || object.Kind != ValueObject {
		return
	}
	for i, param := range method.Params {
		if i >= len(args) {
			return
		}
		field := strings.TrimSpace(param.Name)
		if field == "" || hasPrefixFold(field, "arg") {
			continue
		}
		object.Fields[passiveAccessorFieldName(*object, field)] = args[i]
	}
}

func passiveGeneratedSelfReturn(method Method, receiver Value, value Value) bool {
	return methodHasModifier(method.Modifiers, "passive-generated") &&
		receiver.Kind == ValueObject &&
		value.Kind == ValueObject &&
		strings.EqualFold(receiver.Type, value.Type)
}
