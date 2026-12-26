package vm

import (
	"maps"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// changeEventStandardObjects lists the standard objects whose change event is
// in the native global describe. Every entry comes from the rows of
// global_describe_changeevent_full and change_event_grid, captured in a fresh
// Developer org without Change Data Capture setup. Names and labels omit the
// event suffixes. Since and until record the first API with and without the
// entry. Zero means present at the floor or still present at the ceiling.
var changeEventStandardObjects = []struct {
	name, label  string
	since, until int
}{
	{"Account", "Account", 0, 0},
	{"AccountCleanInfo", "Account Clean Info", 62, 0},
	{"AccountContactRole", "Account Contact Role", 0, 0},
	{"Address", "Address", 68, 0},
	{"ApiPrtcPolicy", "API Protection Policy", 65, 0},
	{"AppExtension", "App Extension", 55, 0},
	{"AssetAccountParticipant", "Asset Account Participant", 62, 0},
	{"AssetAttribute", "Asset Attribute", 55, 0},
	{"Asset", "Asset", 0, 0},
	{"AssetContactParticipant", "Asset Contact Participant", 65, 0},
	{"AssetRelationship", "Asset Relationship", 62, 0},
	{"AssetWarranty", "Asset Warranty", 0, 0},
	{"AssignedResource", "Assigned Resource", 0, 0},
	{"AssociatedLocation", "Associated Location", 62, 0},
	{"AttributeDefinition", "Attribute Definition", 63, 0},
	{"AttributePicklist", "Attribute Picklist", 63, 0},
	{"AttributePicklistValue", "Attribute Picklist Value", 63, 0},
	{"AuthorizationForm", "Authorization Form", 61, 0},
	{"AuthorizationFormConsent", "Authorization Form Consent", 0, 0},
	{"AuthorizationFormDataUse", "Authorization Form Data Use", 62, 0},
	{"AuthorizationFormText", "Authorization Form Text", 61, 0},
	{"BriefcaseAssignment", "Briefcase Assignment", 55, 0},
	{"BriefcaseDefinition", "Briefcase Definition", 55, 0},
	{"BusinessBrand", "Business Brand", 62, 0},
	{"CalendarView", "Calendar", 62, 0},
	{"Campaign", "Campaign", 0, 0},
	{"CampaignMember", "Campaign Member", 0, 0},
	{"CampaignMemberStatus", "Campaign Member Status", 0, 0},
	{"Case", "Case", 0, 0},
	{"CaseHistory2", "Case History", 60, 0},
	{"CollaborationGroupRecord", "Group Record", 62, 0},
	{"CollabTemplateMetric", "Collaboration Template Metric", 62, 0},
	{"CommitStatus", "Commit Status", 64, 66},
	{"CommSubscription", "Communication Subscription", 61, 0},
	{"CommSubscriptionChannelType", "Communication Subscription Channel Type", 61, 0},
	{"CommSubscriptionConsent", "Communication Subscription Consent", 0, 0},
	{"CommSubscriptionTiming", "Communication Subscription Timing", 62, 0},
	{"ConferenceNumber", "Conference Number", 62, 0},
	{"Contact", "Contact", 0, 0},
	{"ContactCleanInfo", "Contact Clean Info", 62, 0},
	{"ContactPointAddress", "Contact Point Address", 0, 0},
	{"ContactPointConsent", "Contact Point Consent", 0, 0},
	{"ContactPointEmail", "Contact Point Email", 0, 0},
	{"ContactPointPhone", "Contact Point Phone", 0, 0},
	{"ContactPointTypeConsent", "Contact Point Type Consent", 0, 0},
	{"ContentDocument", "Content Document", 55, 0},
	{"ContentDocumentLink", "Content Document Link", 55, 0},
	{"ContentFolder", "Content Folder", 62, 0},
	{"ContentVersion", "Content Version", 55, 0},
	{"Contract", "Contract", 0, 0},
	{"ContractLineItem", "Contract Line Item", 0, 0},
	{"ContractLineOutcomeData", "Contract Line Outcome Data", 58, 0},
	{"DataUseLegalBasis", "Data Use Legal Basis", 62, 0},
	{"DataUsePurpose", "Data Use Purpose", 62, 0},
	{"DevopsRequestInfo", "Request Info", 65, 0},
	{"DigitalSignature", "Digital Signature", 57, 0},
	{"DynamicDataCapture", "Form", 64, 0},
	{"EmailMessage", "Email Message", 0, 0},
	{"EmailTemplate", "Email Template", 0, 0},
	{"EngagementChannelType", "Engagement Channel Type", 61, 0},
	{"Entitlement", "Entitlement", 0, 0},
	{"Event", "Event", 0, 0},
	{"EventRelation", "Event Relation", 0, 0},
	{"EventRelayConfig", "Event Relay Config", 54, 0},
	{"Expense", "Expense", 55, 0},
	{"ExternalEvent", "External Event", 62, 0},
	{"FieldServiceMobileSettings", "Field Service Mobile Settings", 55, 0},
	{"FinanceBalanceSnapshot", "Finance Balance Snapshot", 0, 0},
	{"FinanceTransaction", "Finance Transaction", 0, 0},
	{"FlowOrchestration", "Orchestration", 62, 0},
	{"FlowOrchestrationVersion", "Orchestration Version", 62, 0},
	{"FlowRecord", "Flow", 62, 0},
	{"FlowRecordElement", "Flow Element", 62, 0},
	{"FlowRecordVersion", "Flow Version", 58, 0},
	{"GeolocationBasedAction", "Geolocation Based Action", 64, 0},
	{"Individual", "Individual", 0, 0},
	{"Lead", "Lead", 0, 0},
	{"ListEmail", "List Email", 0, 0},
	{"ListEmailSentResult", "List Email Sent Result", 52, 0},
	{"LiveAgentSession", "Chat Session", 62, 0},
	{"LiveChatTranscript", "Chat Transcript", 0, 0},
	{"LiveChatTranscriptEvent", "Chat Transcript Event", 62, 0},
	{"LiveChatVisitor", "Chat Visitor", 62, 0},
	{"Location", "Location", 0, 0},
	{"LocationGroupAssignment", "Location Group Assignment", 62, 0},
	{"LocationGroup", "Location Group", 62, 0},
	{"Macro", "Macro", 0, 0},
	{"MacroInstruction", "Macro Instruction", 0, 0},
	{"MaintenanceAsset", "Maintenance Asset", 0, 0},
	{"MaintenancePlan", "Maintenance Plan", 0, 0},
	{"MaintenanceWorkRule", "Maintenance Work Rule", 54, 0},
	{"ManagedContent", "Managed Content", 62, 0},
	{"ManagedContentVariant", "Managed Content Variant", 58, 0},
	{"MessagingEndUser", "Messaging User", 62, 0},
	{"MessagingSession", "Messaging Session", 62, 0},
	{"OperatingHours", "Operating Hours", 54, 0},
	{"OperatingHoursHoliday", "Operating Hours Holiday", 62, 0},
	{"Opportunity", "Opportunity", 0, 0},
	{"OpportunityContactRole", "Opportunity Contact Role", 0, 0},
	{"OpportunityLineItem", "Opportunity Product", 60, 0},
	{"Order", "Order", 0, 0},
	{"OrderItem", "Order Product", 0, 0},
	{"PartyConsent", "Party Consent", 0, 0},
	{"PayGroup", "Pay Group", 66, 0},
	{"PaymentPage", "Payment Page", 64, 0},
	{"PayPeriod", "Pay Period", 66, 0},
	{"Pricebook2", "Price Book", 0, 0},
	{"PricebookEntry", "Price Book Entry", 57, 0},
	{"ProcessException", "Process Exception", 62, 0},
	{"ProcessInstance", "Process Instance", 59, 0},
	{"ProcessInstanceStep", "Process Instance Step", 59, 0},
	{"Product2", "Product", 0, 0},
	{"ProductConsumed", "Product Consumed", 0, 0},
	{"ProductConsumedState", "Product Consumed State", 64, 0},
	{"ProductItem", "Product Item", 0, 0},
	{"ProductItemTransaction", "Product Item Transaction", 59, 0},
	{"ProductRequest", "Product Request", 0, 0},
	{"ProductRequestLineItem", "Product Request Line Item", 0, 0},
	{"ProductRequired", "Product Required", 55, 0},
	{"ProductTransfer", "Product Transfer", 0, 0},
	{"ProductTransferState", "Product Transfer State", 65, 0},
	{"ProductWarrantyTerm", "Product Warranty Term", 62, 0},
	{"QuickText", "Quick Text", 0, 0},
	{"QuickTextUsage", "Quick Text Usage", 62, 0},
	{"Recommendation", "Recommendation", 0, 0},
	{"RecordsetFilterCriteria", "Recordset Filter Criteria", 57, 0},
	{"RecordsetFilterCriteriaRule", "Recordset Filter Criteria Rule", 57, 0},
	{"RecordsetFltrCritMonitor", "Recordset Filter Criteria Monitor", 57, 0},
	{"ResourceAbsence", "Resource Absence", 0, 0},
	{"ResourcePreference", "Resource Preference", 54, 0},
	{"ReturnOrder", "Return Order", 0, 0},
	{"ReturnOrderLineItem", "Return Order Line Item", 0, 0},
	{"SerializedProduct", "Serialized Product", 65, 0},
	{"SerializedProductTransaction", "Serialized Product Transaction", 64, 0},
	{"ServiceAppointment", "Service Appointment", 0, 0},
	{"ServiceContract", "Service Contract", 0, 0},
	{"ServiceCrew", "Service Crew", 0, 0},
	{"ServiceCrewMember", "Service Crew Member", 0, 0},
	{"ServiceReport", "Service Report", 55, 0},
	{"ServiceReportLayout", "Service Report Layout", 55, 0},
	{"ServiceResourceCapacity", "Resource Capacity", 54, 0},
	{"ServiceResource", "Service Resource", 0, 0},
	{"ServiceResourceSkill", "Service Resource Skill", 54, 0},
	{"ServiceTerritory", "Service Territory", 0, 0},
	{"ServiceTerritoryLocation", "Service Territory Location", 55, 0},
	{"ServiceTerritoryMember", "Service Territory Member", 0, 0},
	{"Shift", "Shift", 54, 0},
	{"ShiftPattern", "Shift Pattern", 54, 0},
	{"ShiftPatternEntry", "Shift Pattern Entry", 54, 0},
	{"ShiftTemplate", "Shift Template", 54, 0},
	{"Shipment", "Shipment", 0, 0},
	{"Skill", "Skill", 54, 0},
	{"SkillRequirement", "Skill Requirement", 54, 0},
	{"Task", "Task", 0, 0},
	{"TimeSheet", "Time Sheet", 0, 0},
	{"TimeSheetEntry", "Time Sheet Entry", 0, 0},
	{"TimeSlot", "Time Slot", 54, 0},
	{"TodayGoal", "Goal", 62, 0},
	{"UnitOfMeasure", "Unit of Measure", 59, 0},
	{"UserAppInfo", "Last Used App", 62, 0},
	{"User", "User", 0, 0},
	{"UserEmailPreferredPerson", "User Email Preferred Person", 62, 0},
	{"WarrantyTerm", "Warranty Term", 0, 0},
	{"WorkAccess", "Access", 62, 0},
	{"WorkBadge", "Badge Received", 62, 0},
	{"WorkBadgeDefinition", "Badge", 62, 0},
	{"WorkCapacityLimit", "Work Capacity Limit", 62, 0},
	{"WorkOrder", "Work Order", 0, 0},
	{"WorkOrderLineItem", "Work Order Line Item", 0, 0},
	{"WorkPlan", "Work Plan", 54, 0},
	{"WorkPlanSelectionRule", "Work Plan Selection Rule", 54, 0},
	{"WorkPlanTemplate", "Work Plan Template", 54, 0},
	{"WorkPlanTemplateEntry", "Work Plan Template Entry", 54, 0},
	{"WorkStep", "Work Step", 54, 0},
	{"WorkStepTemplate", "Work Step Template", 54, 0},
	{"WorkThanks", "Thanks", 62, 0},
	{"WorkType", "Work Type", 0, 0},
}

type versionedGlobalDescribeExtension struct {
	base     map[string]Value
	baseLen  int
	api      int
	extended map[string]Value
	// shared: extended is the generation's map, read by other VMs too.
	shared bool
}

// withChangeEventGlobalEntries adds the change event keys the native global
// describe lists for standard objects and, outside a namespaced project, for
// every custom object (project and installed package alike).
func (vm *VM) withChangeEventGlobalEntries(base Value) (Value, bool) {
	if vm == nil || vm.Org == nil || len(base.Coll.GetMap()) == 0 {
		// A cleared map keeps its written state in the VM (describe_share_behavior).
		return base, false
	}
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	historical := known && major >= 50 && major < 62 && vm.Org.HasFeature(project.PlainDeveloperObjectShape)
	if !historical {
		major = min(max(major, 62), 68)
	}
	if cached := vm.changeEventGlobal; cached != nil && sameMapBacking(cached.base, base.Coll.GetMap()) && len(base.Coll.GetMap()) == cached.baseLen && cached.api == major {
		extended := base
		extended.mapBackingShared = true
		extended.SetMap(cached.extended)
		extended.mapEntriesShared = cached.shared
		return extended, true
	}
	build := func() map[string]Value {
		additions := map[string]Value{}
		var removals []string
		add := func(eventName string) {
			key := mapKey(String(strings.ToLower(eventName)))
			if _, present := base.Coll.GetMap()[key]; present {
				return
			}
			additions[key] = sObjectTypeToken(eventName)
		}
		for _, entry := range changeEventStandardObjects {
			if (entry.since != 0 && major < entry.since) || (entry.until != 0 && major >= entry.until) {
				if historical {
					for _, alias := range vm.schemaDescribeMapAliases(entry.name + "ChangeEvent") {
						key := mapKey(String(alias))
						if _, present := base.Coll.GetMap()[key]; present {
							removals = append(removals, key)
						}
					}
				}
				continue
			}
			event := entry.name + "ChangeEvent"
			// The declared API 62 shape has its own complete native inventory.
			// Other shapes use the global_describe_changeevent_full capture.
			if vm.usesPlainDeveloper62Inventory() && !storage.PlainDeveloperObjectPresent(event, vm.plainDeveloperObjectMask()) {
				continue
			}
			add(event)
		}
		if vm.Org.Namespace == "" {
			for name, object := range vm.Org.Objects {
				if !hasSuffixFold(name, "__c") || storage.IsCustomMetadataDefinition(object.Definition) {
					continue
				}
				// A custom-looking name in the standard catalog is not a project
				// object; the native rows list no change event for it.
				if _, catalog := storage.ResolveKnownStandardObjectName(name); catalog {
					continue
				}
				add(name[:len(name)-len("__c")] + "__ChangeEvent")
			}
		}
		if len(additions) == 0 && len(removals) == 0 {
			return nil
		}
		built := maps.Clone(base.Coll.GetMap())
		for _, key := range removals {
			delete(built, key)
		}
		for key, token := range additions {
			built[key] = token
		}
		return built
	}
	built, shared := vm.sharedGlobalDescribeExtension(base.Coll.GetMap(), "changeEvent", strconv.Itoa(major), build)
	if !shared {
		built = build()
	}
	if built == nil {
		return base, false
	}
	extended := base
	extended.mapBackingShared = true
	extended.SetMap(built)
	extended.mapEntriesShared = shared
	vm.changeEventGlobal = &versionedGlobalDescribeExtension{base: base.Coll.GetMap(), baseLen: len(base.Coll.GetMap()), api: major, extended: extended.Coll.GetMap(), shared: shared}
	return extended, true
}

// Standard change events are listed by the global describe projection. An
// installed object may still resolve even when that projection omits it.
func isStandardChangeEventName(name string) bool {
	name = strings.TrimSpace(name)
	return hasSuffixFold(name, "ChangeEvent") && !hasSuffixFold(name, "__ChangeEvent")
}

// changeEventLabel names a change event after its object, as the native
// describe does: "Change Event: <Label>" for a custom object and
// "<Label> Change Event" for a standard one.
func changeEventLabel(baseLabel string, custom bool) string {
	if custom {
		return "Change Event: " + baseLabel
	}
	if definition, ok := storage.StandardObjectDefinition(baseLabel); ok && definition.Label != "" {
		baseLabel = definition.Label
	}
	return baseLabel + " Change Event"
}

// listedChangeEventDefinition resolves a change event the global describe
// lists (standard objects in the native table, and custom objects of a project
// without a namespace) to its canonical name and label.
func (vm *VM) listedChangeEventDefinition(objectName string) (string, string, bool) {
	if vm == nil || vm.Org == nil {
		return "", "", false
	}
	if hasSuffixFold(objectName, "__ChangeEvent") {
		if vm.Org.Namespace != "" {
			return "", "", false
		}
		canonical, ok := vm.resolveObjectName(objectName[:len(objectName)-len("__ChangeEvent")] + "__c")
		if !ok {
			return "", "", false
		}
		if _, catalog := storage.ResolveKnownStandardObjectName(canonical); catalog {
			return "", "", false
		}
		object := vm.Org.Objects[canonical]
		if storage.IsCustomMetadataDefinition(object.Definition) {
			return "", "", false
		}
		return canonical[:len(canonical)-len("__c")] + "__ChangeEvent", changeEventLabel(object.Definition.Label, true), true
	}
	if !hasSuffixFold(objectName, "ChangeEvent") || len(objectName) <= len("ChangeEvent") {
		return "", "", false
	}
	base := objectName[:len(objectName)-len("ChangeEvent")]
	for _, entry := range changeEventStandardObjects {
		if strings.EqualFold(entry.name, base) {
			return entry.name + "ChangeEvent", entry.label + " Change Event", true
		}
	}
	return "", "", false
}

// isChangeEventObjectName reports a listed change event name: any
// "<Object>__ChangeEvent" or a standard "<Object>ChangeEvent" in the table.
func isChangeEventObjectName(name string) bool {
	if hasSuffixFold(name, "__ChangeEvent") {
		return true
	}
	if !hasSuffixFold(name, "ChangeEvent") || len(name) <= len("ChangeEvent") {
		return false
	}
	base := name[:len(name)-len("ChangeEvent")]
	for _, entry := range changeEventStandardObjects {
		if strings.EqualFold(entry.name, base) {
			return true
		}
	}
	return false
}
