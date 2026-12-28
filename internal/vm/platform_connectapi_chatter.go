package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) connectAPIChatterUsersGetFollowings(args []Value) (Value, error) {
	if len(args) < 2 || len(args) > 5 {
		return Null, fmt.Errorf("ConnectApi.ChatterUsers.getFollowings expects 2-5 arguments")
	}
	if vm.testContext != nil && vm.testContext.SeeAllDataSet && !vm.testContext.SeeAllData {
		return Null, newExceptionError("UnsupportedOperationException", "ConnectApi.ChatterUsers.getFollowings requires SeeAllData=true in local tests")
	}
	pageURL := "/services/data/vXX.X/chatter/users/" + scalarText(args[1]) + "/following"
	query := ""
	if len(args) >= 3 {
		if args[2].Kind == ValueString {
			if len(args) == 5 && args[4].Kind == ValueInt && args[4].Int > 0 {
				query = "?pageSize=" + fmt.Sprint(args[4].Int) + "&filterType=" + args[2].Text
			} else if len(args) >= 4 && args[3].Kind == ValueInt && args[3].Int > 0 {
				query = "?page=" + fmt.Sprint(args[3].Int) + "&filterType=" + args[2].Text
			} else {
				query = "?filterType=" + args[2].Text
			}
		} else if args[2].Kind == ValueInt {
			if len(args) == 4 && args[3].Kind == ValueInt && args[3].Int > 0 {
				query = "?pageSize=" + fmt.Sprint(args[3].Int)
			} else if args[2].Int > 0 {
				query = "?page=" + fmt.Sprint(args[2].Int)
			}
		}
	}
	pageURL += query
	page := Object("ConnectApi.FollowingPage")
	page.Fields["currentPageUrl"] = String(pageURL)
	page.Fields["following"] = typedList("List<ConnectApi.Subscription>")
	page.Fields["total"] = Int(0)
	return page, nil
}

func (vm *VM) connectAPIChatterPostFeedElement(args []Value) (Value, error) {
	if len(args) < 2 || len(args) > 4 {
		return Null, fmt.Errorf("ConnectApi.ChatterFeeds.postFeedElement expects 2-4 arguments")
	}
	if len(args) == 2 {
		if value, handled, err := vm.postConnectAPIChatterFile(args[0], args[1]); handled {
			return value, err
		}
		if value, handled, err := vm.postConnectAPIRecordFeed(args[0], args[1]); handled {
			return value, err
		}
	}
	if len(args) == 4 {
		if value, handled, err := vm.postConnectAPIRecordFeedText(args[0], args[1], args[2], args[3]); handled {
			return value, err
		}
	}
	if feedItem, ok, err := vm.insertConnectAPIChatterFeedItem(args[1]); err != nil {
		return Null, err
	} else if ok {
		elementType, _ := objectFieldFold(args[1], "feedElementType")
		if len(args) == 2 && strings.EqualFold(args[1].Type, "ConnectApi.FeedItemInput") && strings.EqualFold(elementType.Text, "FeedItem") {
			return vm.postedConnectAPIFeedItem(feedItem, args[1]), nil
		}
		result := Object("ConnectApi.FeedElement")
		result.Fields["id"] = databaseResultIDValue(feedItem.ID)
		result.Fields["url"] = String("/services/data/vXX.X/connect/feed-elements/" + string(feedItem.ID))
		result.Fields["body"] = connectAPIChatterOutputBody(args[1])
		return result, nil
	}
	result := Object("ConnectApi.FeedElement")
	result.Fields["id"] = String("0D5000000000001")
	result.Fields["url"] = String("/services/data/vXX.X/connect/feed-elements/0D5000000000001")
	return result, nil
}

func (vm *VM) postConnectAPIChatterFile(community, input Value) (Value, bool, error) {
	if !connectAPIInternalFeedCommunity(community) || !strings.EqualFold(input.Type, "ConnectApi.FeedItemInput") {
		return Null, false, nil
	}
	capabilities, _ := objectFieldFold(input, "capabilities")
	files, found := objectFieldFold(capabilities, "files")
	if !found || files.Kind == ValueNull {
		return Null, false, nil
	}
	subject, _ := objectFieldFold(input, "subjectId")
	parentID := storage.ID(scalarText(subject))
	if vm.connectAPIRecordFeedObject(string(parentID)) != "Account" {
		return Null, false, nil
	}
	unsupported := newExceptionError("UnsupportedOperationException", "Local Chatter file posts require plain text and a single existing ContentDocument")
	for name, capability := range capabilities.Fields {
		if !strings.EqualFold(name, "files") && capability.Kind != ValueNull {
			return Null, true, unsupported
		}
	}
	for _, name := range []string{"attachment", "isBookmarkedByCurrentUser", "originalFeedElementId", "originalFeedItemId", "visibility"} {
		if value, found := objectFieldFold(input, name); found && value.Kind != ValueNull {
			return Null, true, unsupported
		}
	}
	feedType, _ := objectFieldFold(input, "feedElementType")
	if feedType.Kind != ValueNull && !enumValuesEqual(feedType, Value{Kind: ValueObject, Type: "ConnectApi.FeedElementType", Text: "FeedItem"}) {
		return Null, true, unsupported
	}
	body, _ := objectFieldFold(input, "body")
	segments, _ := objectFieldFold(body, "messageSegments")
	for _, segment := range segments.Coll.GetList() {
		if !strings.EqualFold(segment.Type, "ConnectApi.TextSegmentInput") {
			return Null, true, unsupported
		}
	}
	bodyText := connectAPIChatterMessageBody(body)
	items, _ := objectFieldFold(files, "items")
	if strings.TrimSpace(bodyText) == "" || len(items.Coll.GetList()) != 1 || !strings.EqualFold(items.Coll.GetList()[0].Type, "ConnectApi.FileIdInput") {
		return Null, true, unsupported
	}
	item := items.Coll.GetList()[0]
	operation, _ := objectFieldFold(item, "operationType")
	if operation.Kind != ValueNull && !enumValuesEqual(operation, Value{Kind: ValueObject, Type: "ConnectApi.OperationType", Text: "Add"}) {
		return Null, true, unsupported
	}
	id, _ := objectFieldFold(item, "id")
	documentID := scalarText(id)
	if !connectAPIWellFormedID(documentID) {
		return Null, true, unsupported
	}
	if strings.HasPrefix(documentID, storage.StandardKeyPrefix("ContentVersion")) {
		return Null, true, newExceptionError("ConnectApi.ConnectApiException", documentID+" value(s) does not refer to a content document.")
	}
	parentID, err := vm.connectAPIRecordFeedPostParent("Account", parentID)
	if err != nil {
		return Null, true, err
	}
	document, found := vm.findOrgRecord("ContentDocument", storage.ID(documentID))
	if !found || !vm.ownsConnectAPIChatterDocument(document) {
		return Null, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
	}
	version, found := vm.findOrgRecord("ContentVersion", storageIDFromValueOrString(document, "LatestPublishedVersionId"))
	if !found || version.System.IsDeleted || version.System.HiddenFromSOQL ||
		!storage.IDsEqual(document.ID, storageIDFromValueOrString(version, "ContentDocumentId")) {
		return Null, true, newExceptionError("ConnectApi.NotFoundException", "Resource not found.")
	}
	post, err := vm.insertConnectAPIChatterFilePost(parentID, bodyText, version.ID)
	if err != nil {
		return Null, true, err
	}
	result := vm.connectAPIRecordFeedElement(parentID, post)
	result.Fields["capabilities"] = connectAPIChatterFileCapabilities(document.ID, version)
	return result, true, nil
}

func (vm *VM) ownsConnectAPIChatterDocument(document storage.Record) bool {
	userID := vm.currentUserID()
	if userID == "" {
		userID = storage.DefaultUserID
	}
	return !document.System.IsDeleted && !document.System.HiddenFromSOQL &&
		storage.IDsEqual(document.System.OwnerID, storage.ID(userID))
}

func (vm *VM) insertConnectAPIChatterFilePost(parentID storage.ID, body string, versionID storage.ID) (storage.Record, error) {
	storage.EnsureStandardObject(vm.Org, "FeedItem")
	storage.EnsureStandardObject(vm.Org, "FeedAttachment")
	rollback := vm.beginDMLRollbackPoint(true, false)
	defer vm.finishDMLRollbackPoint(rollback)
	engine := vm.newDMLEngine(&Result{})
	post := engine.Insert([]storage.Record{{Object: "FeedItem", Fields: map[string]storage.Value{
		"ParentId":   storage.IDValue(parentID),
		"Body":       storage.StringValue(body),
		"Type":       storage.StringValue("ContentPost"),
		"IsRichText": storage.BooleanValue(false),
	}}})[0]
	failure := post
	if post.Success {
		failure = engine.Insert([]storage.Record{{Object: "FeedAttachment", Fields: map[string]storage.Value{
			"FeedEntityId": storage.IDValue(post.ID),
			"Type":         storage.StringValue("Content"),
			"RecordId":     storage.IDValue(versionID),
		}}})[0]
		if failure.Success {
			return vm.Org.Objects["FeedItem"].Records[post.ID], nil
		}
	}
	if err := vm.restoreDMLRollbackPoint(rollback); err != nil {
		return storage.Record{}, err
	}
	return storage.Record{}, newExceptionError("DmlException", failure.Error)
}

func (vm *VM) connectAPIChatterStoredFileCapabilities(feedID storage.ID) (Value, bool) {
	var versionID storage.ID
	for _, attachment := range vm.Org.Objects["FeedAttachment"].Records {
		if attachment.System.IsDeleted || attachment.System.HiddenFromSOQL ||
			!storage.IDsEqual(feedID, storageIDFromValueOrString(attachment, "FeedEntityId")) {
			continue
		}
		if versionID != "" || !storageStringValueEquals(attachment.Fields["Type"], "Content") {
			return Null, false
		}
		versionID = storageIDFromValueOrString(attachment, "RecordId")
		if versionID == "" {
			return Null, false
		}
	}
	version, found := vm.findOrgRecord("ContentVersion", versionID)
	if !found || version.System.IsDeleted || version.System.HiddenFromSOQL {
		return Null, false
	}
	document, found := vm.findOrgRecord("ContentDocument", storageIDFromValueOrString(version, "ContentDocumentId"))
	if !found || !vm.ownsConnectAPIChatterDocument(document) {
		return Null, false
	}
	return connectAPIChatterFileCapabilities(document.ID, version), true
}

func connectAPIChatterFileCapabilities(documentID storage.ID, version storage.Record) Value {
	content := Object("ConnectApi.Content")
	content.Fields["id"] = String(storage.ID18(string(documentID)))
	content.Fields["versionId"] = String(storage.ID18(string(version.ID)))
	content.Fields["title"] = String(recordFieldString(version, "Title"))
	content.Fields["fileExtension"] = String(recordFieldString(version, "FileExtension"))
	items := typedList("List<ConnectApi.Content>")
	items.SetList(append(items.Coll.GetList(), content))
	files := Object("ConnectApi.FilesCapability")
	files.Fields["items"] = items
	capabilities := Object("ConnectApi.FeedElementCapabilities")
	capabilities.Fields["files"] = files
	return capabilities
}

func (vm *VM) connectAPIChatterPostCommentToFeedElement(args []Value) (Value, error) {
	if len(args) != 3 && len(args) != 4 {
		return Null, fmt.Errorf("ConnectApi.ChatterFeeds.postCommentToFeedElement expects 3-4 arguments")
	}
	feedElementID := strings.TrimSpace(scalarText(args[1]))
	if feedElementID == "" {
		if len(args) == 3 && args[2].Kind == ValueString && connectAPIInternalFeedCommunity(args[0]) {
			return Null, newExceptionError("ConnectApi.ConnectApiException", "Parameter required: feedElementId")
		}
		return Null, newExceptionError("ConnectApi.ConnectApiException", "The feedElementId parameter must be non-empty.")
	}
	body, ok := connectAPIChatterCommentBodyInput(args[2])
	if !ok {
		return Null, newExceptionError("ConnectApi.ConnectApiException", "The comment body parameter is required.")
	}
	if connectAPIChatterInvalidMention(body) {
		return Null, newExceptionError("ConnectApi.ConnectApiException", "Only user and group IDs may be used in inline mentions.")
	}
	bodyText := connectAPIChatterMessageBody(body)
	segments, hasSegments := objectFieldFold(body, "messageSegments")
	if !hasSegments || segments.Kind != ValueList || len(segments.Coll.GetList()) == 0 {
		return Null, newExceptionError("ConnectApi.ConnectApiException", "The comment body parameter must be non-empty.")
	}
	if bodyText == "" {
		// A mention-only comment has no plain text but is still a valid Chatter body.
		bodyText = " "
	}
	var recordFeed storage.Record
	if len(args) == 3 && args[2].Kind == ValueString && connectAPIInternalFeedCommunity(args[0]) {
		feed, handled, err := vm.connectAPIRecordFeedRecord(args[1])
		if err != nil {
			return Null, err
		}
		if handled {
			recordFeed = feed
			feedElementID = string(feed.ID)
		}
	}
	if vm == nil || vm.Org == nil {
		comment := Object("ConnectApi.Comment")
		comment.Fields["id"] = String("0D7000000000001")
		comment.Fields["body"] = connectAPIChatterOutputMessageBody(body)
		return comment, nil
	}
	if recordFeed.ID == "" {
		if feed, known := vm.findOrgRecord("FeedItem", storage.ID(feedElementID)); known {
			parentID := storage.ID(storageValueIDText(feed.Fields["ParentId"]))
			if object := vm.connectAPIRecordFeedObject(string(parentID)); object != "" {
				if err := vm.requireVisibleConnectAPIRecordFeedItem(object, parentID, feed); err != nil {
					return Null, err
				}
			}
		} else {
			vm.ensureConnectAPIChatterParent(feedElementID)
		}
	}
	storage.EnsureStandardObject(vm.Org, "FeedComment")
	engine := vm.newDMLEngine(&Result{})
	results := engine.Insert([]storage.Record{{
		Object: "FeedComment",
		Fields: map[string]storage.Value{
			"FeedItemId":  storage.IDValue(storage.ID(feedElementID)),
			"CommentBody": storage.StringValue(bodyText),
			"CommentType": storage.StringValue("TextComment"),
		},
	}})
	if len(results) != 1 || !results[0].Success {
		message := "ConnectApi.ChatterFeeds.postCommentToFeedElement failed to create FeedComment"
		if len(results) == 1 && results[0].Error != "" {
			message = results[0].Error
		}
		return Null, newExceptionError("DmlException", message)
	}
	if recordFeed.ID != "" {
		return vm.connectAPIRecordFeedComment(results[0].ID, bodyText), nil
	}
	comment := Object("ConnectApi.Comment")
	comment.Fields["id"] = databaseResultIDValue(results[0].ID)
	comment.Fields["body"] = connectAPIChatterOutputMessageBody(body)
	return comment, nil
}

func connectAPIChatterCommentBodyInput(input Value) (Value, bool) {
	if input.Kind == ValueString {
		if strings.TrimSpace(input.Text) == "" {
			return Null, false
		}
		segment := Object("ConnectApi.TextSegmentInput")
		segment.Fields["text"] = input
		body := Object("ConnectApi.MessageBodyInput")
		body.Fields["messageSegments"] = List(segment)
		return body, true
	}
	if input.Kind != ValueObject {
		return Null, false
	}
	body, ok := objectFieldFold(input, "body")
	if !ok || body.Kind != ValueObject {
		return Null, false
	}
	return body, true
}

func (vm *VM) insertConnectAPIChatterFeedItem(input Value) (storage.Record, bool, error) {
	if vm == nil || vm.Org == nil || input.Kind != ValueObject {
		return storage.Record{}, false, nil
	}
	subject, subjectOK := objectFieldFold(input, "subjectId")
	body, bodyOK := objectFieldFold(input, "body")
	if !subjectOK || !bodyOK || subject.Kind == ValueNull || body.Kind == ValueNull {
		return storage.Record{}, false, nil
	}
	parentID := scalarText(subject)
	if strings.EqualFold(strings.TrimSpace(parentID), "me") {
		parentID = vm.currentUserID()
		if parentID == "" {
			parentID = storage.DefaultUserID
		}
	}
	if strings.TrimSpace(parentID) == "" {
		return storage.Record{}, false, nil
	}
	if invalidMention := connectAPIChatterInvalidMention(body); invalidMention {
		return storage.Record{}, false, newExceptionError("ConnectApi.ConnectApiException", "Only user and group IDs may be used in inline mentions.")
	}
	bodyText := connectAPIChatterMessageBody(body)
	segments, hasSegments := objectFieldFold(body, "messageSegments")
	if !hasSegments || segments.Kind != ValueList || len(segments.Coll.GetList()) == 0 {
		return storage.Record{}, false, nil
	}
	if bodyText == "" {
		// A mention-only post has no plain text but is still a valid Chatter body.
		bodyText = " "
	}
	if object := vm.connectAPIRecordFeedObject(parentID); object != "" {
		id, err := vm.connectAPIRecordFeedPostParent(object, storage.ID(parentID))
		if err != nil {
			return storage.Record{}, false, err
		}
		parentID = string(id)
	} else {
		vm.ensureConnectAPIChatterParent(parentID)
	}
	stored, err := vm.insertConnectAPIChatterTextPost(storage.ID(parentID), bodyText, nil)
	return stored, err == nil, err
}

func (vm *VM) insertConnectAPIChatterTextPost(parentID storage.ID, bodyText string, segments []storage.FeedItemBodySegment) (storage.Record, error) {
	storage.EnsureStandardObject(vm.Org, "FeedItem")
	engine := vm.newDMLEngine(&Result{})
	results := engine.Insert([]storage.Record{{
		Object:               "FeedItem",
		FeedItemBodySegments: segments,
		Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(parentID),
			"Body":     storage.StringValue(bodyText),
			"Type":     storage.StringValue("TextPost"),
		},
	}})
	if len(results) != 1 {
		return storage.Record{}, fmt.Errorf("ConnectApi.ChatterFeeds.postFeedElement failed to create FeedItem")
	}
	if !results[0].Success {
		if results[0].Error != "" {
			return storage.Record{}, newExceptionError("DmlException", results[0].Error)
		}
		return storage.Record{}, newExceptionError("DmlException", "ConnectApi.ChatterFeeds.postFeedElement failed to create FeedItem")
	}
	stored, ok := vm.Org.Objects["FeedItem"].Records[results[0].ID]
	if !ok {
		stored = storage.Record{Object: "FeedItem", ID: results[0].ID}
	}
	return stored, nil
}

func connectAPIChatterInvalidMention(body Value) bool {
	segments, ok := objectFieldFold(body, "messageSegments")
	if !ok || segments.Kind != ValueList {
		return false
	}
	for _, segment := range segments.Coll.GetList() {
		if segment.Kind != ValueObject || !strings.HasSuffix(strings.ToLower(segment.Type), "mentionsegmentinput") {
			continue
		}
		id, ok := objectFieldFold(segment, "id")
		if !ok {
			continue
		}
		value := scalarText(id)
		if len(value) < 3 || (value[:3] != "005" && value[:3] != "0F9") {
			return true
		}
	}
	return false
}

func (vm *VM) ensureConnectAPIChatterParent(parentID string) {
	if vm == nil || vm.Org == nil || len(parentID) < 3 {
		return
	}
	objectName, ok := vm.sObjectNameForIDPrefix(parentID[:3])
	if !ok {
		return
	}
	storage.EnsureStandardObject(vm.Org, objectName)
	object := vm.Org.Objects[objectName]
	if _, _, found := storage.LookupRecordByID(object.Records, storage.ID(parentID)); found {
		return
	}
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	object.PutRecord(storage.ID(parentID), storage.Record{Object: objectName, ID: storage.ID(parentID)})
	vm.Org.Objects[objectName] = object
}

func connectAPIChatterMessageBody(body Value) string {
	segments, ok := objectFieldFold(body, "messageSegments")
	if !ok || segments.Kind != ValueList {
		return ""
	}
	var rendered strings.Builder
	for _, segment := range segments.Coll.GetList() {
		if segment.Kind != ValueObject {
			continue
		}
		if text, ok := objectFieldFold(segment, "text"); ok && text.Kind == ValueString {
			rendered.WriteString(text.Text)
			continue
		}
		tag := connectAPIChatterMarkupTag(segment)
		if tag == "" {
			continue
		}
		if strings.HasSuffix(strings.ToLower(segment.Type), "markupendsegmentinput") {
			rendered.WriteString("</" + tag + ">")
		} else {
			rendered.WriteString("<" + tag + ">")
		}
	}
	return rendered.String()
}

func connectAPIChatterOutputBody(input Value) Value {
	body, ok := objectFieldFold(input, "body")
	if !ok || body.Kind != ValueObject {
		return Null
	}
	return connectAPIChatterOutputMessageBody(body)
}

func connectAPIChatterOutputMessageBody(body Value) Value {
	segments, ok := objectFieldFold(body, "messageSegments")
	if !ok || segments.Kind != ValueList {
		return Null
	}
	out := Object("ConnectApi.FeedBody")
	outSegments := make([]Value, 0, len(segments.Coll.GetList()))
	for _, segment := range segments.Coll.GetList() {
		if segment.Kind != ValueObject {
			continue
		}
		switch {
		case strings.HasSuffix(strings.ToLower(segment.Type), "textsegmentinput"):
			if text, ok := objectFieldFold(segment, "text"); ok && text.Kind == ValueString {
				outSegments = append(outSegments, connectAPIChatterOutputTextSegments(text.Text)...)
			}
		case strings.HasSuffix(strings.ToLower(segment.Type), "mentionsegmentinput"):
			if id, ok := objectFieldFold(segment, "id"); ok {
				reference := Object("ConnectApi.Reference")
				reference.Fields["id"] = id
				mention := Object("ConnectApi.MentionSegment")
				mention.Fields["record"] = reference
				outSegments = append(outSegments, mention)
			}
		case strings.HasSuffix(strings.ToLower(segment.Type), "hashtagsegmentinput"):
			if tag, ok := objectFieldFold(segment, "tag"); ok {
				hashtag := Object("ConnectApi.HashtagSegment")
				hashtag.Fields["tag"] = tag
				outSegments = append(outSegments, hashtag)
			}
		case strings.HasSuffix(strings.ToLower(segment.Type), "linksegmentinput"):
			if url, ok := objectFieldFold(segment, "url"); ok {
				link := Object("ConnectApi.LinkSegment")
				link.Fields["url"] = url
				outSegments = append(outSegments, link)
			}
		case strings.HasSuffix(strings.ToLower(segment.Type), "markupbeginsegmentinput"):
			if markup, ok := objectFieldFold(segment, "markupType"); ok {
				begin := Object("ConnectApi.MarkupBeginSegment")
				begin.Fields["markupType"] = markup
				outSegments = append(outSegments, begin)
			}
		case strings.HasSuffix(strings.ToLower(segment.Type), "markupendsegmentinput"):
			if markup, ok := objectFieldFold(segment, "markupType"); ok {
				end := Object("ConnectApi.MarkupEndSegment")
				end.Fields["markupType"] = markup
				outSegments = append(outSegments, end)
			}
		}
	}
	out.Fields["messageSegments"] = List(outSegments...)
	return out
}

func connectAPIChatterOutputTextSegments(text string) []Value {
	segments := make([]Value, 0, 3)
	for len(text) > 0 {
		urlStart, urlEnd := connectAPIChatterURLRange(text)
		hashtagStart, hashtagEnd := connectAPIChatterHashtagRange(text)
		start, end, kind := -1, -1, ""
		if urlStart >= 0 && (hashtagStart < 0 || urlStart < hashtagStart) {
			start, end, kind = urlStart, urlEnd, "url"
		} else if hashtagStart >= 0 {
			start, end, kind = hashtagStart, hashtagEnd, "hashtag"
		}
		if start < 0 {
			segments = append(segments, connectAPIChatterTextSegment(text))
			break
		}
		if start > 0 {
			segments = append(segments, connectAPIChatterTextSegment(text[:start]))
		}
		if kind == "url" {
			link := Object("ConnectApi.LinkSegment")
			link.Fields["url"] = String(text[start:end])
			segments = append(segments, link)
		} else {
			hashtag := Object("ConnectApi.HashtagSegment")
			hashtag.Fields["tag"] = String(text[start+1 : end])
			segments = append(segments, hashtag)
		}
		text = text[end:]
	}
	return segments
}

func connectAPIChatterTextSegment(text string) Value {
	segment := Object("ConnectApi.TextSegment")
	segment.Fields["text"] = String(text)
	return segment
}

func connectAPIChatterURLRange(text string) (int, int) {
	start := strings.Index(text, "http://")
	secureStart := strings.Index(text, "https://")
	if start < 0 || (secureStart >= 0 && secureStart < start) {
		start = secureStart
	}
	if start < 0 {
		return -1, -1
	}
	end := start
	for end < len(text) && !strings.ContainsRune(" \t\r\n<>,", rune(text[end])) {
		end++
	}
	return start, end
}

func connectAPIChatterHashtagRange(text string) (int, int) {
	for offset := 0; offset < len(text); {
		index := strings.IndexByte(text[offset:], '#')
		if index < 0 {
			return -1, -1
		}
		start := offset + index
		if start+1 < len(text) && isConnectAPIChatterWord(text[start+1]) {
			end := start + 1
			for end < len(text) && isConnectAPIChatterWord(text[end]) {
				end++
			}
			return start, end
		}
		offset = start + 1
	}
	return -1, -1
}

func isConnectAPIChatterWord(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9' || value == '_'
}

func connectAPIChatterMarkupTag(segment Value) string {
	markup, ok := objectFieldFold(segment, "markupType")
	if !ok {
		return ""
	}
	name := strings.ToLower(strings.TrimSpace(markup.Text))
	switch name {
	case "bold":
		return "b"
	case "code":
		return "code"
	case "italic":
		return "i"
	case "listitem":
		return "li"
	case "orderedlist":
		return "ol"
	case "paragraph":
		return "p"
	case "strikethrough":
		return "s"
	case "underline":
		return "u"
	case "unorderedlist":
		return "ul"
	default:
		return ""
	}
}

func (vm *VM) connectAPIChatterPostFeedElementBatch(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.ChatterFeeds.postFeedElementBatch expects 2 arguments")
	}
	results := typedList("List<ConnectApi.BatchResult>")
	result := Object("ConnectApi.BatchResult")
	result.Fields["id"] = String("0D5000000000001")
	result.Fields["url"] = String("/services/data/vXX.X/connect/feed-elements/0D5000000000001")
	result.Fields["isSuccess"] = Bool(true)
	result.Fields["statusCode"] = String("CREATED")
	results.SetList(append(results.Coll.GetList(), result))
	return results, nil
}

func (vm *VM) connectAPIChatterUpdateComment(args []Value) (Value, error) {
	if len(args) != 3 {
		return Null, fmt.Errorf("ConnectApi.ChatterFeeds.updateComment expects 3 arguments")
	}
	comment := Object("ConnectApi.Comment")
	comment.Fields["id"] = String("0D7000000000001")
	comment.Fields["url"] = String("/services/data/vXX.X/connect/comments/0D7000000000001")
	return comment, nil
}

func (vm *VM) connectAPIChatterGetComment(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.ChatterFeeds.getComment expects 2 arguments")
	}
	comment := Object("ConnectApi.Comment")
	comment.Fields["id"] = String("0D7000000000001")
	comment.Fields["url"] = String("/services/data/vXX.X/connect/comments/0D7000000000001")
	return comment, nil
}

func (vm *VM) connectAPIChatterUsersSetPhoto(args []Value) (Value, error) {
	if len(args) < 3 || len(args) > 4 {
		return Null, fmt.Errorf("ConnectApi.ChatterUsers.setPhoto expects 3-4 arguments")
	}
	photo := Object("ConnectApi.Photo")
	photo.Fields["id"] = String(scalarText(args[1]))
	return photo, nil
}

func (vm *VM) connectAPIChatterUsersGetReputation(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.ChatterUsers.getReputation expects 2 arguments")
	}
	rep := Object("ConnectApi.Reputation")
	rep.Fields["id"] = String(scalarText(args[1]))
	return rep, nil
}
