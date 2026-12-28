package vm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

const connectAPIRecordFeedNoAccess = "Insufficient Privileges: You do not have the level of access necessary to perform the operation you requested. Please contact the owner of the record or your administrator if access is necessary."

func connectAPIInternalFeedCommunity(value Value) bool {
	return value.Kind == ValueNull || value.Kind == ValueString && value.Text == "internal"
}

func (vm *VM) connectAPIRecordFeedObject(subject string) string {
	if len(subject) < 3 {
		return ""
	}
	for _, object := range []string{"Account", "Case", "Opportunity"} {
		prefix := storage.StandardKeyPrefix(object)
		if vm.Org != nil {
			if local := vm.Org.Objects[object].Definition.KeyPrefix; local != "" {
				prefix = local
			}
		}
		if strings.HasPrefix(subject, prefix) {
			return object
		}
	}
	return ""
}

func (vm *VM) visibleConnectAPIRecordFeedParent(object string, id storage.ID) (storage.Record, bool, error) {
	if vm.Org == nil {
		return storage.Record{}, false, nil
	}
	if !vm.currentUserObjectPermission(object, "isAccessible") {
		return storage.Record{}, false, newExceptionError("NoAccessException", connectAPIRecordFeedNoAccess)
	}
	_, parent, ok := storage.LookupRecordByID(vm.Org.Objects[object].Records, id)
	if !ok || parent.System.IsDeleted || parent.System.HiddenFromSOQL || !vm.userModeRecordVisible(object, parent, vm.currentUserID()) {
		return storage.Record{}, false, nil
	}
	return parent, true, nil
}

// A visible parent does not grant access to its internal-only posts.
func (vm *VM) visibleConnectAPIRecordFeedItem(record storage.Record) bool {
	if record.System.IsDeleted || record.System.HiddenFromSOQL {
		return false
	}
	if !storageStringValueEquals(record.Fields["Visibility"], "InternalUsers") {
		return true
	}
	switch strings.ToLower(vm.currentUserInfoField("UserType", "")) {
	case "guest", "cspliteportal", "powercustomersuccess", "customersuccess", "powerpartner", "customermanager", "csnexternal":
		return false
	}
	return !vm.profileHasExternalCollaborationLicense(vm.currentUserInfoField("ProfileId", ""))
}

func (vm *VM) connectAPIRecordFeedPostParent(object string, id storage.ID) (storage.ID, error) {
	parent, found, err := vm.visibleConnectAPIRecordFeedParent(object, id)
	if err != nil {
		return "", err
	}
	if !found {
		return "", newExceptionError("ConnectApi.ConnectApiException", "You posted to a group that has been deleted or archived.")
	}
	return parent.ID, nil
}

func (vm *VM) postConnectAPIRecordFeed(community, input Value) (Value, bool, error) {
	if !connectAPIInternalFeedCommunity(community) ||
		input.Kind != ValueObject || !strings.EqualFold(input.Type, "ConnectApi.FeedItemInput") {
		return Null, false, nil
	}
	subject, _ := objectFieldFold(input, "subjectId")
	id := scalarText(subject)
	object := vm.connectAPIRecordFeedObject(id)
	feedType, _ := objectFieldFold(input, "feedElementType")
	defaultAccountKind := object == "Account" && feedType.Kind == ValueNull
	if object == "" || (!defaultAccountKind &&
		!enumValuesEqual(feedType, Value{Kind: ValueObject, Type: "ConnectApi.FeedElementType", Text: "FeedItem"})) {
		return Null, false, nil
	}
	// Rich-text and attached posts use the existing Chatter paths.
	for _, name := range []string{"attachment", "capabilities", "isBookmarkedByCurrentUser", "originalFeedElementId", "originalFeedItemId", "visibility"} {
		if value, found := objectFieldFold(input, name); found && value.Kind != ValueNull {
			return Null, false, nil
		}
	}
	body, _ := objectFieldFold(input, "body")
	segments, _ := objectFieldFold(body, "messageSegments")
	hasMention := false
	for _, segment := range segments.Coll.GetList() {
		if segment.Kind != ValueObject {
			return Null, false, nil
		}
		switch strings.ToLower(segment.Type) {
		case "connectapi.textsegmentinput":
		case "connectapi.mentionsegmentinput":
			target, _ := objectFieldFold(segment, "id")
			if object != "Account" || strings.HasPrefix(scalarText(target), storage.StandardKeyPrefix("CollaborationGroup")) {
				return Null, false, nil
			}
			hasMention = true
		default:
			return Null, false, nil
		}
	}
	parentID, err := vm.connectAPIRecordFeedPostParent(object, storage.ID(id))
	if err != nil {
		return Null, true, err
	}
	var storedSegments []storage.FeedItemBodySegment
	var text string
	if hasMention {
		text, storedSegments, err = vm.connectAPIRecordFeedMentionBody(segments.Coll.GetList())
		if err != nil {
			return Null, true, err
		}
	} else {
		text = connectAPIChatterMessageBody(body)
	}
	if strings.TrimSpace(text) == "" {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "A local "+object+" feed post requires message text.")
	}
	stored, err := vm.insertConnectAPIChatterTextPost(parentID, text, storedSegments)
	if err != nil {
		return Null, true, err
	}
	return vm.connectAPIRecordFeedElement(parentID, stored), true, nil
}

func (vm *VM) connectAPIRecordFeedMentionBody(input []Value) (string, []storage.FeedItemBodySegment, error) {
	var body strings.Builder
	segments := make([]storage.FeedItemBodySegment, 0, len(input))
	for _, segment := range input {
		if strings.EqualFold(segment.Type, "ConnectApi.TextSegmentInput") {
			text, _ := objectFieldFold(segment, "text")
			if text.Kind == ValueString && text.Text != "" {
				body.WriteString(text.Text)
				segments = append(segments, storage.FeedItemBodySegment{Text: text.Text})
			}
			continue
		}
		target, _ := objectFieldFold(segment, "id")
		id := scalarText(target)
		if !strings.HasPrefix(id, storage.StandardKeyPrefix("User")) {
			return "", nil, newExceptionError("ConnectApi.ConnectApiException", "Only user and group IDs may be used in inline mentions.")
		}
		_, user, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(id))
		if !found || user.System.IsDeleted {
			return "", nil, newExceptionError("ConnectApi.ConnectApiException", "Mentioned user does not exist")
		}
		label := "@" + recordFieldString(user, "Name")
		body.WriteString(label)
		segments = append(segments, storage.FeedItemBodySegment{Text: label, UserID: user.ID})
	}
	return body.String(), segments, nil
}

func (vm *VM) postConnectAPIRecordFeedText(community, subject, feedType, text Value) (Value, bool, error) {
	if !connectAPIInternalFeedCommunity(community) ||
		!enumValuesEqual(feedType, Value{Kind: ValueObject, Type: "ConnectApi.FeedElementType", Text: "FeedItem"}) {
		return Null, false, nil
	}
	id := scalarText(subject)
	if strings.EqualFold(id, "me") {
		return Null, false, nil
	}
	if subject.Kind == ValueNull {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "Missing required 'subjectId' parameter.")
	}
	if !connectAPIWellFormedID(id) {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", fmt.Sprintf("Illegal value for parameter: 'subjectId': %s", id))
	}
	object := vm.connectAPIRecordFeedObject(id)
	if object == "" {
		if _, known := vm.sObjectNameForIDPrefix(id[:3]); !known {
			return Null, true, newExceptionError("NoAccessException", connectAPIRecordFeedNoAccess)
		}
		return Null, false, nil
	}
	body := scalarText(text)
	if text.Kind == ValueNull || strings.TrimSpace(body) == "" {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "No attachment found and body is empty. Provide a non-empty 'text' parameter, or a rich input including non-empty message segments. If providing rich JSON/XML input in REST, make sure to include Content-Type header. In multipart REST, include the Content-Type in the part.")
	}
	parent, visible, err := vm.visibleConnectAPIRecordFeedParent(object, storage.ID(id))
	if err != nil {
		return Null, true, err
	}
	if !visible {
		return Null, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
	}
	stored, err := vm.insertConnectAPIChatterTextPost(parent.ID, body, nil)
	if err != nil {
		return Null, true, err
	}
	return vm.connectAPIRecordFeedElement(parent.ID, stored), true, nil
}

func (vm *VM) readConnectAPIRecordFeed(args []Value) (Value, bool, error) {
	if len(args) != 3 || !connectAPIInternalFeedCommunity(args[0]) ||
		!enumValuesEqual(args[1], Value{Kind: ValueObject, Type: "ConnectApi.FeedType", Text: "Record"}) {
		return Null, false, nil
	}
	subject := args[2]
	id := scalarText(subject)
	if subject.Kind == ValueNull {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "Parameter required: subjectId")
	}
	if !connectAPIWellFormedID(id) {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", fmt.Sprintf("Illegal value for parameter: 'subjectId': %s", id))
	}
	object := vm.connectAPIRecordFeedObject(id)
	if object == "" {
		return Null, false, nil
	}
	parent, ok, err := vm.visibleConnectAPIRecordFeedParent(object, storage.ID(id))
	if err != nil {
		return Null, true, err
	}
	if !ok {
		return Null, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
	}
	// Stable newest-first local preview order, with ID breaking ties.
	type timedPost struct {
		record  storage.Record
		created time.Time
	}
	var posts []timedPost
	for _, record := range vm.Org.Objects["FeedItem"].Records {
		if !storage.IDsEqual(storage.ID(storageValueIDText(record.Fields["ParentId"])), parent.ID) ||
			record.Fields["IsRichText"].Boolean ||
			(!storageStringValueEquals(record.Fields["Type"], "TextPost") &&
				(object != "Account" || !storageStringValueEquals(record.Fields["Type"], "ContentPost"))) ||
			!vm.visibleConnectAPIRecordFeedItem(record) {
			continue
		}
		created, _ := time.Parse(time.RFC3339Nano, record.System.CreatedDate)
		posts = append(posts, timedPost{record: record, created: created})
	}
	slices.SortFunc(posts, func(left, right timedPost) int {
		if order := right.created.Compare(left.created); order != 0 {
			return order
		}
		return strings.Compare(string(right.record.ID), string(left.record.ID))
	})
	elements := typedList("List<ConnectApi.FeedElement>")
	for _, post := range posts {
		if item, ok := vm.connectAPIRecordFeedStoredElement(parent.ID, post.record); ok {
			elements.SetList(append(elements.Coll.GetList(), item))
		}
	}
	page := Object("ConnectApi.FeedElementPage")
	page.Fields["elements"] = elements
	return page, true, nil
}

func (vm *VM) connectAPIRecordFeedStoredElement(parentID storage.ID, record storage.Record) (Value, bool) {
	if record.Fields["IsRichText"].Boolean {
		return Null, false
	}
	if storageStringValueEquals(record.Fields["Type"], "TextPost") {
		return vm.connectAPIRecordFeedElement(parentID, record), true
	}
	if vm.connectAPIRecordFeedObject(string(parentID)) == "Account" && storageStringValueEquals(record.Fields["Type"], "ContentPost") {
		if capabilities, ok := vm.connectAPIChatterStoredFileCapabilities(record.ID); ok {
			item := vm.connectAPIRecordFeedElement(parentID, record)
			item.Fields["capabilities"] = capabilities
			return item, true
		}
	}
	return Null, false
}

func (vm *VM) connectAPIRecordFeedElement(parentID storage.ID, record storage.Record) Value {
	text := record.Fields["Body"].String
	body := Object("ConnectApi.FeedBody")
	body.Fields["text"] = String(text)
	segments := typedList("List<ConnectApi.MessageSegment>")
	segments.SetList(vm.connectAPIRecordFeedBodySegments(text, record.FeedItemBodySegments))
	body.Fields["messageSegments"] = segments
	body.Fields["isRichText"] = Bool(false)
	summary := Object("ConnectApi.RecordSummary")
	summary.Fields["id"] = String(storage.ID18(string(parentID)))

	feedType, _, _ := vm.callGeneratedPlatformEnumStaticMember("ConnectApi.FeedElementType", "valueOf", []Value{String("FeedItem")})
	item := Object("ConnectApi.FeedItem")
	item.Fields["id"] = String(storage.ID18(string(record.ID)))
	item.Fields["body"] = body
	item.Fields["parent"] = summary
	item.Fields["feedElementType"] = feedType
	if record.System.CreatedDate != "" {
		item.Fields["createdDate"] = platformScalar("Datetime", record.System.CreatedDate)
	}
	if record.System.LastModifiedDate != "" {
		item.Fields["modifiedDate"] = platformScalar("Datetime", record.System.LastModifiedDate)
	}
	return item
}

func (vm *VM) connectAPIRecordFeedBodySegments(text string, stored []storage.FeedItemBodySegment) []Value {
	// An ordinary Body update invalidates segments that describe an earlier value.
	rest := text
	for _, segment := range stored {
		var matches bool
		rest, matches = strings.CutPrefix(rest, segment.Text)
		if !matches {
			stored = nil
			break
		}
	}
	if len(stored) == 0 || rest != "" {
		stored = []storage.FeedItemBodySegment{{Text: text}}
	}

	segments := make([]Value, 0, len(stored))
	for _, entry := range stored {
		if entry.UserID == "" {
			for _, segment := range connectAPIChatterOutputTextSegments(entry.Text) {
				switch segment.Type {
				case "ConnectApi.TextSegment":
					segment.Fields["type"] = vm.connectAPIRecordFeedSegmentType("Text")
				case "ConnectApi.LinkSegment":
					segment.Fields["type"] = vm.connectAPIRecordFeedSegmentType("Link")
				case "ConnectApi.HashtagSegment":
					segment.Fields["type"] = vm.connectAPIRecordFeedSegmentType("Hashtag")
				}
				segments = append(segments, segment)
			}
			continue
		}
		actor := Object("ConnectApi.ActorWithId")
		actor.Fields["id"] = String(storage.ID18(string(entry.UserID)))
		mention := Object("ConnectApi.MentionSegment")
		mention.Fields["type"] = vm.connectAPIRecordFeedSegmentType("Mention")
		mention.Fields["record"] = actor
		mention.Fields["name"] = String(strings.TrimPrefix(entry.Text, "@"))
		mention.Fields["text"] = String(entry.Text)
		mention.Fields["accessible"] = Bool(true)
		segments = append(segments, mention)
	}
	return segments
}

func (vm *VM) connectAPIRecordFeedSegmentType(name string) Value {
	kind, _, _ := vm.callGeneratedPlatformEnumStaticMember("ConnectApi.MessageSegmentType", "valueOf", []Value{String(name)})
	return kind
}

// Each requested id has its own result, including duplicate ids. Reuse the
// single read so a batch cannot bypass parent or item visibility.
func (vm *VM) readConnectAPIRecordFeedBatch(ids Value) (Value, bool, error) {
	if ids.Kind == ValueNull {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "Parameter required: feedElementIds")
	}
	if ids.Kind != ValueList {
		return Null, false, nil
	}
	items := make([]Value, 0, len(ids.Coll.GetList()))
	for _, id := range ids.Coll.GetList() {
		if id.Kind != ValueString || !connectAPIWellFormedID(id.Text) {
			return Null, false, nil
		}
		element, handled, err := vm.readConnectAPIRecordFeedElement(id)
		if !handled {
			return Null, false, nil
		}
		item := Object("ConnectApi.BatchResult")
		item.Fields["isSuccess"] = Bool(err == nil)
		item.Fields["result"] = element
		item.Fields["error"], item.Fields["errorMessage"], item.Fields["errorTypeName"] = Null, Null, Null
		if err != nil {
			var thrown *apexThrowError
			if !errors.As(err, &thrown) {
				return Null, true, err
			}
			item.Fields["error"] = thrown.value
			item.Fields["errorMessage"] = thrown.value.Fields["message"]
			item.Fields["errorTypeName"] = String(thrown.value.Type)
		}
		items = append(items, item)
	}
	return typedList("List<ConnectApi.BatchResult>", items...), true, nil
}

func (vm *VM) readConnectAPIRecordFeedElement(argument Value) (Value, bool, error) {
	feed, handled, err := vm.connectAPIRecordFeedRecord(argument)
	if err != nil {
		return Null, true, err
	}
	if !handled {
		id := scalarText(argument)
		if !strings.HasPrefix(id, storage.StandardKeyPrefix("FeedItem")) {
			return Null, true, newExceptionError("ConnectApi.ConnectApiException", "Invalid identifier: "+id)
		}
		return Null, false, nil
	}
	parentID := storage.ID(storageValueIDText(feed.Fields["ParentId"]))
	item, ok := vm.connectAPIRecordFeedStoredElement(parentID, feed)
	return item, ok, nil
}

func (vm *VM) connectAPIRecordFeedRecord(argument Value) (storage.Record, bool, error) {
	id := scalarText(argument)
	if argument.Kind == ValueNull {
		return storage.Record{}, true, newExceptionError("ConnectApi.ConnectApiException", "Parameter required: feedElementId")
	}
	if !connectAPIWellFormedID(id) {
		return storage.Record{}, true, newExceptionError("ConnectApi.ConnectApiException", fmt.Sprintf("Illegal value for parameter: 'feedElementId': %s", id))
	}
	if !strings.HasPrefix(id, storage.StandardKeyPrefix("FeedItem")) {
		return storage.Record{}, false, nil
	}
	if vm.Org != nil {
		_, feed, found := storage.LookupRecordByID(vm.Org.Objects["FeedItem"].Records, storage.ID(id))
		if found {
			parentID := storage.ID(storageValueIDText(feed.Fields["ParentId"]))
			object := vm.connectAPIRecordFeedObject(string(parentID))
			if object == "" {
				return storage.Record{}, false, nil
			}
			if err := vm.requireVisibleConnectAPIRecordFeedItem(object, parentID, feed); err != nil {
				return storage.Record{}, true, err
			}
			return feed, true, nil
		}
	}
	return storage.Record{}, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
}

func (vm *VM) requireVisibleConnectAPIRecordFeedItem(object string, parentID storage.ID, feed storage.Record) error {
	_, visible, err := vm.visibleConnectAPIRecordFeedParent(object, parentID)
	if err != nil {
		return err
	}
	if !visible || !vm.visibleConnectAPIRecordFeedItem(feed) {
		return newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
	}
	return nil
}

func (vm *VM) connectAPIRecordFeedComment(id storage.ID, text string) Value {
	body := Object("ConnectApi.FeedBody")
	body.Fields["text"] = String(text)
	segments := typedList("List<ConnectApi.MessageSegment>")
	segments.SetList(connectAPIChatterOutputTextSegments(text))
	body.Fields["messageSegments"] = segments
	comment := Object("ConnectApi.Comment")
	comment.Fields["id"] = String(storage.ID18(string(id)))
	comment.Fields["body"] = body
	comment.Fields["url"] = String("/services/data/v" + vm.connectAPIAPIVersion() + "/connect/comments/" + string(id))
	return comment
}

func (vm *VM) readConnectAPIRecordFeedComment(argument Value) (Value, bool, error) {
	id := scalarText(argument)
	if argument.Kind == ValueNull {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", "Parameter required: commentId")
	}
	if !connectAPIWellFormedID(id) {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", fmt.Sprintf("Illegal value for parameter: 'commentId': %s", id))
	}
	if !strings.HasPrefix(id, storage.StandardKeyPrefix("FeedComment")) {
		return Null, false, nil
	}
	if vm.Org != nil {
		_, comment, found := storage.LookupRecordByID(vm.Org.Objects["FeedComment"].Records, storage.ID(id))
		if found {
			feedID := storageValueIDText(comment.Fields["FeedItemId"])
			_, handled, err := vm.connectAPIRecordFeedRecord(String(feedID))
			if !handled || err != nil {
				return Null, handled, err
			}
			if !comment.System.IsDeleted && !comment.System.HiddenFromSOQL {
				return vm.connectAPIRecordFeedComment(comment.ID, comment.Fields["CommentBody"].String), true, nil
			}
		}
	}
	return Null, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
}

func (vm *VM) readConnectAPIRecordFeedComments(args []Value) (Value, bool, error) {
	if (len(args) != 2 && len(args) != 3) || !connectAPIInternalFeedCommunity(args[0]) {
		return Null, false, nil
	}
	if len(args) == 3 && (args[2].Kind != ValueBool || args[2].Bool) {
		return Null, false, nil
	}
	feed, handled, err := vm.connectAPIRecordFeedRecord(args[1])
	if !handled || err != nil {
		return Null, handled, err
	}
	ids := make([]string, 0)
	records := vm.Org.Objects["FeedComment"].Records
	for id, comment := range records {
		if !comment.System.IsDeleted && !comment.System.HiddenFromSOQL &&
			storage.IDsEqual(storage.ID(storageValueIDText(comment.Fields["FeedItemId"])), feed.ID) {
			ids = append(ids, string(id))
		}
	}
	slices.SortFunc(ids, func(left, right string) int {
		leftComment, rightComment := records[storage.ID(left)], records[storage.ID(right)]
		if order := strings.Compare(leftComment.System.CreatedDate, rightComment.System.CreatedDate); order != 0 {
			return order
		}
		return strings.Compare(left, right)
	})
	items := typedList("List<ConnectApi.Comment>")
	for _, id := range ids {
		record := records[storage.ID(id)]
		items.SetList(append(items.Coll.GetList(), vm.connectAPIRecordFeedComment(record.ID, record.Fields["CommentBody"].String)))
	}
	page := Object("ConnectApi.CommentPage")
	page.Fields["items"] = items
	return page, true, nil
}
