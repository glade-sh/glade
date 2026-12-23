package schema

import "strings"

// appendGeneratedFeedObjects adds <Name>__Feed for each custom object that
// enables feeds: the standard record feed (AccountFeed) with ParentId on the
// custom object. NATIVE custom_feed_object/org.tsv 50.0 62.0 68.0: an org
// without Chatter communities has no Visibility or NetworkScope field, and
// without enableFeeds the type does not exist.
func appendGeneratedFeedObjects(out, objects []Object, seen map[string]bool) []Object {
	for _, object := range objects {
		if !object.EnableFeeds || object.CustomSettingsType != "" || !strings.HasSuffix(strings.ToLower(object.Name), "__c") {
			continue
		}
		name := object.Name[:len(object.Name)-3] + "__Feed"
		if seen[strings.ToLower(name)] {
			continue
		}
		label := object.Label
		if label == "" {
			label = object.Name
		}
		flag := func(value bool) *bool { return &value }
		field := func(name, label, kind string, length int, nullable, defaulted bool) Field {
			return Field{Name: name, Label: label, Type: kind, Length: length, Nillable: flag(nullable), DefaultedOnCreate: flag(defaulted), Createable: flag(false), Updateable: flag(false)}
		}
		lookup := func(name, label, relationship string, nullable, defaulted bool, targets ...string) Field {
			f := field(name, label, "Lookup", 18, nullable, defaulted)
			f.ReferenceTo, f.RelationshipName = targets, relationship
			return f
		}
		parent := lookup("ParentId", "Parent ID", "Parent", false, false, object.Name)
		parent.ChildRelationshipName, parent.DeleteConstraint = "Feeds", "Cascade"
		kind := field("Type", "Feed Item Type", "Picklist", 40, true, false)
		for _, value := range []string{
			"TrackedChange", "UserStatus", "TextPost", "AdvancedTextPost", "LinkPost", "ContentPost", "PollPost", "RypplePost",
			"ProfileSkillPost", "DashboardComponentSnapshot", "ApprovalPost", "CaseCommentPost", "ReplyPost", "EmailMessageEvent",
			"CallLogPost", "ChangeStatusPost", "AttachArticleEvent", "MilestoneEvent", "ActivityEvent", "ChatTranscriptPost",
			"CollaborationGroupCreated", "CollaborationGroupUnarchived", "SocialPost", "QuestionPost", "FacebookPost",
			"BasicTemplateFeedItem", "CreateRecordEvent", "CanvasPost", "AnnouncementPost",
		} {
			kind.PicklistValues = append(kind.PicklistValues, PicklistValue{FullName: value, Label: value, Active: true})
		}
		feed := Object{
			Name: name, Label: "Feed: " + label, PluralLabel: "Feed: " + label,
			GeneratedFeedParent: object.Name,
			Fields: []Field{
				field("Id", "Feed Item ID", "Id", 18, false, true), parent, kind,
				lookup("CreatedById", "Created By ID", "CreatedBy", false, true, "User"),
				field("CreatedDate", "Created Date", "DateTime", 0, false, true),
				field("IsDeleted", "Deleted", "Checkbox", 0, false, true),
				field("LastModifiedDate", "Last Modified Date", "DateTime", 0, false, true),
				field("SystemModstamp", "System Modstamp", "DateTime", 0, false, true),
				field("CommentCount", "Comment Count", "int", 0, false, false),
				field("LikeCount", "Like Count", "int", 0, false, false),
				field("Title", "Title", "Text", 255, true, false),
				field("Body", "Body", "LongTextArea", 10000, true, false),
				field("LinkUrl", "Link URL", "Url", 1000, true, false),
				field("IsRichText", "Is Rich Text", "Checkbox", 0, false, true),
				lookup("RelatedRecordId", "Related Record ID", "", true, false, "ContentVersion", "WorkThanks"),
				lookup("InsertedById", "InsertedBy ID", "InsertedBy", true, false, "User"),
				lookup("BestCommentId", "Best Comment ID", "BestComment", true, false, "FeedComment"),
			},
		}
		for i := range feed.Fields {
			f := &feed.Fields[i]
			filterable, sortable, groupable := true, true, true
			// NATIVE custom_feed_object/org.tsv a_desc 50.0 62.0 68.0.
			if f.Type == "DateTime" {
				groupable = false
			}
			switch f.Name {
			case "Id":
				f.IDLookup = true
			case "Body", "LinkUrl":
				filterable, groupable = false, false
			case "InsertedById", "RelatedRecordId", "Title":
				filterable = false
			}
			f.Filterable, f.Sortable, f.Groupable = flag(filterable), flag(sortable), flag(groupable)
		}
		out = append(out, feed)
		seen[strings.ToLower(name)] = true
	}
	return out
}
