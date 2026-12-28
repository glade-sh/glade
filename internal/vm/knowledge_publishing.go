package vm

import (
	"fmt"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

const (
	knowledgeNoAccessMessage     = "Insufficient Privileges: You do not have the level of access necessary to perform the operation you requested. Please contact the owner of the record or your administrator if access is necessary."
	knowledgeActionMessage       = "You can't perform this action. Be sure the action is valid for the current state of the article, and that you have permission to perform it."
	knowledgeTranslationMessage  = "You don't have permission to perform this action."
	knowledgeInvalidIDMessage    = "Invalid ID."
	knowledgeVersionMessage      = "ID or version number are invalid."
	knowledgeAssigneeMessage     = "You have selected an invalid assignee."
	knowledgeSchedulePublication = "publish"
	knowledgeScheduleArchiving   = "archive"
)

// knowledgeMethod describes one KbManagement.PublishingService method.
//
// NATIVE knowledge publishing methods check the user, then the Id, then the
// state of the article:
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest 50.0-68.0
type knowledgeMethod struct {
	args []ValueKind
	// translation methods refuse every user of an org with one language.
	translation bool
	// A null or a malformed Id is reported ahead of the missing permission.
	nullIDFirst, invalidIDFirst bool
	// An unknown article is an invalid Id, not a refused action.
	unknownIDInvalid bool
	run              func(vm *VM, article *knowledgeArticle, args []Value) (Value, error)
}

var knowledgeMethods = map[string]knowledgeMethod{
	"publishArticle":                      {args: []ValueKind{ValueString, ValueBool}, run: (*VM).knowledgePublish},
	"scheduleForPublication":              {args: []ValueKind{ValueString, ValueObject}, run: (*VM).knowledgeSchedulePublish},
	"cancelScheduledPublicationOfArticle": {args: []ValueKind{ValueString}, nullIDFirst: true, unknownIDInvalid: true, run: (*VM).knowledgeCancelPublish},
	"assignDraftArticleTask":              {args: []ValueKind{ValueString, ValueString, ValueString, ValueObject, ValueBool}, nullIDFirst: true, unknownIDInvalid: true, run: (*VM).knowledgeAssign},
	"deleteDraftArticle":                  {args: []ValueKind{ValueString}, run: (*VM).knowledgeDeleteDraft},
	"archiveOnlineArticle":                {args: []ValueKind{ValueString, ValueObject}, run: (*VM).knowledgeArchive},
	"cancelScheduledArchivingOfArticle":   {args: []ValueKind{ValueString}, nullIDFirst: true, invalidIDFirst: true, run: (*VM).knowledgeCancelArchive},
	"editOnlineArticle":                   {args: []ValueKind{ValueString, ValueBool}, nullIDFirst: true, unknownIDInvalid: true, run: (*VM).knowledgeEditOnline},
	"editArchivedArticle":                 {args: []ValueKind{ValueString}, nullIDFirst: true, unknownIDInvalid: true, run: (*VM).knowledgeEditArchived},
	"restoreOldVersion":                   {args: []ValueKind{ValueString, ValueInt}, nullIDFirst: true, unknownIDInvalid: true, run: (*VM).knowledgeRestore},
	"deleteArchivedArticle":               {args: []ValueKind{ValueString}, run: (*VM).knowledgeDeleteArchived},
	"deleteArchivedArticleVersion":        {args: []ValueKind{ValueString, ValueInt}, nullIDFirst: true, invalidIDFirst: true, run: (*VM).knowledgeDeleteVersion},
	"assignDraftTranslationTask":          {args: []ValueKind{ValueString, ValueString, ValueString, ValueObject, ValueBool}, translation: true},
	"completeTranslation":                 {args: []ValueKind{ValueString}, translation: true},
	"deleteDraftTranslation":              {args: []ValueKind{ValueString}, translation: true},
	"editPublishedTranslation":            {args: []ValueKind{ValueString, ValueString, ValueBool}, translation: true},
	"setTranslationToIncomplete":          {args: []ValueKind{ValueString}, translation: true},
	"submitForTranslation":                {args: []ValueKind{ValueString, ValueString, ValueString, ValueObject}, translation: true},
}

func knowledgeActionDenied() error {
	return newExceptionError("System.HandledException", knowledgeActionMessage)
}

func knowledgeInvalidID() error {
	return newExceptionError("System.InvalidParameterValueException", knowledgeInvalidIDMessage)
}

// kbPublishingService runs a KbManagement.PublishingService method.
func (vm *VM) kbPublishingService(callee string, args []Value) (Value, error) {
	method, ok := knowledgeMethods[strings.TrimPrefix(callee, "KbManagement.PublishingService.")]
	if !ok {
		return Null, fmt.Errorf("unsupported KbManagement.PublishingService call %s", callee)
	}
	if len(args) != len(method.args) {
		return Null, fmt.Errorf("%s expects %d arguments", callee, len(method.args))
	}
	for i, kind := range method.args {
		if args[i].Kind == ValueNull {
			if kind == ValueInt || kind == ValueBool {
				return Null, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
			}
			continue
		}
		id := kind == ValueString && args[i].Kind == ValueObject && strings.EqualFold(args[i].Type, "Id")
		if args[i].Kind != kind && !id {
			return Null, fmt.Errorf("%s argument %d has wrong type", callee, i+1)
		}
	}
	if method.translation {
		return Null, newExceptionError("System.HandledException", knowledgeTranslationMessage)
	}
	id, _ := valueIDString(args[0])
	valid := storage.ValidateID(storage.ID(id)) == nil && strings.HasPrefix(id, storage.StandardKeyPrefix("Knowledge__ka"))
	if !vm.currentUserCanManageArticles() {
		if method.invalidIDFirst && !valid || method.nullIDFirst && args[0].Kind == ValueNull {
			return Null, knowledgeInvalidID()
		}
		return Null, newExceptionError("System.NoAccessException", knowledgeNoAccessMessage)
	}
	if !valid {
		return Null, knowledgeInvalidID()
	}
	article := vm.knowledgeArticle(storage.ID(id))
	if article == nil {
		if method.unknownIDInvalid {
			return Null, knowledgeInvalidID()
		}
		return Null, knowledgeActionDenied()
	}
	return method.run(vm, article, args)
}

// currentUserCanManageArticles reports a user with the Knowledge User flag and
// the Manage Articles permission.
//
// NATIVE only the flag with Manage Articles lets a user publish or write articles
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K5One*, N1K5None*, N1K5All* 50.0 and 68.0
func (vm *VM) currentUserCanManageArticles() bool {
	return vm != nil && vm.Org != nil && vm.currentUserHasKnowledgePermission() && vm.currentUserHasAnyPermission("PermissionsEditKnowledge")
}

// knowledgeArticle holds the live versions of one article: at most one draft
// and one online version, and the archived ones. The latest archived version
// is the article itself when nothing is online; the others are old versions.
type knowledgeArticle struct {
	id            storage.ID
	draft, online storage.ID
	archived      storage.ID
	old           map[int64]storage.ID
	latest        int64
}

func (vm *VM) knowledgeArticle(id storage.ID) *knowledgeArticle {
	parentID, parent, ok := storage.LookupRecordByID(vm.Org.Objects["Knowledge__ka"].Records, id)
	if !ok || parent.System.IsDeleted {
		return nil
	}
	article := &knowledgeArticle{id: parentID, old: map[int64]storage.ID{}}
	for key, row := range vm.Org.Objects["Knowledge__kav"].Records {
		if row.System.IsDeleted || !storage.IDsEqual(storage.ID(storageValueIDText(row.Fields["KnowledgeArticleId"])), id) {
			continue
		}
		number := row.Fields["VersionNumber"].Integer
		switch strings.ToLower(storageRecordStringField(row, "PublishStatus")) {
		case "draft":
			article.draft = key
		case "online":
			article.online = key
			article.latest = max(article.latest, number)
		case "archived":
			article.latest = max(article.latest, number)
			if latest, ok := row.Fields["IsLatestVersion"]; ok && latest.Kind == storage.ValueBoolean && !latest.Boolean {
				article.old[number] = key
			} else {
				article.archived = key
			}
		}
	}
	return article
}

// updateKnowledgeVersion changes one stored version. A nil change deletes it.
func (vm *VM) updateKnowledgeVersion(id storage.ID, change func(*storage.Record)) {
	state, _ := storage.EnsureMutableObjectRecords(vm.Org, "Knowledge__kav")
	record := state.Records[id]
	vm.recordIsolationJournalMutation("Knowledge__kav", id, record, true)
	record = cloneRuntimeSnapshotRecord(record)
	if change == nil {
		record.System.IsDeleted = true
	} else {
		change(&record)
	}
	state.PutRecord(id, record)
	state.Indexes = nil
	vm.Org.Objects["Knowledge__kav"] = *state
}

func archiveKnowledgeVersion(latest bool) func(*storage.Record) {
	return func(record *storage.Record) {
		record.Fields["PublishStatus"] = storage.StringValue("Archived")
		record.Fields["IsLatestVersion"] = storage.BooleanValue(latest)
		record.System.KnowledgeSchedule = ""
	}
}

// copyKnowledgeDraft makes the new draft of an edited or restored version.
func (vm *VM) copyKnowledgeDraft(from storage.ID) (Value, error) {
	draft := cloneRuntimeSnapshotRecord(vm.Org.Objects["Knowledge__kav"].Records[from])
	draft.ID = ""
	delete(draft.Fields, "Id")
	draft.Fields["PublishStatus"] = storage.StringValue("Draft")
	draft.Fields["VersionNumber"] = storage.IntegerValue(0)
	draft.Fields["IsLatestVersion"] = storage.BooleanValue(true)
	draft.System.KnowledgeSchedule = ""
	vm.recordIsolationJournalSequence(draft.Object)
	if _, err := vm.assignPendingInsertID(&draft); err != nil {
		return Null, err
	}
	state, _ := storage.EnsureMutableObjectRecords(vm.Org, "Knowledge__kav")
	vm.recordIsolationJournalMutation("Knowledge__kav", draft.ID, storage.Record{}, false)
	state.PutRecord(draft.ID, draft)
	state.Indexes = nil
	vm.Org.Objects["Knowledge__kav"] = *state
	return databaseResultIDValue(draft.ID), nil
}

// deleteKnowledgeArticle deletes an article that has no version left.
func (vm *VM) deleteKnowledgeArticle(id storage.ID) {
	state, _ := storage.EnsureMutableObjectRecords(vm.Org, "Knowledge__ka")
	record := state.Records[id]
	vm.recordIsolationJournalMutation("Knowledge__ka", id, record, true)
	record = cloneRuntimeSnapshotRecord(record)
	record.System.IsDeleted = true
	state.PutRecord(id, record)
	state.Indexes = nil
	vm.Org.Objects["Knowledge__ka"] = *state
}

func (vm *VM) knowledgePublish(article *knowledgeArticle, args []Value) (Value, error) {
	if article.draft == "" {
		return Null, knowledgeActionDenied()
	}
	number := article.latest
	if args[1].Bool || article.online == "" {
		number++
	}
	switch {
	case article.online != "" && args[1].Bool:
		vm.updateKnowledgeVersion(article.online, archiveKnowledgeVersion(false))
	case article.online != "":
		vm.updateKnowledgeVersion(article.online, nil)
	case article.archived != "":
		vm.updateKnowledgeVersion(article.archived, archiveKnowledgeVersion(false))
	}
	vm.updateKnowledgeVersion(article.draft, func(record *storage.Record) {
		record.Fields["PublishStatus"] = storage.StringValue("Online")
		record.Fields["VersionNumber"] = storage.IntegerValue(number)
		record.System.KnowledgeSchedule = ""
	})
	return Null, nil
}

// A null date publishes a new version at once. Any other date, a past one
// too, leaves the draft to the scheduled job.
func (vm *VM) knowledgeSchedulePublish(article *knowledgeArticle, args []Value) (Value, error) {
	if args[1].Kind == ValueNull {
		return vm.knowledgePublish(article, []Value{args[0], Bool(true)})
	}
	return vm.scheduleKnowledgeVersion(article.draft, knowledgeSchedulePublication)
}

func (vm *VM) scheduleKnowledgeVersion(id storage.ID, schedule string) (Value, error) {
	if id == "" {
		return Null, knowledgeActionDenied()
	}
	vm.updateKnowledgeVersion(id, func(record *storage.Record) { record.System.KnowledgeSchedule = schedule })
	return Null, nil
}

func (vm *VM) cancelKnowledgeSchedule(id storage.ID, schedule string) (Value, error) {
	if id == "" || vm.Org.Objects["Knowledge__kav"].Records[id].System.KnowledgeSchedule != schedule {
		return Null, knowledgeActionDenied()
	}
	return vm.scheduleKnowledgeVersion(id, "")
}

func (vm *VM) knowledgeCancelPublish(article *knowledgeArticle, _ []Value) (Value, error) {
	return vm.cancelKnowledgeSchedule(article.draft, knowledgeSchedulePublication)
}

func (vm *VM) knowledgeCancelArchive(article *knowledgeArticle, _ []Value) (Value, error) {
	return vm.cancelKnowledgeSchedule(article.online, knowledgeScheduleArchiving)
}

func (vm *VM) knowledgeArchive(article *knowledgeArticle, args []Value) (Value, error) {
	if article.online == "" || article.draft != "" {
		return Null, knowledgeActionDenied()
	}
	if args[1].Kind != ValueNull {
		return vm.scheduleKnowledgeVersion(article.online, knowledgeScheduleArchiving)
	}
	vm.updateKnowledgeVersion(article.online, archiveKnowledgeVersion(true))
	return Null, nil
}

func (vm *VM) knowledgeEditOnline(article *knowledgeArticle, args []Value) (Value, error) {
	if article.online == "" || article.draft != "" {
		return Null, knowledgeActionDenied()
	}
	draft, err := vm.copyKnowledgeDraft(article.online)
	if err == nil && args[1].Bool {
		vm.updateKnowledgeVersion(article.online, archiveKnowledgeVersion(false))
	}
	return draft, err
}

func (vm *VM) knowledgeEditArchived(article *knowledgeArticle, _ []Value) (Value, error) {
	if article.archived == "" || article.online != "" || article.draft != "" {
		return Null, knowledgeActionDenied()
	}
	return vm.copyKnowledgeDraft(article.archived)
}

func (vm *VM) knowledgeRestore(article *knowledgeArticle, args []Value) (Value, error) {
	old := article.old[args[1].Int]
	if article.online == "" || article.draft != "" || old == "" {
		return Null, knowledgeActionDenied()
	}
	return vm.copyKnowledgeDraft(old)
}

func (vm *VM) knowledgeDeleteVersion(article *knowledgeArticle, args []Value) (Value, error) {
	if article.online == "" || article.draft != "" {
		return Null, knowledgeActionDenied()
	}
	old := article.old[args[1].Int]
	if old == "" {
		return Null, newExceptionError("System.InvalidParameterValueException", knowledgeVersionMessage)
	}
	vm.updateKnowledgeVersion(old, nil)
	return Null, nil
}

func (vm *VM) knowledgeDeleteDraft(article *knowledgeArticle, _ []Value) (Value, error) {
	if article.draft == "" {
		return Null, knowledgeActionDenied()
	}
	vm.updateKnowledgeVersion(article.draft, nil)
	if article.online == "" && article.archived == "" && len(article.old) == 0 {
		vm.deleteKnowledgeArticle(article.id)
	}
	return Null, nil
}

func (vm *VM) knowledgeDeleteArchived(article *knowledgeArticle, _ []Value) (Value, error) {
	if article.archived == "" || article.online != "" || article.draft != "" {
		return Null, knowledgeActionDenied()
	}
	vm.updateKnowledgeVersion(article.archived, nil)
	for _, id := range article.old {
		vm.updateKnowledgeVersion(id, nil)
	}
	vm.deleteKnowledgeArticle(article.id)
	return Null, nil
}

// The assignee is checked before the state of the article. No assignee is
// accepted.
func (vm *VM) knowledgeAssign(article *knowledgeArticle, args []Value) (Value, error) {
	assignee := storage.NullValue()
	if args[1].Kind != ValueNull {
		user, ok := valueIDString(args[1])
		if !ok || storage.ValidateID(storage.ID(user)) != nil || !vm.knowledgeAssigneeHasPermission(storage.ID(user)) {
			return Null, newExceptionError("System.InvalidParameterValueException", knowledgeAssigneeMessage)
		}
		assignee = storage.IDValue(storage.ID(user))
	}
	if article.draft == "" {
		return Null, knowledgeActionDenied()
	}
	due := storage.NullValue()
	if args[3].Kind != ValueNull {
		value, err := parsePlatformDatetime(args[3])
		if err != nil {
			return Null, err
		}
		due = storage.DateTimeValue(formatPlatformDatetime(value.Truncate(time.Second)))
	}
	note := storage.NullValue()
	if args[2].Kind != ValueNull {
		note = storage.StringValue(args[2].Text)
	}
	vm.updateKnowledgeVersion(article.draft, func(record *storage.Record) {
		record.Fields["AssignedToId"] = assignee
		record.Fields["AssignedById"] = storage.IDValue(storage.ID(vm.currentUserID()))
		record.Fields["AssignmentDate"] = storage.DateTimeValue(formatPlatformDatetime(vm.fakeNow.Truncate(time.Second)))
		record.Fields["AssignmentDueDate"] = due
		record.Fields["AssignmentNote"] = note
	})
	return Null, nil
}
