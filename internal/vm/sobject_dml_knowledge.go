package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

var knowledgeArticleDMLPolicy = objectDMLPolicy{
	storedInsertDerivedFields: initializeKnowledgeArticleVersion,
}

func knowledgeArticleObject(name string) bool {
	return strings.EqualFold(name, "Knowledge__kav") || strings.EqualFold(name, "Knowledge__ka")
}

// knowledgeDMLDenied reports whether a user may not run a DML operation on a
// record of an article version or article, and whether a permission decides it.
// No user deletes or restores a version, or writes an article. In user mode the
// other operations need the right to manage articles, for the administrator too.
//
// NATIVE each operation, access mode and user
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1K7*, N1K8*, N1K9* 50.0-68.0
func (vm *VM) knowledgeDMLDenied(op string, record Value, mode string) (object string, permission, denied bool) {
	if record.Kind != ValueObject {
		return "", false, false
	}
	object = vm.canonicalSObjectValueType(record)
	version := strings.EqualFold(object, "Knowledge__kav")
	if !version && !strings.EqualFold(object, "Knowledge__ka") {
		return "", false, false
	}
	switch op {
	case "undelete":
		return object, true, version || mode == "USER_MODE" && !vm.currentUserCanManageArticles()
	case "insert", "update", "upsert", "delete":
	default:
		return "", false, false
	}
	permission = mode == "USER_MODE"
	if version == (op == "delete") {
		return object, permission, true
	}
	return object, permission, permission && !vm.currentUserCanManageArticles()
}

// knowledgeDMLRefusal returns the denied rows of a partial call. It throws for
// an all-or-none call. For an operation that no permission would allow it also
// throws when the call names the object: a record, Ids or a list of its type,
// but not a List<SObject>.
func (vm *VM) knowledgeDMLRefusal(op string, value Value, allOrNone, ids bool, mode string) ([]*dml.Result, int, error) {
	records := dmlAccessRecords(value)
	if (op == "delete" || op == "undelete") && slices.ContainsFunc(records, func(record Value) bool { return stringField(record, "Id") == "" }) {
		return nil, 0, nil // the missing Id is its own error
	}
	var failures []*dml.Result
	denied := 0
	for i, record := range records {
		object, permission, refused := vm.knowledgeDMLDenied(op, record, mode)
		if !refused {
			continue
		}
		rowOp := op
		if op == "upsert" {
			rowOp = "insert"
			if stringField(record, "Id") != "" {
				rowOp = "update"
			}
		}
		if op != "undelete" && (allOrNone || !permission && (ids || !strings.EqualFold(runtimeObjectType(value), "List<SObject>"))) {
			if err := vm.chargeDMLStatement(len(records)); err != nil {
				return nil, 0, err
			}
			version := "" // the same exception at every API version
			if permission {
				version = vm.currentSourceExecutionPolicy().APIVersion
			}
			if strings.EqualFold(object, "Knowledge__kav") {
				rowOp = op
			}
			return nil, 0, readonlyObjectDMLException(rowOp, object, version)
		}
		failure := dml.Result{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Error: "DML operation " + strings.ToUpper(rowOp) + " not allowed on " + object}
		switch op {
		case "delete":
			failure.StatusCode = "DELETE_FAILED"
		case "undelete":
			failure = undeleteGrantFailure(sObjectIDFromFields(record.Fields))
		}
		if failures == nil {
			failures = make([]*dml.Result, len(records))
		}
		failures[i] = &failure
		denied++
	}
	if op == "undelete" && allOrNone && denied > 0 {
		if err := vm.chargeDMLStatement(len(records)); err != nil {
			return nil, 0, err
		}
		results, objects := make([]dml.Result, len(records)), make([]string, len(records))
		for i, failure := range failures {
			objects[i] = vm.canonicalSObjectValueType(records[i])
			if results[i].Success = failure == nil; failure != nil {
				results[i] = *failure
			}
		}
		return nil, 0, statementDMLException("undelete", results, objects)
	}
	return failures, denied, nil
}

// API 62/67 named observations generate a parent only in the stored row;
// insertion populates the caller's Id but leaves KnowledgeArticleId null.
func initializeKnowledgeArticleVersion(vm *VM, record *storage.Record) error {
	storage.EnsureStandardObject(vm.Org, "Knowledge__ka")
	parent := storage.Record{Object: "Knowledge__ka", Fields: make(map[string]storage.Value)}
	vm.recordIsolationJournalSequence(parent.Object)
	if _, err := vm.assignPendingInsertID(&parent); err != nil {
		return err
	}
	state, _ := storage.EnsureMutableObjectRecords(vm.Org, parent.Object)
	vm.recordIsolationJournalMutation(parent.Object, parent.ID, storage.Record{}, false)
	state.PutRecord(parent.ID, parent)
	state.Indexes = nil
	vm.Org.Objects[parent.Object] = *state
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields["KnowledgeArticleId"] = storage.IDValue(parent.ID)
	record.Fields["PublishStatus"] = storage.StringValue("Draft")
	record.Fields["VersionNumber"] = storage.IntegerValue(0)
	record.Fields["IsLatestVersion"] = storage.BooleanValue(true)
	if user := vm.currentUserID(); user != "" {
		record.Fields["AssignedToId"] = storage.IDValue(storage.ID(user))
	}
	return nil
}

func (vm *VM) currentUserHasKnowledgePermission() bool {
	var user Value
	if vm.testContext != nil {
		user = vm.testContext.CurrentUser
	} else if vm.executionUser.Kind != "" && vm.executionUser.Kind != ValueNull {
		user = vm.executionUser
	} else {
		user = vm.defaultOrgUser()
	}
	if user.Kind == ValueObject {
		if _, value, ok := objectFieldValue(user, "UserPermissionsKnowledgeUser"); ok && value.Kind == ValueBool && value.Bool {
			return true
		}
	}
	if record, ok := vm.findOrgRecord("User", storage.ID(vm.currentUserID())); ok {
		if value, ok := record.GetField("UserPermissionsKnowledgeUser"); ok && value.Kind == storage.ValueBoolean {
			return value.Boolean
		}
	}
	return false
}

func (vm *VM) knowledgeAssigneeHasPermission(id storage.ID) bool {
	if storage.IDsEqual(id, storage.ID(vm.currentUserID())) {
		return vm.currentUserHasKnowledgePermission()
	}
	user, ok := vm.findOrgRecord("User", id)
	if !ok {
		return false
	}
	permission, ok := user.GetField("UserPermissionsKnowledgeUser")
	return ok && permission.Kind == storage.ValueBoolean && permission.Boolean
}
