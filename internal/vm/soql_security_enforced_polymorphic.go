package vm

import (
	"strings"
	"sync"
)

// The places of securityEnforcedPolymorphicPaths.
const (
	securityEnforcedInSelect    = "select"
	securityEnforcedInWhere     = "where"
	securityEnforcedInOrder     = "order"
	securityEnforcedInGroup     = "group"
	securityEnforcedInAggregate = "aggregate"
)

type securityEnforcedRefusal struct {
	relationship string
	places       []string
}

var (
	securityEnforcedRefusals = sync.OnceValue(func() map[string]securityEnforcedRefusal {
		return securityEnforcedRefusalMap(securityEnforcedPolymorphicPaths)
	})
	securityEnforcedChildRefusals = sync.OnceValue(func() map[string]securityEnforcedRefusal {
		return securityEnforcedRefusalMap(securityEnforcedChildPaths)
	})
)

func securityEnforcedRefusalMap(byPlaces map[string]string) map[string]securityEnforcedRefusal {
	refusals := map[string]securityEnforcedRefusal{}
	for places, paths := range byPlaces {
		for _, path := range strings.Fields(paths) {
			_, relationship, _ := strings.Cut(path, ".")
			refusals[strings.ToLower(path)] = securityEnforcedRefusal{relationship, strings.Fields(places)}
		}
	}
	return refusals
}

func securityEnforcedRefusalFor(objectName, relationship string, child bool) (securityEnforcedRefusal, bool) {
	objectName = strings.ToLower(objectName)
	if strings.HasSuffix(objectName, "share") {
		objectName = "*share"
	}
	refusals := securityEnforcedRefusals()
	if child {
		refusals = securityEnforcedChildRefusals()
	}
	refusal, ok := refusals[objectName+"."+strings.ToLower(relationship)]
	return refusal, ok
}

// securityEnforcedChildPaths lists the lookups that Salesforce refuses in a
// child query of a query WITH SECURITY_ENFORCED, by the object of the child rows
// (StepsAndWorkitems is ProcessInstanceHistory) and by the places with a row in
// security_enforced_child_polymorphic/org.tsv, APIs 50.0-66.0.
// TestSecurityEnforcedChildPathsMatchRows derives it from the rows. A child
// query over another lookup answers.
var securityEnforcedChildPaths = map[string]string{
	"select where order": `
*Share.UserOrGroup
Event.What
Event.Who
ProcessInstanceHistory.Actor
Task.What
Task.Who`,
	"select": `
AccountFeed.InsertedBy
ActivityHistory.Who
Attachment.Parent
Note.Parent
OpenActivity.What
OpenActivity.Who
ProcessInstance.TargetObject
ProcessInstanceHistory.OriginalActor
ProcessInstanceHistory.TargetObject
ProcessInstanceStep.Actor
ProcessInstanceWorkitem.Actor
TopicAssignment.Entity`,
}

// securityEnforcedPolymorphicPaths lists the lookups that Salesforce refuses in
// a root query WITH SECURITY_ENFORCED as polymorphic, by the places of a query
// for which a captured row refuses them. The rows are those of
// apextest/testdata/conformance/security_enforced_lookups (org.tsv, sweep.tsv)
// and security_enforced_paths; TestSecurityEnforcedPolymorphicPathsMatchRows
// derives this list from them. *Share.UserOrGroup stands for that lookup of
// every share object: all 128 captured ones refuse it, and AccountShare in every
// place. A lookup or place that is not listed keeps the shared checks.
var securityEnforcedPolymorphicPaths = map[string]string{
	"select where order group aggregate": `
*Share.UserOrGroup
Attachment.Parent
ContactPointEmail.Parent
EntitySubscription.Parent
Event.What
EventRelation.Relation
Group.Related
Note.Parent
ProcessInstance.TargetObject
ProcessInstanceStep.Actor
ProcessInstanceStep.OriginalActor
ProcessInstanceWorkitem.Actor
ProcessInstanceWorkitem.OriginalActor
Task.What
Task.Who
TopicAssignment.Entity`,
	"select": `
UserEmailPreferredPerson.PersonRecord`,
	"select where": `
AIInsightAction.Action
AIInsightFeedback.Value
AcceptedEventRelation.Relation
AccountFeed.InsertedBy
ActivityRecurrence2.What
ActivityRecurrence2.Who
ActivityRecurrence2Exception.What
ActivityRecurrence2Exception.Who
ApexLog.LogUser
ApiAnomalyEventStore.User
ApiAnomalyEventStoreFeed.InsertedBy
ApiEvent.User
AppUsageAssignment.Record
AppointmentTopicTimeSlotFeed.InsertedBy
ApprovalSubmission.RelatedRecord
ApprovalWorkItem.AssignedTo
ApprovalWorkItem.RelatedRecord
ApptBundleAggrDurDnscaleFeed.InsertedBy
ApptBundleAggrPolicyFeed.InsertedBy
ApptBundleConfigFeed.InsertedBy
ApptBundlePolicyFeed.InsertedBy
ApptBundlePolicySvcTerrFeed.InsertedBy
ApptBundlePropagatePolicyFeed.InsertedBy
ApptBundleRestrictPolicyFeed.InsertedBy
ApptBundleSortPolicyFeed.InsertedBy
AssetAccountParticipantFeed.InsertedBy
AssetActionSource.ReferenceEntityItem
AssetContactParticipantFeed.InsertedBy
AssetDowntimePeriodFeed.InsertedBy
AssetFeed.InsertedBy
AssetRelationshipFeed.InsertedBy
AssetWarrantyFeed.InsertedBy
AssignedResourceFeed.InsertedBy
AsyncOperationLog.RelatedRecord
AttributeDefinitionFeed.InsertedBy
AttributePicklistFeed.InsertedBy
AttributePicklistValueFeed.InsertedBy
AuthConfigProviders.AuthProvider
AuthorizationFormConsent.ConsentGiver
AuthorizationFormConsent.RelatedRecord
AuthorizationFormTextFeed.InsertedBy
BriefcaseAssignment.UserOrGroup
BulkApiResultEventStore.User
CalendarView.Publisher
CampaignFeed.InsertedBy
CampaignMember.LeadOrContactOwner
CaseFeed.InsertedBy
CaseTeamMember.Member
CollaborationGroupFeed.InsertedBy
CollaborationGroupRecord.Record
CommSubscriptionChannelTypeFeed.InsertedBy
CommSubscriptionConsent.ConsentGiver
CommSubscriptionConsent.ContactPoint
CommSubscriptionConsent.PartyRole
CommSubscriptionConsentFeed.InsertedBy
CommSubscriptionFeed.InsertedBy
CommSubscriptionTimingFeed.InsertedBy
ContactFeed.InsertedBy
ContactPointAddress.Parent
ContactPointConsent.ContactPoint
ContactPointConsent.PartyRole
ContactPointPhone.Parent
ContactPointTypeConsent.PartyRole
ContactRequest.What
ContactRequest.Who
ContentDistribution.RelatedRecord
ContentDocumentFeed.InsertedBy
ContentVersion.FirstPublishLocation
ContentWorkspaceMember.Member
ContractFeed.InsertedBy
ContractLineItemFeed.InsertedBy
ContractLineOutcomeFeed.InsertedBy
ConversationEntry.Actor
ConversationEntry.Conversation
ConversationParticipant.ParticipantEntity
CredentialStuffingEventStore.User
CredentialStuffingEventStoreFeed.InsertedBy
CreditMemo.ReferenceEntity
CreditMemoFeed.InsertedBy
CreditMemoInvApplicationFeed.InsertedBy
CreditMemoLine.ReferenceEntityItem
CreditMemoLineFeed.InsertedBy
CustomHttpHeader.Parent
DashboardComponentFeed.InsertedBy
DashboardFeed.InsertedBy
DataAssetUsageTrackingInfo.UsageEntity
DeclinedEventRelation.Relation
DigitalSignature.Parent
DirectMessageFeed.InsertedBy
DuplicateRecordItem.Record
DynamicDataCapture.ParentRecord
DynamicDataCaptureFeed.InsertedBy
EmailContentFeed.InsertedBy
EmailMessage.RelatedTo
EngagementChannelTypeFeed.InsertedBy
EnhancedLetterheadFeed.InsertedBy
EntitlementFeed.InsertedBy
EntityMilestone.ParentEntity
EntityMilestoneFeed.InsertedBy
Event.Who
EventFeed.InsertedBy
ExpenseFeed.InsertedBy
ExpenseReportEntryFeed.InsertedBy
ExpenseReportFeed.InsertedBy
ExternalDataUserAuth.ExternalDataSource
FileEventStore.User
FinanceBalanceSnapshot.LegalEntity
FinanceBalanceSnapshot.ReferenceEntity
FinanceTransaction.DestinationEntity
FinanceTransaction.LegalEntity
FinanceTransaction.ParentReferenceEntity
FinanceTransaction.ReferenceEntity
FinanceTransaction.SourceEntity
FlowOrchestrationWorkItem.Assignee
FlowOrchestrationWorkItem.RelatedRecord
FlowRecord.AssociatedRecord
GeolocationBasedAction.ReferenceRecord
GeolocationBasedActionFeed.InsertedBy
GuestUserAnomalyEventStore.User
GuestUserAnomalyEventStoreFeed.InsertedBy
IdentityProviderEventStore.User
IdentityVerificationEvent.User
ImageFeed.InsertedBy
Invoice.ReferenceEntity
InvoiceFeed.InsertedBy
InvoiceLine.GroupReferenceEntityItem
InvoiceLine.ReferenceEntityItem
InvoiceLineFeed.InsertedBy
JobProfileFeed.InsertedBy
LeadFeed.InsertedBy
LegalEntityFeed.InsertedBy
ListEmail.RelatedTo
ListEmailRecipientSource.SourceList
ListEmailSentResult.Recipient
ListViewEvent.User
LiveChatTranscriptFeed.InsertedBy
LocationFeed.InsertedBy
LocationGroupFeed.InsertedBy
LoginAsEvent.User
LoginEvent.User
LogoutEvent.User
MaintenanceAssetFeed.InsertedBy
MaintenancePlanFeed.InsertedBy
MaintenanceWorkRuleFeed.InsertedBy
MessagingSessionFeed.InsertedBy
MobilePushServiceDevice.Application
OperatingHoursFeed.InsertedBy
OpportunityFeed.InsertedBy
OrderFeed.InsertedBy
OrderItemFeed.InsertedBy
OutgoingEmail.EmailTemplate
OutgoingEmail.RelatedTo
OutgoingEmail.Who
OutgoingEmailRelation.Relation
PartyConsent.PartyRole
PartyConsentFeed.InsertedBy
PaymentFeed.InsertedBy
PaymentGatewayLog.ReferencedEntity
PermissionSetEventStore.User
PrivacyRTBFRequestFeed.InsertedBy
ProcessException.AttachedTo
Product2Feed.InsertedBy
ProductConsumedFeed.InsertedBy
ProductItemFeed.InsertedBy
ProductItemTransaction.RelatedRecord
ProductItemTransactionFeed.InsertedBy
ProductRequestFeed.InsertedBy
ProductRequestLineItemFeed.InsertedBy
ProductRequired.ParentRecord
ProductRequiredFeed.InsertedBy
ProductServiceCampaignFeed.InsertedBy
ProductServiceCampaignItemFeed.InsertedBy
ProductTransfer.ReceivedBy
ProductTransferFeed.InsertedBy
ProductWarrantyTermFeed.InsertedBy
RecordActionHistory.User
RecordsetFilterCriteriaFeed.InsertedBy
RecordsetFltrCritMonitorFeed.InsertedBy
ReportAnomalyEventStore.User
ReportAnomalyEventStoreFeed.InsertedBy
ReportEvent.User
ReportFeed.InsertedBy
ResourceAbsenceFeed.InsertedBy
ResourcePreference.RelatedRecord
ResourcePreferenceFeed.InsertedBy
ReturnOrderFeed.InsertedBy
ReturnOrderLineItemFeed.InsertedBy
SchedulingWorkspaceFeed.InsertedBy
SchedulingWorkspaceTerritoryFeed.InsertedBy
ScorecardAssociation.TargetEntity
SerializedProductFeed.InsertedBy
SerializedProductTransaction.RelatedRecord
SerializedProductTransactionFeed.InsertedBy
ServiceAppointment.ParentRecord
ServiceAppointmentCapacityUsageFeed.InsertedBy
ServiceContractFeed.InsertedBy
ServiceCrewFeed.InsertedBy
ServiceCrewMemberFeed.InsertedBy
ServiceReport.Parent
ServiceResourceFeed.InsertedBy
ServiceResourcePreferenceFeed.InsertedBy
ServiceResourceSkillFeed.InsertedBy
ServiceTerritoryFeed.InsertedBy
ServiceTerritoryLocationFeed.InsertedBy
ServiceTerritoryMemberFeed.InsertedBy
SessionHijackingEventStore.User
SessionHijackingEventStoreFeed.InsertedBy
ShiftFeed.InsertedBy
ShiftPatternEntryFeed.InsertedBy
ShiftPatternFeed.InsertedBy
ShipmentFeed.InsertedBy
ShipmentItemFeed.InsertedBy
SiteFeed.InsertedBy
SkillRequirement.RelatedRecord
SkillRequirementFeed.InsertedBy
SolutionFeed.InsertedBy
Stamp.Parent
Swarm.RelatedRecord
SwarmFeed.InsertedBy
SwarmMember.RelatedRecord
SwarmMemberFeed.InsertedBy
TaskFeed.InsertedBy
ThreatDetectionFeedback.ThreatDetectionEvent
ThreatDetectionFeedback.User
TimeSheetEntryFeed.InsertedBy
TimeSheetFeed.InsertedBy
TopicFeed.InsertedBy
TravelModeFeed.InsertedBy
UndecidedEventRelation.Relation
UriEvent.User
UserAppMenuCustomization.Application
UserFeed.InsertedBy
WarrantyTermFeed.InsertedBy
WorkBadgeDefinitionFeed.InsertedBy
WorkCapacityAvailabilityFeed.InsertedBy
WorkCapacityLimitFeed.InsertedBy
WorkOrderFeed.InsertedBy
WorkOrderLineItemFeed.InsertedBy
WorkPlanFeed.InsertedBy
WorkPlanSelectionRuleFeed.InsertedBy
WorkPlanTemplateEntryFeed.InsertedBy
WorkPlanTemplateFeed.InsertedBy
WorkStep.ParentRecord
WorkStepFeed.InsertedBy
WorkTypeFeed.InsertedBy
WorkTypeGroupFeed.InsertedBy
WorkTypeGroupMemberFeed.InsertedBy`,
	"select where order aggregate": `
FeedItem.Parent`,
	"select where order group": `
PermissionSet.License`,
}
