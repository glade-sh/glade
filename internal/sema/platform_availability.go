package sema

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// A release introduction date does not always gate source type references.
// C032 and N003 declare this type in anonymous and named Apex at API 62 and 67.
// Captured member exceptions are listed below; other members retain their
// generated availability ranges.
var observedPlatformSourceTypeAvailability = map[string]apexversion.Range{
	// The typed parameter and receiver declarations in g2p_payment_setter_availability
	// compile throughout the checked window on both native routes.
	"commercepayments.accountholdertype":         {Since: 50},
	"commercepayments.accounttype":               {Since: 50},
	"commercepayments.bankpaymentmethodresponse": {Since: 50},
	"commercepayments.banktype":                  {Since: 50},
	"commercepayments.retrycategory":             {Since: 50},
	"commercepayments.retrydecision":             {Since: 50},
	"commercepayments.standardentryclasscode":    {Since: 50},
	"database.paginationcursor":                  {Since: 62},
	// Messaging C019/R261/R262, bisected at API 64/65/66.
	"richmessaging.processformhandler": {Since: 65},
	"richmessaging.catalogsection":     {Since: 66},
}

// Observed visibility failures do not establish release introduction dates.
// Leave unprobed source versions and other names in the partial catalog alone.
var observedPlatformSourceTypeRejections = map[string]map[string]bool{
	// commerce_extension_shapes/org.tsv captures these declaration and anonymous
	// rejections in a Commerce-enabled scratch org.
	"commercestorepricing.contractresolutionrequest":  {"62.0": true, "67.0": true},
	"commercestorepricing.contractresolutionresponse": {"62.0": true, "67.0": true},
	// delete_filter/org.tsv rejects this saved-class type at every
	// API version from 50.0 to 68.0. The generated range covers the versions
	// before 62.0 and from 67.0.
	"database.deletefilter": {"62.0": true, "63.0": true, "64.0": true, "65.0": true, "66.0": true},
}

// Messaging C019 compiles this callback at API 65 as well as 66/67.
var observedPlatformSourceMemberAvailability = map[string]apexversion.Range{
	"richmessaging.processformhandler.processformrequest": {Since: 65},
	// Both cursor counter getters are admitted at API 62 and 67.
	"system.limits.getapexcursors":      {Since: 62},
	"system.limits.getlimitapexcursors": {Since: 62},
	// api68_native limits/LIMITS-DEPLOY-62 and LIMITS-CURSOR-62 compile and
	// run the pagination cursor counters at API 62.
	"system.limits.getapexpaginationcursors":         {Since: 62},
	"system.limits.getlimitapexpaginationcursors":    {Since: 62},
	"system.limits.getapexpaginationcursorrows":      {Since: 62},
	"system.limits.getlimitapexpaginationcursorrows": {Since: 62},
	// api68_native limits/LIMITS-DC-* and LIMITS-FLEX-* run at 67 and 68;
	// earlier source versions were not captured and stay rejected.
	"system.limits.getdatacloudcursors":          {Since: 67},
	"system.limits.getlimitdatacloudcursors":     {Since: 67},
	"system.limits.getdatacloudcursorrows":       {Since: 67},
	"system.limits.getlimitdatacloudcursorrows":  {Since: 67},
	"system.limits.getdatacloudflexcredits":      {Since: 67},
	"system.limits.getlimitdatacloudflexcredits": {Since: 67},
	// credential_mock_visibility captures these references behind mock branches
	// in named and anonymous Apex at source APIs 62, 65, 66 and 67. Their release
	// introduction does not gate source visibility; hosted execution stays separate.
	"connectapi.namedcredentials.updatenamedcredential":    {Since: 62},
	"connectapi.namedcredentials.deletenamedcredential":    {Since: 62},
	"connectapi.namedcredentials.updateexternalcredential": {Since: 62},
	"connectapi.namedcredentials.deleteexternalcredential": {Since: 62},
	// NATIVE event_trigger_parent_visibility/org.tsv: the saved test class
	// calls both scalar publishWithAccessLevel overloads at APIs 50 through 68.
	"system.eventbus.publishwithaccesslevel": {Since: 50},
	// apex_release_gates/org.tsv exercises both members in saved Apex from API 50.
	"invocable.action.getversion":  {Since: 50},
	"invocable.action.getdescribe": {Since: 50},
	// NATIVE apex_version_boundary_capture/org.tsv:12 and
	// scheduled_job_pause_resume/org.tsv:2-3: the four scheduled-job
	// pause and resume methods compile and run in saved Apex at 50.0.
	// apex_release_gates/org.tsv PjProbe rows also exercise them at 62/63.
	"system.system.pausejobbyid":    {Since: 50},
	"system.system.pausejobbyname":  {Since: 50},
	"system.system.resumejobbyid":   {Since: 50},
	"system.system.resumejobbyname": {Since: 50},
}

var observedPlatformSourceExactAvailability = map[string]apexversion.Range{
	"apex:richmessaging.processformhandler.processformrequest(richmessaging.processformresponse)": {Since: 65},
	// Saved Apex tests invoke the authenticated-data overload at every source API from 50 through 61.
	"apex:system.crypto.encryptwithmanagediv(string,blob,blob,blob)":                                       {Since: 50},
	"apex:system.limits.getapexcursors()":                                                                  {Since: 62},
	"apex:system.limits.getlimitapexcursors()":                                                             {Since: 62},
	"apex:system.limits.getapexpaginationcursors()":                                                        {Since: 62},
	"apex:system.limits.getlimitapexpaginationcursors()":                                                   {Since: 62},
	"apex:system.limits.getapexpaginationcursorrows()":                                                     {Since: 62},
	"apex:system.limits.getlimitapexpaginationcursorrows()":                                                {Since: 62},
	"apex:system.limits.getdatacloudcursors()":                                                             {Since: 67},
	"apex:system.limits.getlimitdatacloudcursors()":                                                        {Since: 67},
	"apex:system.limits.getdatacloudcursorrows()":                                                          {Since: 67},
	"apex:system.limits.getlimitdatacloudcursorrows()":                                                     {Since: 67},
	"apex:system.limits.getdatacloudflexcredits()":                                                         {Since: 67},
	"apex:system.limits.getlimitdatacloudflexcredits()":                                                    {Since: 67},
	"apex:connectapi.namedcredentials.updatenamedcredential(string,connectapi.namedcredentialinput)":       {Since: 62},
	"apex:connectapi.namedcredentials.deletenamedcredential(string)":                                       {Since: 62},
	"apex:connectapi.namedcredentials.updateexternalcredential(string,connectapi.externalcredentialinput)": {Since: 62},
	"apex:connectapi.namedcredentials.deleteexternalcredential(string)":                                    {Since: 62},
	"apex:system.eventbus.publishwithaccesslevel(list<sobject>,accesslevel)":                               {Since: 50},
	"apex:system.eventbus.publishwithaccesslevel(sobject,accesslevel)":                                     {Since: 50},
	"apex:system.system.purgeoldasyncjobs(date,integer)":                                                   {Since: 50},
	"apex:invocable.action.createcustomaction(string,string,string,string)":                                {Since: 50},
	"apex:invocable.action.getversion()":                                                                   {Since: 50},
	// Scheduled-job pause/resume, captured in saved Apex at 50.0.
	"apex:system.system.pausejobbyid(string)":    {Since: 50},
	"apex:system.system.pausejobbyname(string)":  {Since: 50},
	"apex:system.system.resumejobbyid(string)":   {Since: 50},
	"apex:system.system.resumejobbyname(string)": {Since: 50},
	"apex:invocable.action.getdescribe()":        {Since: 50},
}

// NATIVE payment_setter_compile and g2p_payment_setter_availability.
// Each captured setter has a single overload. Install its measured range for
// both member lookup and overload resolution, which have separate release tables.
func init() {
	for signature, since := range map[string]int{
		"commercepayments.abstractresponse.setretrycategory(commercepayments.retrycategory)":                                50,
		"commercepayments.abstractresponse.setretrydecision(commercepayments.retrydecision)":                                50,
		"commercepayments.authorizationresponse.setasync(boolean)":                                                          59,
		"commercepayments.bankpaymentmethodresponse.setaccountholdertype(commercepayments.accountholdertype)":               50,
		"commercepayments.bankpaymentmethodresponse.setaccountid(string)":                                                   50,
		"commercepayments.bankpaymentmethodresponse.setaccounttype(commercepayments.accounttype)":                           50,
		"commercepayments.bankpaymentmethodresponse.setbankcode(string)":                                                    50,
		"commercepayments.bankpaymentmethodresponse.setbankname(string)":                                                    50,
		"commercepayments.bankpaymentmethodresponse.setbanktype(commercepayments.banktype)":                                 50,
		"commercepayments.bankpaymentmethodresponse.setcomments(string)":                                                    50,
		"commercepayments.bankpaymentmethodresponse.setemail(string)":                                                       50,
		"commercepayments.bankpaymentmethodresponse.setgatewaytoken(string)":                                                50,
		"commercepayments.bankpaymentmethodresponse.setgatewaytokendetails(string)":                                         50,
		"commercepayments.bankpaymentmethodresponse.setlast4(string)":                                                       50,
		"commercepayments.bankpaymentmethodresponse.setname(string)":                                                        50,
		"commercepayments.bankpaymentmethodresponse.setsavedpaymentmethodid(string)":                                        50,
		"commercepayments.bankpaymentmethodresponse.setstandardentryclasscode(commercepayments.standardentryclasscode)":     50,
		"commercepayments.basenotification.setgatewayavscode(string)":                                                       50,
		"commercepayments.capturenotification.setgatewayavscode(string)":                                                    50,
		"commercepayments.paymentmethodtokenizationresponse.setamount(double)":                                              50,
		"commercepayments.paymentmethodtokenizationresponse.setasync(boolean)":                                              65,
		"commercepayments.paymentmethodtokenizationresponse.setbankname(string)":                                            50,
		"commercepayments.paymentmethodtokenizationresponse.setchecksum(string)":                                            50,
		"commercepayments.paymentmethodtokenizationresponse.setcustomerreference(string)":                                   50,
		"commercepayments.paymentmethodtokenizationresponse.setgatewayreferencedetails(string)":                             50,
		"commercepayments.paymentmethodtokenizationresponse.setgatewayreferencenumber(string)":                              50,
		"commercepayments.postauthorizationresponse.setamount(double)":                                                      50,
		"commercepayments.postauthorizationresponse.setgatewayavscode(string)":                                              50,
		"commercepayments.postauthorizationresponse.setgatewaydate(datetime)":                                               50,
		"commercepayments.postauthorizationresponse.setgatewaymessage(string)":                                              50,
		"commercepayments.postauthorizationresponse.setgatewayreferencedetails(string)":                                     50,
		"commercepayments.postauthorizationresponse.setgatewayreferencenumber(string)":                                      50,
		"commercepayments.postauthorizationresponse.setgatewayresultcode(string)":                                           50,
		"commercepayments.postauthorizationresponse.setgatewayresultcodedescription(string)":                                50,
		"commercepayments.postauthorizationresponse.setpaymentmethoddetails(commercepayments.paymentmethoddetailsresponse)": 50,
		"commercepayments.postauthorizationresponse.setsalesforceresultcodeinfo(commercepayments.salesforceresultcodeinfo)": 50,
		"commercepayments.referencedrefundnotification.setgatewayavscode(string)":                                           50,
		"commercepayments.referencedrefundresponse.setasync(boolean)":                                                       50,
		"commercepayments.salenotification.setretrycategory(commercepayments.retrycategory)":                                65,
		"commercepayments.salenotification.setretrydecision(commercepayments.retrydecision)":                                65,
		"commercepayments.saleresponse.setasync(boolean)":                                                                   65,
		"commercepayments.saleresponse.setretrycategory(commercepayments.retrycategory)":                                    50,
		"commercepayments.saleresponse.setretrydecision(commercepayments.retrydecision)":                                    50,
	} {
		member, _, _ := strings.Cut(signature, "(")
		rng := apexversion.Range{Since: since}
		observedPlatformSourceMemberAvailability[member] = rng
		observedPlatformSourceExactAvailability["apex:"+signature] = rng
	}
	// semaPaymentMethodMessage refuses these at every version; keep the
	// generated range from adding a second message.
	for _, signature := range []string{
		"commercepayments.postauthorizationresponse.setcardpaymentmethodresponse(commercepayments.cardpaymentmethodresponse)",
		"commercepayments.postauthorizationresponse.setpaymentmethoddetailsresponse(commercepayments.paymentmethoddetailsresponse)",
	} {
		member, _, _ := strings.Cut(signature, "(")
		observedPlatformSourceMemberAvailability[member] = apexversion.Range{}
		observedPlatformSourceExactAvailability["apex:"+signature] = apexversion.Range{}
	}
}

// semaPaymentMethodMessage is the compile error of a payment response call
// that Salesforce refuses (payment_setter_compile).
func semaPaymentMethodMessage(version, receiverType, method string, argTypes []string) string {
	if !semaHasLowerPrefix(receiverType, "commercepayments.") {
		return ""
	}
	if strings.EqualFold(receiverType, "commercepayments.PostAuthorizationResponse") && len(argTypes) == 1 &&
		(strings.EqualFold(method, "setCardPaymentMethodResponse") || strings.EqualFold(method, "setPaymentMethodDetailsResponse")) {
		return "Method does not exist or incorrect signature: void " + strings.ToLower(method) + "(" + argTypes[0] + ") from the type commercepayments.PostAuthorizationResponse"
	}
	if strings.EqualFold(method, "setAsync") {
		if rng, ok := semaPlatformMemberAvailability(receiverType, method); ok && !semaVersionAllows(version, rng) {
			return fmt.Sprintf("Method not added until version %d.0: setAsync", rng.Since)
		}
	}
	return ""
}

// The native compiler reports the receiver type on both its declaration and
// its use when a payment notification is unavailable at the source version.
func paymentNotificationVisibilityMessage(version, reference string) string {
	namespace, rest, ok := strings.Cut(reference, ".")
	if !ok || !strings.EqualFold(namespace, "commercepayments") {
		return ""
	}
	name, _, _ := strings.Cut(rest, ".")
	for _, notification := range []string{"SaleNotification", "TokenizeNotification"} {
		if strings.EqualFold(name, notification) {
			owner := "commercepayments." + notification
			if semaPlatformTypeUnavailable(version, owner) {
				return "Type is not visible: " + owner
			}
		}
	}
	return ""
}

const salesforceBaseURLLastAPIVersion = 58

func semaSalesforceBaseURLRemoved(version, receiver, method string) bool {
	return strings.EqualFold(method, "getSalesforceBaseUrl") &&
		strings.EqualFold(semaCanonicalPlatformAlias(receiver), "URL") &&
		apexversion.AtLeast(version, salesforceBaseURLLastAPIVersion+1)
}

func semaSalesforceBaseURLRemovalDiagnostic(typ typesys.TypeSymbol, start int, source string) diagnostic.Diagnostic {
	const method = "getSalesforceBaseUrl"
	message := fmt.Sprintf("Method was removed after version %d.0: %s", salesforceBaseURLLastAPIVersion, method)
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error, Code: "GLADESEMA028", File: typ.File,
		Message: message, NativeMessage: message, Range: semaRange(source, start, start+len(method)),
	}
}

func semaPlatformTypeUnavailable(version, typeName string) bool {
	return semaPlatformTypeUnavailableInModel(version, typeName, nil)
}

func semaSourceOwnedType(model *semaTypeMemberView, typeName string) bool {
	if model == nil {
		return false
	}
	members, _, found := semaLookupTypeMembers(model, typeName)
	return found && !members.platform && !members.sobject
}

func semaPlatformTypeUnavailableInModel(version, typeName string, model *semaTypeMemberView) bool {
	for _, key := range semaPlatformTypeKeys(typeName) {
		if semaPlatformExplicitlyUnsupported("apex:" + key) {
			return true
		}
		if versions, ok := observedPlatformSourceTypeRejections[key]; ok {
			if resolved, err := apexversion.PreserveSource(version); err == nil && (versions[resolved] || semaCommercePricingUnavailable(resolved, key, model)) {
				// A declared source or dependency type can have the same
				// qualified name. Only skip this platform observation; ordinary
				// source constructor and method checks still apply.
				if !semaSourceOwnedType(model, typeName) {
					return true
				}
			}
		}
		if rng, ok := observedPlatformSourceTypeAvailability[key]; ok {
			return !semaVersionAllows(version, rng)
		}
		if rng, ok := generatedPlatformTypeAvailability[key]; ok {
			if strings.EqualFold(key, databaseDeleteFilterType) && semaSourceOwnedType(model, typeName) {
				return false
			}
			return !semaVersionAllows(version, rng)
		}
	}
	return false
}

// The named Commerce capture rejects the contract pricing types throughout
// APIs 50–67 with contract pricing enabled. At API 68 an enabled Commerce
// org exposes them only when contract pricing is enabled. An unspecified org
// shape retains the existing open-world behavior.
func semaCommercePricingUnavailable(version, key string, model *semaTypeMemberView) bool {
	commerce, pricing := semaCommercePricingFeatures(model)
	if version == "68.0" {
		return strings.HasPrefix(key, "commercestorepricing.") && commerce && !pricing
	}
	contractType := key == "commercestorepricing.contractresolutionrequest" || key == "commercestorepricing.contractresolutionresponse"
	return contractType && pricing && !model.anonymous && (apexversion.Range{Since: 50, Until: 68}).Allows(version)
}

func semaCommercePricingFeatures(model *semaTypeMemberView) (commerce, pricing bool) {
	if model == nil || model.state == nil || model.state.base == nil {
		return false, false
	}
	for _, feature := range model.state.base.orgShapeFeatures {
		if strings.EqualFold(feature, "CommerceEnabled") {
			commerce = true
		}
		if strings.EqualFold(feature, "CommerceContractPricing") {
			pricing = true
		}
	}
	return commerce, pricing
}

// Saved fields and anonymous Apex have fewer captured APIs than @IsTest locals.
// Each observation is for a simple contract type declaration.
func semaCommerceContractVisibilityMessage(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeName string, model *semaTypeMemberView) string {
	var name string
	switch normalizeName(typeName) {
	case "commercestorepricing.contractresolutionrequest":
		name = "commercestorepricing.ContractResolutionRequest"
	case "commercestorepricing.contractresolutionresponse":
		name = "commercestorepricing.ContractResolutionResponse"
	default:
		return ""
	}
	commerce, pricing := semaCommercePricingFeatures(model)
	major, ok := apexversion.Major(typ.EffectiveAPIVersion)
	if !commerce || !ok || major < 50 || major > 68 || major == 68 && pricing {
		return ""
	}
	if !member.IsTest && major != 62 && major != 67 && (pricing || major != 60 && major < 65) {
		return ""
	}
	resolved := resolveNestedTypeReference(model, typ.Name, typeName)
	if members, _, found := semaLookupTypeMembers(model, resolved); found && !members.platform && !members.sobject {
		return ""
	}
	return "Type is not visible: " + name
}

func semaPlatformMemberUnavailable(version, receiver, member string) bool {
	rng, ok := semaPlatformMemberAvailability(receiver, member)
	return ok && !semaVersionAllows(version, rng)
}

func semaPlatformMemberAvailability(receiver, member string) (apexversion.Range, bool) {
	member = normalizeName(member)
	for _, owner := range semaPlatformTypeKeys(receiver) {
		if rng, ok := observedPlatformSourceMemberAvailability[owner+"."+member]; ok {
			return rng, true
		}
		if rng, ok := typesys.ConnectAPIMemberAvailability(owner, member); ok {
			return rng, true
		}
		if rng, ok := generatedPlatformMemberAvailability[owner+"."+member]; ok {
			return rng, true
		}
	}
	return apexversion.Range{}, false
}

// Captured ConnectApi member ranges belong to the declaring class, including
// inherited properties (capi2_assigned_outputs/org.tsv).
func semaConnectAPIUnavailableFieldRange(version, receiver, member string, model *semaTypeMemberView) (apexversion.Range, bool) {
	if len(receiver) < len("ConnectApi.") || !strings.EqualFold(receiver[:len("ConnectApi.")], "ConnectApi.") || model == nil {
		return apexversion.Range{}, false
	}
	seen := map[string]bool{}
	for current := receiver; current != ""; {
		key := strings.ToLower(current)
		if seen[key] {
			break
		}
		seen[key] = true
		if rng, ok := semaPlatformMemberAvailability(current, member); ok && !semaVersionAllows(version, rng) {
			return rng, true
		}
		members, _, ok := semaLookupTypeMembers(model, current)
		if !ok || !members.platform {
			break
		}
		current = members.superClass
	}
	return apexversion.Range{}, false
}

func semaPlatformFieldPathUnavailable(version, path string) bool {
	receiver, member, ok := strings.Cut(strings.TrimSpace(path), ".")
	if !ok {
		return false
	}
	if dot := strings.LastIndexByte(path, '.'); dot > 0 {
		receiver, member = path[:dot], path[dot+1:]
	}
	return semaPlatformMemberUnavailable(version, receiver, member)
}

func semaPlatformExactUnavailable(version, surfaceID string) bool {
	if semaPlatformExplicitlyUnsupported(surfaceID) {
		return true
	}
	if rng, ok := observedPlatformSourceExactAvailability[normalizeName(surfaceID)]; ok {
		return !semaVersionAllows(version, rng)
	}
	if rng, ok := typesys.ConnectAPIExactAvailability(normalizeName(surfaceID)); ok {
		return !semaVersionAllows(version, rng)
	}
	if rng, ok := generatedPlatformExactAvailability[normalizeName(surfaceID)]; ok {
		return !semaVersionAllows(version, rng)
	}
	return false
}

func semaPlatformExplicitlyUnsupported(surfaceID string) bool {
	surfaceID = normalizeName(surfaceID)
	for _, unsupported := range generatedUnsupportedPlatformSurfaceIDs {
		if surfaceID == unsupported {
			return true
		}
	}
	return false
}

func semaPlatformResolvedMemberUnavailable(version string, candidate resolvedMember) bool {
	params := make([]string, len(candidate.member.Parameters))
	for i, parameter := range candidate.member.Parameters {
		params[i] = strings.ReplaceAll(normalizeName(semaCanonicalPlatformAlias(parameter.Type)), " ", "")
	}
	member := normalizeName(candidate.member.Name) + "(" + strings.Join(params, ",") + ")"
	for _, owner := range semaPlatformTypeKeys(candidate.owner) {
		if semaPlatformExactUnavailable(version, "apex:"+owner+"."+member) {
			return true
		}
	}
	return false
}

func semaPlatformTypeKeys(typeName string) []string {
	base, _ := semaGenericBaseAndArgs(semaCanonicalPlatformAlias(typeName))
	base = normalizeName(base)
	keys := []string{base}
	if !strings.Contains(base, ".") {
		keys = append(keys, "system."+base)
	} else if strings.HasPrefix(base, "system.") {
		keys = append(keys, strings.TrimPrefix(base, "system."))
	}
	return keys
}

func semaVersionAllows(version string, rng apexversion.Range) bool {
	resolved, err := apexversion.PreserveSource(version)
	return err == nil && rng.Allows(resolved)
}

func (a *Analyzer) hasKnownAtVersion(name, version string) bool {
	if !a.hasKnown(name) {
		return false
	}
	if reference, ok := a.known[a.canonicalName(name)]; ok && reference.Kind != TypePlatform {
		return true
	}
	return !semaPlatformTypeUnavailable(version, name)
}

// api68_native versioning VERSION-DEPLOY-19 deploys an Apex class saved at
// 19.0 with this warning; 20.0, 67.0 and 68.0 classes deploy without one.
// Classes below 19.0 and triggers were not captured and get no warning.
const (
	retiringClassAPIVersion        = "19.0"
	retiringClassAPIVersionCode    = "GLADESEMA_VERSION_RETIRING"
	retiringClassAPIVersionMessage = "Apex API version 19.0 is scheduled for retirement. Update to the latest API version to avoid compilation errors."
)

// The retirement receipts cover single static methods and a saved class with
// two public instance methods. The project-version fallback predates these rows.
func capturedRetiringClass19(typ typesys.TypeSymbol, metadata typesys.ApexMetadataInput) bool {
	if typ.RequestedAPIVersion != retiringClassAPIVersion || typ.Kind != apexast.DeclarationClass || typ.NestingDepth != 0 || !typ.SourceBacked || typ.Dependency || strings.TrimSpace(typ.Namespace) != "" || len(typ.Modifiers) != 1 || !hasModifier(typ.Modifiers, "public") || len(typ.Annotations) != 0 || typ.SuperClass != "" || len(typ.Interfaces) != 0 {
		return false
	}
	for _, m := range typ.Members {
		if m.Kind != apexast.DeclarationMethod || !hasModifier(m.Modifiers, "public") || len(m.Parameters) != 0 || len(m.Annotations) != 0 || !m.HasBody {
			return false
		}
	}
	switch len(typ.Members) {
	case 1:
		m := typ.Members[0]
		return len(m.Modifiers) == 2 && hasModifier(m.Modifiers, "static") &&
			(strings.EqualFold(m.Type, "String") || metadata.SavedAPIVersion == retiringClassAPIVersion && strings.EqualFold(m.Type, "Integer"))
	case 2:
		a, b := typ.Members[0], typ.Members[1]
		return metadata.SavedAPIVersion == retiringClassAPIVersion && len(a.Modifiers) == 1 && len(b.Modifiers) == 1 &&
			(strings.EqualFold(a.Type, "Integer") && strings.EqualFold(b.Type, "Boolean") ||
				strings.EqualFold(a.Type, "Boolean") && strings.EqualFold(b.Type, "Integer"))
	}
	return false
}

func (s *semaSources) markRetiringClassName(typ typesys.TypeSymbol, d *diagnostic.Diagnostic) {
	if positions, ok := s.declarationPositionsForType(typ); ok {
		r := positions.nameRange("class_declaration", typ.LocalName, typ.Range)
		if r != typ.Range {
			d.Range = &r
			d.HasNativeTokenRange = true
		}
	}
}

// withSourceDiagnosticAPIVersions applies the diagnostic fallback without
// changing the API version used by runtime compilation of the same index.
func withSourceDiagnosticAPIVersions(index typesys.Index) typesys.Index {
	typesCloned := false
	for i, typ := range index.Types {
		if typ.DiagnosticAPIVersion == nil {
			continue
		}
		if !typesCloned {
			index.Types = slices.Clone(index.Types)
			typesCloned = true
		}
		index.Types[i].EffectiveAPIVersion = *typ.DiagnosticAPIVersion
	}
	triggersCloned := false
	for i, trigger := range index.Triggers {
		if trigger.DiagnosticAPIVersion == nil {
			continue
		}
		if !triggersCloned {
			index.Triggers = slices.Clone(index.Triggers)
			triggersCloned = true
		}
		index.Triggers[i].EffectiveAPIVersion = *trigger.DiagnosticAPIVersion
	}
	return index
}

// Apex class and trigger metadata can be saved starting at API 9.0.
func validateSavedDeclarationVersion(version string, metadata typesys.ApexMetadataInput) error {
	normalized, err := apexversion.NormalizeSource(version)
	if err != nil {
		return err
	}
	if metadata.SavedAPIVersion != "" && apexversion.Before(normalized, 9) {
		return fmt.Errorf("Apex declarations require API version 9.0 or later")
	}
	return nil
}

func sourceAPIVersionDiagnostics(index typesys.Index, sources *semaSources) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if typ.Dependency || !typ.HasSourceSnapshot() {
			continue
		}
		version := typ.RequestedAPIVersion
		if version == "" {
			version = typ.EffectiveAPIVersion
		}
		metadata, _ := index.ApexMetadataForType(typ)
		if err := validateSavedDeclarationVersion(version, metadata); err != nil {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_VERSION", NativeMessage: "Invalid api version:" + version, Message: fmt.Sprintf("%s %q: %v", typ.Kind, typ.Name, err), File: typ.File, Range: &typ.Range})
		} else if capturedRetiringClass19(typ, metadata) {
			warning := diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: retiringClassAPIVersionCode, NativeMessage: retiringClassAPIVersionMessage, Message: retiringClassAPIVersionMessage, File: typ.File, Range: &typ.Range}
			if metadata.SavedAPIVersion == retiringClassAPIVersion {
				sources.markRetiringClassName(typ, &warning)
			}
			diagnostics = append(diagnostics, warning)
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.Dependency || !trigger.HasSourceSnapshot() {
			continue
		}
		version := trigger.RequestedAPIVersion
		if version == "" {
			version = trigger.EffectiveAPIVersion
		}
		metadata, _ := index.ApexMetadataForTrigger(trigger)
		if err := validateSavedDeclarationVersion(version, metadata); err != nil {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_VERSION", NativeMessage: "Invalid api version:" + version, Message: fmt.Sprintf("trigger %q: %v", trigger.Name, err), File: trigger.File, Range: &trigger.Range})
		}
	}
	return diagnostics
}

// semaObjectPermissionsViewAllFieldsHidden recognizes schema-qualified object
// names and object-qualified query fields before applying the source API gate.
func semaObjectPermissionsViewAllFieldsHidden(version, object, field string, anonymous bool) bool {
	object = strings.TrimSpace(object)
	field = objectPermissionsQueryField(object, strings.TrimSpace(field))
	if strings.EqualFold(object, "Schema.ObjectPermissions") {
		object = "ObjectPermissions"
	}
	return objectPermissionsFieldHidden(version, object, field, anonymous)
}

// semaConnectAPICallUnavailable applies the captured per-overload ConnectApi
// boundaries ("Method not added until", "Method was removed after") when every
// platform overload the arguments can select is outside the running version.
func semaConnectAPICallUnavailable(version, receiver, method string, argTypes []string, model *semaTypeMemberView) bool {
	if !strings.HasPrefix(normalizeName(receiver), "connectapi.") || model == nil {
		return false
	}
	matched := false
	for _, candidate := range resolveMemberMethods(model, receiver, method) {
		params := make([]string, len(candidate.member.Parameters))
		for i, parameter := range candidate.member.Parameters {
			params[i] = parameter.Type
		}
		if !semaArgsMatch(params, argTypes, model) {
			continue
		}
		matched = true
		keyParams := make([]string, len(params))
		for i, param := range params {
			keyParams[i] = strings.ReplaceAll(normalizeName(semaCanonicalPlatformAlias(param)), " ", "")
		}
		rng, ok := typesys.ConnectAPIExactAvailability("apex:" + normalizeName(receiver) + "." + normalizeName(method) + "(" + strings.Join(keyParams, ",") + ")")
		if !ok || semaVersionAllows(version, rng) {
			return false
		}
	}
	return matched
}
