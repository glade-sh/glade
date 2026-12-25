package vm

import (
	"fmt"
	"strings"
)

// earlyPlatformStatic reports whether a family that comes before the switch on
// the name of a platform static can answer callee, which has the spelling that
// switch uses. The families decide by the class: one of ConnectApi or of a
// package of controllers, or one of a few others. None has the plain name of a
// type listed here. A call this does not know goes through them.
func earlyPlatformStatic(callee string) bool {
	if callee == "Test.Database.hasRecords" {
		return false
	}
	typeName, member, _ := strings.Cut(callee, ".")
	if strings.Contains(member, ".") {
		return true
	}
	switch typeName {
	case "Assert", "AsyncInfo", "Blob", "Boolean", "BusinessHours", "Crypto", "Database", "Date", "Datetime", "Decimal",
		"Double", "EncodingUtil", "EventBus", "FeatureManagement", "Id", "Integer", "JSON", "Limits", "Long", "Matcher",
		"Math", "Messaging", "OrgLimits", "Pattern", "Schema", "Security", "String", "System", "Test", "Time", "TimeZone",
		"Type", "URL", "UUID", "UserInfo":
		_, unsupported := unsupportedCoreStaticSurface(callee)
		return unsupported
	}
	return true
}

// callEarlyPlatformStatic asks the families that come before the switch on the
// name of a platform static, in order. earlyPlatformStatic has to know the
// classes they decide by.
func (vm *VM) callEarlyPlatformStatic(callee string, args []Value) (Value, bool, error) {
	if className, methodName, ok := vm.splitClassMember(callee); ok {
		if value, handled, err := vm.callConnectAPICommunitiesStatic(className, methodName, args); handled || err != nil {
			return value, true, err
		}
	}
	if value, handled, err := vm.callConnectAPIPrimaryUsageStaticOutcome(callee, args); handled || err != nil {
		return value, true, err
	}
	if value, handled, err := vm.callConnectAPITestFixtureStatic(callee, args); handled || err != nil {
		return value, true, err
	}
	if value, handled, err := vm.callProjectConnectAPIFixture(callee, args, nil); handled {
		return value, true, err
	}
	if value, handled, err := vm.callConnectAPILocalStatic(callee, args); handled || err != nil {
		return value, true, err
	}
	if value, handled := vm.callConnectAPIReadOnlyStaticDefault(callee, args); handled {
		return value, true, nil
	}
	if value, handled, err := vm.callPushUpgradeCustomizationRepository(callee, args); handled || err != nil {
		return value, true, err
	}
	if strings.EqualFold(callee, "WebStoreContext.getCommerceContext") {
		return Null, true, unsupportedCallError("WebStoreContext.getCommerceContext local commerce context service")
	}
	if value, handled, err := vm.callAppLauncherControllerStatic(callee, args); handled || err != nil {
		return value, true, err
	}
	if value, handled, err := vm.callIndustryControllerStatic(callee, args); handled || err != nil {
		return value, true, err
	}
	if value, handled, err := vm.callPackagedControllerStatic(callee, args); handled || err != nil {
		return value, true, err
	}
	if strings.EqualFold(callee, "Approval.process") {
		value, err := vm.executeApprovalProcess(args)
		return value, true, err
	}
	// Validate local Auth inputs before the hosted integration boundary.
	switch {
	case strings.EqualFold(callee, "Auth.OauthToken.revokeToken"):
		if len(args) != 2 {
			return Null, true, fmt.Errorf("%s expects token and token type", callee)
		}
		if args[0].Kind == ValueNull || args[1].Kind == ValueNull {
			return Null, true, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
		}
		return Null, true, newExceptionError("UnsupportedOperationException", "Auth.OauthToken.revokeToken hosted token revocation is unavailable offline")
	case strings.EqualFold(callee, "Auth.SessionManagement.getRequiredSessionLevelForProfile"):
		if len(args) != 1 {
			return Null, true, fmt.Errorf("%s expects profile Id", callee)
		}
		// typed_null_platform_returns rows (anonymous, 62.0 and 67.0): a null profile Id and a
		// profile without a session-level policy both return a typed null.
		if args[0].Kind == ValueNull || (args[0].Kind == ValueString && strings.HasPrefix(args[0].Text, "00e")) {
			return typedNull("Auth.SessionLevel"), true, nil
		}
		return Null, true, unsupportedCallError(callee + " hosted session policy")
	case strings.EqualFold(callee, "Auth.SessionManagement.inOrgNetworkRange"):
		if len(args) != 1 {
			return Null, true, fmt.Errorf("%s expects IP address", callee)
		}
		if args[0].Kind == ValueNull || (args[0].Kind == ValueString && args[0].Text == "") {
			return Null, true, newExceptionError("System.InvalidParameterValueException", "IP address expected")
		}
		return Null, true, unsupportedCallError(callee + " hosted network policy")
	}
	if reason, ok := unsupportedIntegrationSurface(callee); ok {
		return Null, true, unsupportedCallError(callee + " " + reason)
	}
	if reason, ok := unsupportedCoreStaticSurface(callee); ok {
		return Null, true, unsupportedCallError(callee + " " + reason)
	}
	return Null, false, nil
}
