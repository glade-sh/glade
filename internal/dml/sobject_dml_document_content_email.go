package dml

import (
	"maps"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// EmailMessage.Name is readonly and derives from the first 255 characters of
// Subject (Salesforce Object Reference, API 56+). Empty localized subjects are
// kept on their existing path until locale-specific rows are available.
func materializeEmailMessageName(record *storage.Record) {
	if record == nil || !strings.EqualFold(record.Object, "EmailMessage") {
		return
	}
	subject, ok := record.GetField("Subject")
	if !ok || subject.Kind != storage.ValueString || subject.String == "" {
		return
	}
	record.Fields["Name"] = storage.StringValue(truncateRunes(subject.String, 255))
}

func (e *Engine) applyFileInsertDefaults(objectName string, definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil || !strings.EqualFold(objectName, "Document") {
		return
	}
	field, ok := definition.Fields["FolderId"]
	if !ok || !fieldReferencesObject(field, "User") {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if _, ok := record.Fields["FolderId"]; ok {
		return
	}
	if record.ExplicitNulls != nil && record.ExplicitNulls["FolderId"] {
		return
	}
	record.Fields["FolderId"] = storage.IDValue(e.systemUserID())
}

func fieldReferencesObject(field storage.Field, objectName string) bool {
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, objectName) {
			return true
		}
	}
	return false
}

// ContentVersionPrivacyDefault inherits the existing document's setting
// before the ordinary defaults for a new ContentVersion are applied.
func ContentVersionPrivacyDefault(org *storage.OrgState, version storage.Record) (storage.Value, bool) {
	if org == nil {
		return storage.Value{}, false
	}
	documentID := idFromStorageValue(version.Fields["ContentDocumentId"])
	_, document, found := storage.LookupRecordByID(org.Objects["ContentDocument"].Records, documentID)
	if !found {
		return storage.Value{}, false
	}
	return contentDocumentPrivacy(org, document)
}

func contentDocumentPrivacy(org *storage.OrgState, document storage.Record) (storage.Value, bool) {
	if privacy, ok := document.GetField("SharingPrivacy"); ok {
		return privacy, true
	}
	latest, _ := document.GetField("LatestPublishedVersionId")
	_, previous, _ := storage.LookupRecordByID(org.Objects["ContentVersion"].Records, idFromStorageValue(latest))
	return previous.GetField("SharingPrivacy")
}

func (e *Engine) afterInsertContentVersion(version storage.Record) error {
	contentDocumentID := idFromStorageValue(version.Fields["ContentDocumentId"])
	locationID := idFromStorageValue(version.Fields["FirstPublishLocationId"])
	contentDocumentWasCreated := contentDocumentID == ""
	privacy, hasPrivacy := version.GetField("SharingPrivacy")
	if contentDocumentID == "" {
		document := storage.Record{
			Object: "ContentDocument",
			Fields: map[string]storage.Value{
				"Title":                    version.Fields["Title"].Clone(),
				"LatestPublishedVersionId": storage.IDValue(version.ID),
			},
		}
		if hasPrivacy {
			document.Fields["SharingPrivacy"] = privacy
		}
		if size, ok := e.contentDocumentSize(version); ok {
			document.Fields["ContentSize"] = storage.IntegerValue(size)
			document.Fields["ContentSizeLong"] = storage.IntegerValue(size)
		}
		if path, ok := version.Fields["PathOnClient"]; ok {
			extension := fileExtension(path.String)
			setContentFileExtension(&document, extension)
			if fileType := contentDocumentFileType(extension); fileType != "" {
				document.Fields["FileType"] = storage.StringValue(fileType)
			}
		}
		id, err := e.insertPlatformRecord(document)
		if err != nil {
			return err
		}
		contentDocumentID = id
		storage.EnsureMutableObjectRecords(e.Org, "ContentVersion")
		contentVersionObject := e.Org.Objects["ContentVersion"]
		stored := contentVersionObject.Records[version.ID]
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate("ContentVersion", version.ID, stored)
		}
		if stored.Fields == nil {
			stored.Fields = make(map[string]storage.Value)
		}
		stored.Fields["ContentDocumentId"] = storage.IDValue(contentDocumentID)
		contentVersionObject.PutRecord(version.ID, stored)
		e.Org.Objects["ContentVersion"] = contentVersionObject
	} else {
		storage.EnsureMutableObjectRecords(e.Org, "ContentDocument")
		contentDocumentObject := e.Org.Objects["ContentDocument"]
		document, exists := contentDocumentObject.Records[contentDocumentID]
		if !exists {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"ContentDocumentId"}, "dml: ContentDocument %s does not exist", contentDocumentID)
		}
		if locationID != "" {
			return dmlErrorf("INVALID_ID_FIELD", []string{"FirstPublishLocationId"}, "FirstPublishLocation can only be set for the first version of a document.")
		}
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate("ContentDocument", contentDocumentID, document)
		}
		if document.Fields == nil {
			document.Fields = make(map[string]storage.Value)
		}
		if hasPrivacy {
			document.Fields["SharingPrivacy"] = privacy
		}
		document.Fields["LatestPublishedVersionId"] = storage.IDValue(version.ID)
		if title, ok := version.Fields["Title"]; ok {
			document.Fields["Title"] = title.Clone()
		}
		if size, ok := e.contentDocumentSize(version); ok {
			document.Fields["ContentSize"] = storage.IntegerValue(size)
			document.Fields["ContentSizeLong"] = storage.IntegerValue(size)
		}
		if path, ok := version.Fields["PathOnClient"]; ok {
			extension := fileExtension(path.String)
			setContentFileExtension(&document, extension)
			if fileType := contentDocumentFileType(extension); fileType != "" {
				document.Fields["FileType"] = storage.StringValue(fileType)
			}
		}
		contentDocumentObject.PutRecord(contentDocumentID, document)
		e.Org.Objects["ContentDocument"] = contentDocumentObject
	}
	// Native saved-test rows show that an asset-enabled first version creates
	// a ContentAsset linked to the new document. Later versions are unmeasured.
	if enabled := version.Fields["IsAssetEnabled"]; contentDocumentWasCreated && enabled.Kind == storage.ValueBoolean && enabled.Boolean {
		storage.EnsureStandardObject(e.Org, "ContentAsset")
		if e.IDs.Prefixes["ContentAsset"] == "" {
			e.IDs.Prefixes["ContentAsset"] = e.Org.Objects["ContentAsset"].Definition.KeyPrefix
		}
		name := storage.StringValue(contentAssetDeveloperName(e.Org, version.Fields["Title"].String))
		asset := storage.Record{Object: "ContentAsset", Fields: map[string]storage.Value{
			"ContentDocumentId": storage.IDValue(contentDocumentID),
			"DeveloperName":     name,
			"MasterLabel":       name,
		}}
		if _, err := e.insertPlatformRecord(asset); err != nil {
			return err
		}
	}
	e.updateContentVersionDerivedFields(version)
	e.markLatestContentVersion(contentDocumentID, version.ID)
	if locationID == "" && contentDocumentWasCreated {
		if version.System.OwnerID != "" {
			locationID = version.System.OwnerID
		} else if version.System.CreatedByID != "" {
			locationID = version.System.CreatedByID
		} else {
			locationID = e.systemUserID()
		}
	}
	if locationID != "" {
		link := storage.Record{
			Object: "ContentDocumentLink",
			Fields: map[string]storage.Value{
				"ContentDocumentId": storage.IDValue(contentDocumentID),
				"LinkedEntityId":    storage.IDValue(locationID),
				"ShareType":         storage.StringValue("V"),
				"Visibility":        storage.StringValue("AllUsers"),
			},
		}
		if _, err := e.insertOne(link, nil); err != nil {
			return err
		}
	}
	return nil
}

// Native rows show that spaces become underscores, the captured hyphen and
// plus characters are removed, and a duplicate name receives a numeric suffix.
// Other characters retain their existing treatment until they are captured.
func contentAssetDeveloperName(org *storage.OrgState, title string) string {
	base := strings.NewReplacer(" ", "_", "-", "", "+", "").Replace(title)
	used := make(map[string]bool)
	if org != nil {
		for _, asset := range org.Objects["ContentAsset"].Records {
			if name, ok := asset.GetField("DeveloperName"); ok && name.Kind == storage.ValueString {
				used[name.String] = true
			}
		}
	}
	candidate := base
	for suffix := 1; used[candidate]; suffix++ {
		candidate = base + strconv.Itoa(suffix)
	}
	return candidate
}

func (e *Engine) syncLatestContentVersionPrivacy(version storage.Record, privacy storage.Value) {
	documentID := idFromStorageValue(version.Fields["ContentDocumentId"])
	object := e.Org.Objects["ContentDocument"]
	id, document, found := storage.LookupRecordByID(object.Records, documentID)
	latest, _ := document.GetField("LatestPublishedVersionId")
	if !found || !storage.IDsEqual(idFromStorageValue(latest), version.ID) {
		return
	}
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, "ContentDocument"); cloned {
		object = e.Org.Objects["ContentDocument"]
		document = object.Records[id]
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate("ContentDocument", id, document)
	}
	document.Fields["SharingPrivacy"] = privacy
	object.PutRecord(id, document)
	e.Org.Objects["ContentDocument"] = object
	if len(object.Indexes) != 0 {
		storage.RebuildObjectIndexes(e.Org, "ContentDocument")
	}
}

func (e *Engine) updateContentVersionDerivedFields(version storage.Record) {
	storage.EnsureMutableObjectRecords(e.Org, "ContentVersion")
	object := e.Org.Objects["ContentVersion"]
	stored, ok := object.Records[version.ID]
	if !ok {
		return
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate("ContentVersion", version.ID, stored)
	}
	if stored.Fields == nil {
		stored.Fields = make(map[string]storage.Value)
	}
	if path, ok := version.Fields["PathOnClient"]; ok {
		extension := fileExtension(path.String)
		setContentFileExtension(&stored, extension)
		if fileType := contentDocumentFileType(extension); fileType != "" {
			stored.Fields["FileType"] = storage.StringValue(fileType)
		}
	}
	if size, ok := contentVersionSize(version); ok {
		stored.Fields["ContentSize"] = storage.IntegerValue(size)
		stored.Fields["ContentSizeLong"] = storage.IntegerValue(size)
	}
	object.PutRecord(version.ID, stored)
	e.Org.Objects["ContentVersion"] = object
}

func (e *Engine) afterInsertContentDistribution(id storage.ID) {
	storage.EnsureMutableObjectRecords(e.Org, "ContentDistribution")
	object := e.Org.Objects["ContentDistribution"]
	record, ok := object.Records[id]
	if !ok {
		return
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate("ContentDistribution", id, record)
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	base := "https://glade.local/content/" + string(id)
	if _, ok := record.Fields["ContentDownloadUrl"]; !ok {
		record.Fields["ContentDownloadUrl"] = storage.StringValue(base + "/download")
	}
	if _, ok := record.Fields["DistributionPublicUrl"]; !ok {
		record.Fields["DistributionPublicUrl"] = storage.StringValue(base)
	}
	object.PutRecord(id, record)
	e.Org.Objects["ContentDistribution"] = object
}

// A Contact reference on an insert-side To recipient upsert must identify a
// stored Contact after reference resolution. The generic polymorphic
// validation permits missing User references.
func (e *Engine) emailRecipientContactMissing(id storage.ID) bool {
	contacts := e.Org.Objects["Contact"]
	prefix := contacts.Definition.KeyPrefix
	if prefix == "" {
		prefix = storage.StandardKeyPrefix("Contact")
	}
	if !strings.HasPrefix(string(id), prefix) || storage.ValidateID(id) != nil {
		return false
	}
	_, exists := contacts.Records[id]
	return !exists
}

type emailRecipientIndex struct {
	token     storage.RecordsToken
	byMessage map[storage.ID]map[storage.ID]struct{}
}

func emailRecipientMessageKey(record storage.Record) storage.ID {
	if record.System.IsDeleted {
		return ""
	}
	kind, _ := record.GetField("RelationType")
	address, _ := record.GetField("RelationAddress")
	if kind.String != "ToAddress" || address.String == "" {
		return ""
	}
	// Legacy records can contain differently cased RelationId fields.
	for field, value := range record.Fields {
		if strings.EqualFold(field, "RelationId") && idFromStorageValue(value) != "" {
			return ""
		}
	}
	message, _ := record.GetField("EmailMessageId")
	return creationID(idFromStorageValue(message))
}

func (index *emailRecipientIndex) add(key, id storage.ID) {
	if index.byMessage[key] == nil {
		index.byMessage[key] = make(map[storage.ID]struct{})
	}
	index.byMessage[key][id] = struct{}{}
}

func (e *Engine) emailRecipientCandidates(object storage.ObjectState, key storage.ID) map[storage.ID]struct{} {
	token, tracked := object.RecordsToken()
	cacheable := tracked && e.RecordCreations != nil
	if cacheable {
		if index := e.RecordCreations.emailRecipients; index != nil && index.token == token {
			return index.byMessage[key]
		}
	}
	index := &emailRecipientIndex{token: token, byMessage: make(map[storage.ID]map[storage.ID]struct{})}
	for id, record := range object.Records {
		if message := emailRecipientMessageKey(record); message != "" && (cacheable || message == key) {
			index.add(message, id)
		}
	}
	if cacheable {
		e.RecordCreations.emailRecipients = index
	}
	return index.byMessage[key]
}

// Advance the index for a known relation write. Copy-on-write, rollback and
// other writes leave a different token and cause the next lookup to rebuild.
func (e *Engine) noteEmailRecipientWrite(object storage.ObjectState, id storage.ID, before, after storage.Record) {
	if e.RecordCreations == nil || e.RecordCreations.emailRecipients == nil {
		return
	}
	index := e.RecordCreations.emailRecipients
	token, _ := object.RecordsToken()
	if !token.FollowsOne(index.token) {
		e.RecordCreations.emailRecipients = nil
		return
	}
	index.token = token
	if key := emailRecipientMessageKey(before); key != "" {
		delete(index.byMessage[key], id)
		if len(index.byMessage[key]) == 0 {
			delete(index.byMessage, key)
		}
	}
	if key := emailRecipientMessageKey(after); key != "" {
		index.add(key, id)
	}
}

// Find the address-only row for an explicit To recipient, if one exists.
func (e *Engine) findEmailMessageRecipient(object storage.ObjectState, record storage.Record) (storage.ID, storage.Record, storage.Value) {
	typeValue, _ := record.GetField("RelationType")
	requestedMessageID := idFromStorageValue(record.Fields["EmailMessageId"])
	recipientID := idFromStorageValue(record.Fields["RelationId"])
	if typeValue.String != "ToAddress" || requestedMessageID == "" || recipientID == "" {
		return "", storage.Record{}, storage.Value{}
	}
	recipient, _, found := formulaParentRecord(*e.Org, object.Definition.Fields["RelationId"], recipientID)
	address, _ := recipient.GetField("Email")
	if !found || address.String == "" {
		return "", storage.Record{}, storage.Value{}
	}
	explicitAddress, _ := record.GetField("RelationAddress")
	if explicitAddress.String != "" && !strings.EqualFold(address.String, explicitAddress.String) {
		return "", storage.Record{}, storage.Value{}
	}
	messages := e.Org.Objects["EmailMessage"]
	var prefixes map[storage.ID]storage.ID
	messageID := e.emailRecipientMessageID(messages, requestedMessageID, &prefixes)
	if messageID == "" {
		return "", storage.Record{}, storage.Value{}
	}
	// Only one other ID spelling can resolve to this stored message. Resolve
	// that alias lazily so the message scan runs at most once per lookup.
	var alias storage.ID
	switch {
	case len(messageID) == 15:
		alias = storage.ID(storage.ID18(string(messageID)))
	case len(messageID) > 15:
		alias = messageID[:15]
	}
	aliasResolved := alias == requestedMessageID
	// Pick the lowest eligible ID when stored data has duplicate address rows.
	var match storage.ID
	var existing storage.Record
	// The index holds live, unlinked To rows by 15-character message ID, so
	// it covers both spellings: the stored ID and its alias share that prefix.
	for id := range e.emailRecipientCandidates(object, creationID(messageID)) {
		if match != "" && id >= match {
			continue
		}
		candidate := object.Records[id]
		candidateAddress, _ := candidate.GetField("RelationAddress")
		if !strings.EqualFold(candidateAddress.String, address.String) {
			continue
		}
		candidateMessage, _ := candidate.GetField("EmailMessageId")
		if candidateID := idFromStorageValue(candidateMessage); candidateID != messageID {
			if alias == "" || candidateID != alias {
				continue
			}
			if !aliasResolved {
				aliasResolved = true
				if e.emailRecipientMessageID(messages, alias, &prefixes) != messageID {
					alias = ""
					continue
				}
			}
		}
		match, existing = id, candidate
	}
	return match, existing, address
}

func (e *Engine) linkEmailMessageRecipient(object storage.ObjectState, record storage.Record, match storage.ID, existing storage.Record, statementStamp *string) {
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, record.Object); cloned {
		object = e.Org.Objects[record.Object]
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate(record.Object, match, existing)
	}
	linked := existing.Clone()
	maps.DeleteFunc(linked.Fields, func(field string, _ storage.Value) bool {
		return strings.EqualFold(field, "RelationId")
	})
	maps.DeleteFunc(linked.ExplicitNulls, func(field string, _ bool) bool {
		return strings.EqualFold(field, "RelationId")
	})
	linked.Fields["RelationId"] = storage.IDValue(idFromStorageValue(record.Fields["RelationId"]))
	stamp := e.statementTimestamp(statementStamp)
	linked.System.LastModifiedDate = stamp
	linked.System.SystemModstamp = stamp
	linked.System.LastModifiedByID = e.systemUserID()
	object.PutRecord(match, linked)
	e.Org.Objects[record.Object] = object
	e.noteEmailRecipientWrite(object, match, existing, linked)
	if e.ChangeObserver != nil {
		e.ChangeObserver("UPDATE", existing, linked)
	}
}

// An exact stored ID identifies the message even when another stored ID has
// the same first 15 characters. A short reference can otherwise resolve only
// when its prefix identifies one stored message.
func (e *Engine) emailRecipientMessageID(messages storage.ObjectState, id storage.ID, prefixes *map[storage.ID]storage.ID) storage.ID {
	if _, exact := messages.Records[id]; exact {
		return id
	}
	switch len(id) {
	case 18:
		short := id[:15]
		if _, exists := messages.Records[short]; exists && storage.ID18(string(short)) == string(id) {
			return short
		}
	case 15:
		if *prefixes == nil {
			*prefixes = e.emailRecipientMessagePrefixes(messages)
		}
		return (*prefixes)[id]
	}
	return ""
}

type emailRecipientMessageIndex struct {
	token    storage.RecordsToken
	prefixes map[storage.ID]storage.ID
}

func (e *Engine) emailRecipientMessagePrefixes(messages storage.ObjectState) map[storage.ID]storage.ID {
	token, tracked := messages.RecordsToken()
	cacheable := tracked && e.RecordCreations != nil
	if cacheable {
		if index := e.RecordCreations.emailRecipientMessages; index != nil && index.token == token {
			return index.prefixes
		}
	}
	prefixes := make(map[storage.ID]storage.ID, len(messages.Records))
	for id := range messages.Records {
		if len(id) < 15 {
			continue
		}
		prefix := id[:15]
		if _, exists := prefixes[prefix]; exists {
			prefixes[prefix] = ""
		} else {
			prefixes[prefix] = id
		}
	}
	if cacheable {
		e.RecordCreations.emailRecipientMessages = &emailRecipientMessageIndex{token: token, prefixes: prefixes}
	}
	return prefixes
}

func (e *Engine) contentDocumentSize(version storage.Record) (int64, bool) {
	documentObject, ok := e.Org.Objects["ContentDocument"]
	if !ok {
		return 0, false
	}
	if _, ok := documentObject.Definition.Fields["ContentSize"]; !ok {
		return 0, false
	}
	data, ok := version.Fields["VersionData"]
	if !ok {
		return 0, false
	}
	switch data.Kind {
	case storage.ValueBlob, storage.ValueString:
		return int64(len(data.String)), true
	default:
		return 0, false
	}
}

func contentVersionSize(version storage.Record) (int64, bool) {
	data, ok := version.Fields["VersionData"]
	if !ok {
		return 0, false
	}
	switch data.Kind {
	case storage.ValueBlob, storage.ValueString:
		return int64(len(data.String)), true
	default:
		return 0, false
	}
}

func (e *Engine) markLatestContentVersion(contentDocumentID storage.ID, latestVersionID storage.ID) {
	storage.EnsureMutableObjectRecords(e.Org, "ContentVersion")
	contentVersionObject := e.Org.Objects["ContentVersion"]
	nextNumber := 1
	for id, stored := range contentVersionObject.Records {
		if id == latestVersionID || idFromStorageValue(stored.Fields["ContentDocumentId"]) != contentDocumentID {
			continue
		}
		if number, err := strconv.Atoi(stored.Fields["VersionNumber"].String); err == nil && number >= nextNumber {
			nextNumber = number + 1
		}
	}
	changed := false
	for id, stored := range contentVersionObject.Records {
		if idFromStorageValue(stored.Fields["ContentDocumentId"]) != contentDocumentID {
			continue
		}
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate("ContentVersion", id, stored)
		}
		if stored.Fields == nil {
			stored.Fields = make(map[string]storage.Value)
		}
		stored.Fields["IsLatest"] = storage.BooleanValue(id == latestVersionID)
		if id == latestVersionID {
			stored.Fields["VersionNumber"] = storage.StringValue(strconv.Itoa(nextNumber))
		}
		contentVersionObject.PutRecord(id, stored)
		changed = true
	}
	if changed {
		e.Org.Objects["ContentVersion"] = contentVersionObject
	}
}

func fileExtension(path string) string {
	lastSlash := strings.LastIndexAny(path, `/\`)
	lastDot := strings.LastIndex(path, ".")
	if lastDot <= lastSlash || lastDot == len(path)-1 {
		return ""
	}
	return path[lastDot+1:]
}

func contentDocumentFileType(extension string) string {
	switch strings.ToLower(strings.TrimPrefix(extension, ".")) {
	case "docx":
		return "WORD_X"
	case "xlsx":
		return "EXCEL_X"
	case "pptx":
		return "POWER_POINT_X"
	case "pdf":
		return "PDF"
	case "jpg", "jpeg", "gif", "png":
		return strings.ToUpper(extension)
	case "m4a":
		return "M4A"
	default:
		return strings.ToUpper(extension)
	}
}

// An extensionless path describes a null extension. Keep that generated null
// absent from the stored payload so update hydration cannot turn it into an
// authored write to a readonly field.
func setContentFileExtension(record *storage.Record, extension string) {
	delete(record.ExplicitNulls, "FileExtension")
	if extension == "" {
		delete(record.Fields, "FileExtension")
		return
	}
	record.Fields["FileExtension"] = storage.StringValue(extension)
}
