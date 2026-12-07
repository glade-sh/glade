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
	"database.paginationcursor": {Since: 62},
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
	// NATIVE symbol_reference_65_66/org.tsv:2-3 reject this saved-class type.
	// Other source versions keep the base availability range.
	"database.deletefilter": {"65.0": true, "66.0": true},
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
	// apex_release_gates/org.tsv compiles these at source APIs 62 through 67,
	// although the release notes date them to 66 and 67.
	"system.eventbus.publishwithaccesslevel": {Since: 62},
	"invocable.action.getversion":            {Since: 62},
	// NATIVE apex_version_boundary_capture/org.tsv:12 and
	// scheduled_job_pause_resume/org.tsv:2-3: the four scheduled-job
	// pause and resume methods compile and run in saved Apex at 50.0.
	// apex_release_gates/org.tsv PjProbe rows also exercise them at 62/63.
	"system.system.pausejobbyid":    {Since: 50},
	"system.system.pausejobbyname":  {Since: 50},
	"system.system.resumejobbyid":   {Since: 50},
	"system.system.resumejobbyname": {Since: 50},
	"invocable.action.getdescribe":  {Since: 62},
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
	"apex:system.eventbus.publishwithaccesslevel(list<sobject>,accesslevel)":                               {Since: 62},
	"apex:system.eventbus.publishwithaccesslevel(sobject,accesslevel)":                                     {Since: 62},
	"apex:system.system.purgeoldasyncjobs(date,integer)":                                                   {Since: 62},
	"apex:invocable.action.createcustomaction(string,string,string,string)":                                {Since: 62},
	"apex:invocable.action.getversion()":                                                                   {Since: 62},
	// Scheduled-job pause/resume, captured in saved Apex at 50.0.
	"apex:system.system.pausejobbyid(string)":    {Since: 50},
	"apex:system.system.pausejobbyname(string)":  {Since: 50},
	"apex:system.system.resumejobbyid(string)":   {Since: 50},
	"apex:system.system.resumejobbyname(string)": {Since: 50},
	"apex:invocable.action.getdescribe()":        {Since: 62},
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

func semaPlatformTypeUnavailableInModel(version, typeName string, model *semaTypeMemberView) bool {
	for _, key := range semaPlatformTypeKeys(typeName) {
		if semaPlatformExplicitlyUnsupported("apex:" + key) {
			return true
		}
		if versions, ok := observedPlatformSourceTypeRejections[key]; ok {
			if resolved, err := apexversion.PreserveSource(version); err == nil && (versions[resolved] || resolved == "68.0" && strings.HasPrefix(key, "commercestorepricing.") && semaCommercePricingDisabled(model)) {
				// A declared source or dependency type can have the same
				// qualified name. Only skip this platform observation; ordinary
				// source constructor and method checks still apply.
				sourceOwned := false
				if model != nil {
					members, _, found := semaLookupTypeMembers(model, typeName)
					sourceOwned = found && !members.platform && !members.sobject
				}
				if !sourceOwned {
					return true
				}
			}
		}
		if rng, ok := observedPlatformSourceTypeAvailability[key]; ok {
			return !semaVersionAllows(version, rng)
		}
		// This range was in the generated catalog on origin/main. The
		// current catalog omits the symbol, so preserve its prior availability.
		if key == "database.deletefilter" {
			return !semaVersionAllows(version, apexversion.Range{Since: 62, Until: 67})
		}
		if rng, ok := generatedPlatformTypeAvailability[key]; ok {
			return !semaVersionAllows(version, rng)
		}
	}
	return false
}

// Commerce-enabled API 68 orgs expose the contract types only when contract
// pricing is enabled. An unspecified org shape retains the existing open-world
// behavior; it is not evidence that the setting is disabled.
func semaCommercePricingDisabled(model *semaTypeMemberView) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	commerce, pricing := false, false
	for _, feature := range model.state.base.orgShapeFeatures {
		if strings.EqualFold(feature, "CommerceEnabled") {
			commerce = true
		}
		if strings.EqualFold(feature, "CommerceContractPricing") {
			pricing = true
		}
	}
	return commerce && !pricing
}

func semaPlatformMemberUnavailable(version, receiver, member string) bool {
	member = normalizeName(member)
	for _, owner := range semaPlatformTypeKeys(receiver) {
		if rng, ok := observedPlatformSourceMemberAvailability[owner+"."+member]; ok {
			return !semaVersionAllows(version, rng)
		}
		if rng, ok := typesys.ConnectAPIMemberAvailability(owner, member); ok {
			return !semaVersionAllows(version, rng)
		}
		if rng, ok := generatedPlatformMemberAvailability[owner+"."+member]; ok {
			return !semaVersionAllows(version, rng)
		}
	}
	return false
}

// Captured ConnectApi member ranges belong to the declaring class, including
// inherited properties (capi2_assigned_outputs/org.tsv).
func semaConnectAPIInheritedFieldUnavailable(version, receiver, member string, model *semaTypeMemberView) bool {
	if len(receiver) < len("ConnectApi.") || !strings.EqualFold(receiver[:len("ConnectApi.")], "ConnectApi.") || model == nil {
		return false
	}
	seen := map[string]bool{}
	for current := receiver; current != ""; {
		key := strings.ToLower(current)
		if seen[key] {
			break
		}
		seen[key] = true
		if semaPlatformMemberUnavailable(version, current, member) {
			return true
		}
		members, _, ok := semaLookupTypeMembers(model, current)
		if !ok || !members.platform {
			break
		}
		current = members.superClass
	}
	return false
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
	retiringClassAPIVersionMessage = "Apex API version 19.0 is scheduled for retirement. Update to the latest API version to avoid compilation errors."
)

// NATIVE api68_native/versioning/org.tsv VERSION-DEPLOY-19 and -20:
// a saved public class with one public static String method warns at 19.
func capturedRetiringClass19(typ typesys.TypeSymbol) bool {
	if typ.RequestedAPIVersion != retiringClassAPIVersion || typ.Kind != apexast.DeclarationClass || typ.NestingDepth != 0 || !typ.SourceBacked || typ.Dependency || strings.TrimSpace(typ.Namespace) != "" || len(typ.Modifiers) != 1 || !hasModifier(typ.Modifiers, "public") || len(typ.Annotations) != 0 || typ.SuperClass != "" || len(typ.Interfaces) != 0 || len(typ.Members) != 1 {
		return false
	}
	method := typ.Members[0]
	return method.Kind == apexast.DeclarationMethod && len(method.Modifiers) == 2 && hasModifier(method.Modifiers, "public") && hasModifier(method.Modifiers, "static") && strings.EqualFold(method.Type, "String") && len(method.Parameters) == 0 && len(method.Annotations) == 0 && method.HasBody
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

func sourceAPIVersionDiagnostics(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if typ.Dependency || !typ.HasSourceSnapshot() {
			continue
		}
		version := typ.RequestedAPIVersion
		if version == "" {
			version = typ.EffectiveAPIVersion
		}
		_, err := apexversion.PreserveSource(version)
		if err != nil {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_VERSION", NativeMessage: "Invalid api version:" + version, Message: fmt.Sprintf("%s %q: %v", typ.Kind, typ.Name, err), File: typ.File, Range: &typ.Range})
		} else if capturedRetiringClass19(typ) {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: "GLADESEMA_VERSION_RETIRING", NativeMessage: retiringClassAPIVersionMessage, Message: retiringClassAPIVersionMessage, File: typ.File, Range: &typ.Range})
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
		if _, err := apexversion.PreserveSource(version); err != nil {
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
