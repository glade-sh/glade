package storage

// OutboundTemplateViewName is the stock engagement template view of a default
// Developer org. The project does not declare it and Glade installs no object
// for it: the compiler and queries see it where a native row shows it.
const OutboundTemplateViewName = "OutboundEngagementTmplView"

// OutboundTemplateViewDefinition returns the captured describe of the view
// (outbound_template_stock_view_static/describe/org.tsv). Nothing on it is
// writable.
func OutboundTemplateViewDefinition() ObjectDefinition {
	definition := ObjectDefinition{
		APIName: OutboundTemplateViewName, Label: "Outbound Engagement Template View", PluralLabel: "Outbound Engagement Template View",
		KeyPrefix: "1z9", Fields: make(map[string]Field),
	}
	add := func(name, label string, kind FieldType, display string, length int) {
		definition.Fields[name] = Field{
			APIName: name, Label: label, Type: kind, DisplayType: display, Length: length, IDLookup: kind == FieldID || name == "TemplateName",
			Nillable: BoolFlag(kind != FieldID && kind != FieldBoolean), Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true),
			Accessible: BoolFlag(true), Createable: BoolFlag(false), Updateable: BoolFlag(false),
		}
	}
	add("BusinessArea", "Business Area", FieldPicklist, "PICKLIST", 255)
	add("ExternalId", "Managed Using Standard Designer", FieldString, "STRING", 255)
	add("IconUrl", "Icon", FieldString, "URL", 255)
	add("Id", "Outbound Engagement Template View ID", FieldID, "ID", 18)
	add("IsCustomTemplate", "Custom Template", FieldBoolean, "BOOLEAN", 0)
	add("Purpose", "Purpose", FieldString, "STRING", 255)
	add("SourcePath", "Source Path", FieldString, "STRING", 255)
	add("Status", "Status", FieldPicklist, "PICKLIST", 255)
	add("TargetName", "Target Name", FieldString, "STRING", 255)
	add("TargetType", "Target Type", FieldPicklist, "PICKLIST", 255)
	add("TemplateCategory", "Template Category", FieldPicklist, "PICKLIST", 255)
	add("TemplateDescription", "Template Description", FieldString, "STRING", 255)
	add("TemplateDeveloperName", "Template Developer Name", FieldString, "STRING", 255)
	add("TemplateName", "Template Name", FieldString, "STRING", 255)
	add("TemplateSubcategory", "Template Subcategory", FieldPicklist, "PICKLIST", 255)
	add("TemplateType", "Template Type", FieldPicklist, "PICKLIST", 255)
	add("UsageType", "Usage Type", FieldPicklist, "PICKLIST", 255)
	return definition
}

// outboundTemplateViewRow is one stock template of the view. Every other field
// is the same on all of them; see OutboundTemplateViewRecords.
type outboundTemplateViewRow struct{ developerName, name, category, purpose, description string }

// The stock templates in the order of their ids.
var outboundTemplateViewRows = []outboundTemplateViewRow{
	{"ReferralFriendCompletesFirstPurchaseStageFriendSms", "First Purchase Stage Friend SMS Template", "Event", "Sends an SMS to inform a friend about their reward for completing a purchase.", "SMS template for the First Purchase stage (Friend audience)."},
	{"ReferralPromotionLaunchSms", "Referral Promotion Launch SMS Template", "Segment", "Sends an SMS to invite advocates to join the referral program.", "SMS template for the Referral Promotion Launch stage."},
	{"ReferralFriendSignsUpStageFriendSms", "Friend Signs Up Stage Friend SMS Template", "Event", "Sends an SMS to thank a friend for signing up as a new customer.", "SMS template for the Friend Signs Up stage (Friend audience)."},
	{"ReferralAdvocateRefersFriendStageAdvocateEmail", "Advocate Refers Friend Stage Advocate Email Template", "Event", "Advocate Refers Friend Stage Advocate Template Purpose", "Advocate Refers Friend Stage Advocate Template"},
	{"ReferralAdvocateJoinsPromotion", "Advocate Joins Promotion Template Label", "Event", "Advocate Joins Promotion Template Purpose", "Advocate Joins Promotion Template Description"},
	{"ReferralAdvocateRefersFriendStageFriendSms", "Advocate Refers Friend Stage Friend SMS Template", "Event", "Sends an SMS to a referred friend with the referral code.", "SMS template for the Advocate Refers Friend stage (Friend audience)."},
	{"ReferralAdvocateRefersFriendStageFriendEmail", "Advocate Refers Friend Stage Friend Email Template", "Event", "Advocate Refers Friend Stage Friend Email Template Purpose", "Advocate Refers Friend Stage Friend Email Template"},
	{"ReferralFriendSignsUpStageAdvocateSms", "Friend Signs Up Stage Advocate SMS Template", "Event", "Sends an SMS to inform an advocate that their friend signed up.", "SMS template for the Friend Signs Up stage (Advocate audience)."},
	{"ReferralFriendSignsUpStageAdvocateEmail", "Friend Signs Up Stage Advocate Email Template", "Event", "Friend Signs Up Stage Advocate Email Template Purpose", "Friend Signs Up Stage Advocate Email Template"},
	{"ReferralFriendCompletesFirstPurchaseStageFriendEmail", "Friend Completes First Purchase Stage Friend Email Template", "Event", "Friend Completes First Purchase Stage Friend Email Template Purpose", "Friend Completes First Purchase Stage Friend Email Template"},
	{"ReferralFriendCompletesFirstPurchaseStageAdvocateSms", "First Purchase Stage Advocate SMS Template", "Event", "Sends an SMS to inform an advocate that their friend completed a purchase.", "SMS template for the First Purchase stage (Advocate audience)."},
	{"ReferralFriendCompletesFirstPurchaseStageAdvocateEmail", "Friend Completes First Purchase Stage Advocate Email Template", "Event", "Friend Completes First Purchase Stage Advocate Email Template Purpose", "Friend Completes First Purchase Stage Advocate Email Template"},
	{"ReferralFriendSignsUpStageFriendEmail", "Friend Signs Up Stage Friend Email Template", "Event", "Friend Signs Up Stage Friend Email Template Purpose", "Friend Signs Up Stage Friend Email Template"},
	{"ReferralAdvocateJoinsPromotionSms", "Advocate Joins Promotion SMS Template", "Event", "Sends an SMS to thank an advocate for joining the referral program.", "SMS template for the Advocate Joins Promotion stage."},
	{"ReferralAdvocateRefersFriendStageAdvocateSms", "Advocate Refers Friend Stage Advocate SMS Template", "Event", "Sends an SMS to inform advocates about their referral reward.", "SMS template for the Advocate Refers Friend stage (Advocate audience)."},
}

// OutboundTemplateViewRecords returns the field values of the stock templates
// in id order, without the ids. Fields that hold no value are null.
func OutboundTemplateViewRecords() []map[string]Value {
	records := make([]map[string]Value, 0, len(outboundTemplateViewRows))
	for _, row := range outboundTemplateViewRows {
		records = append(records, map[string]Value{
			"BusinessArea": StringValue("OfferManagement"), "ExternalId": StringValue(row.developerName + "_Implicit"),
			"IconUrl": StringValue("standard:thanks"), "IsCustomTemplate": BooleanValue(false), "Purpose": StringValue(row.purpose),
			"SourcePath": NullValue(), "Status": NullValue(), "TargetName": NullValue(), "TargetType": StringValue("Implicit"),
			"TemplateCategory": StringValue(row.category), "TemplateDescription": StringValue(row.description),
			"TemplateDeveloperName": StringValue(row.developerName), "TemplateName": StringValue(row.name),
			"TemplateSubcategory": NullValue(), "TemplateType": StringValue("Campaign"), "UsageType": StringValue("ReferralMarketing"),
		})
	}
	return records
}
