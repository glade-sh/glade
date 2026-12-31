package server

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) requestEngine(r *http.Request, org *storage.OrgState) dml.RequestEngine {
	return engineForAccess(r, org, s.dataAccess(r))
}

func engineForAccess(r *http.Request, org *storage.OrgState, access *vm.DataAccess) dml.RequestEngine {
	engine := dml.RequestEngine{Engine: dml.NewEngine(org)}
	// A caller without a data restriction reads every record.
	engine.BlockerReadable = func(name string, row storage.Record) bool {
		return access == nil || access.Object(name, "isAccessible") && access.ReadField(name, "Name") && access.Visible(name, row)
	}
	if access != nil {
		engine.UserID = access.UserID()
		// The engine owns this pass until the end of its batch.
		if slot, _ := r.Context().Value(accessKey{}).(*requestAccess); slot != nil {
			*slot = requestAccess{}
		}
		engine.CheckKey = func(name, field string, matches []storage.ID) *dml.Error {
			if !readableKey(access, name, field) {
				return unknownRequestKey()
			}
			for _, id := range matches {
				if !access.Visible(name, org.Objects[name].Records[id]) {
					return unknownRequestKey()
				}
			}
			return nil
		}
		engine.Check = func(op string, record storage.Record) *dml.Error {
			return checkRequestWrite(access, org, op, record)
		}
	}
	return engine
}

func unknownRequestKey() *dml.Error {
	return &dml.Error{StatusCode: salesforceErrorCode(errUnknownRecord), Message: nativeRESTResourceNotFoundMessage}
}

func checkRequestWrite(a *vm.DataAccess, org *storage.OrgState, op string, row storage.Record) *dml.Error {
	name, ok := storage.ResolveObjectName(*org, row.Object)
	if !ok {
		return nil
	}
	obj := org.Objects[name]
	method := "isUpdateable"
	switch op {
	case "insert":
		method = "isCreateable"
	case "delete":
		method = "isDeletable"
	}
	var fields []string
	if op == "insert" || op == "update" {
		fields = slices.Collect(maps.Keys(row.Fields))
		fields = append(fields, slices.Collect(maps.Keys(row.ExplicitNulls))...)
		slices.Sort(fields)
		for i, key := range fields {
			field, found := storage.ResolveFieldName(obj.Definition, org.Namespace, key)
			if !found || strings.EqualFold(field, "Id") {
				fields[i] = ""
				continue
			}
			fields[i] = field
			if !a.ReadField(name, field) {
				return &dml.Error{StatusCode: "INVALID_FIELD", Message: fmt.Sprintf("dml: unknown field %s.%s", name, field)}
			}
		}
	}
	denied := &dml.Error{StatusCode: "INSUFFICIENT_ACCESS_OR_READONLY", Message: "insufficient access rights on object id"}
	if !a.Object(name, method) {
		if op == "update" || op == "insert" {
			action := "updated"
			if op == "insert" {
				action = "inserted"
			}
			return &dml.Error{StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", Message: "entity type cannot be " + action + ": " + obj.Definition.Label}
		}
		return denied
	}
	row.Object = name
	_, stored, exists := storage.LookupRecordByID(obj.Records, row.ID)
	if op == "update" && exists && !a.Visible(name, stored) {
		return denied // NATIVE upsert_single_parent/org.tsv user.*.hiddenRecord.patchById
	}
	if op == "insert" && !a.CanReference(row) || op == "update" && exists && !a.CanUpdateReferences(stored, row) {
		return &dml.Error{StatusCode: "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", Message: "insufficient access rights on cross-reference id"}
	}
	if op != "insert" && exists && !a.Writable(name, stored, op) {
		return denied
	}
	for _, field := range fields {
		if field == "" {
			continue
		}
		if !a.Field(name, field, method) {
			return &dml.Error{StatusCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Fields: []string{field}, Message: "Unable to create/update fields: " + field + ". Please check the security settings of this field and verify that it is read/write for your profile or permission set."}
		}
		if exists && op == "update" && field == "OwnerId" && !a.Writable(name, stored, "transfer") {
			return denied
		}
	}
	return nil
}

// relationshipFieldByName finds the lookup that names its parent like this: Parent__r for
// the field Parent__c. The relationship name of a custom field is that of its child list,
// and a field of a project can have none.
// NATIVE upsert_key_match/named-org.tsv keys.parentCollection.*
func relationshipFieldByName(def storage.ObjectDefinition, relationshipName string) (string, storage.Field, bool) {
	for name, field := range def.Fields {
		if field.APIName == "" {
			field.APIName = name
		}
		if (field.Type == storage.FieldReference || field.RelationshipName != "") && strings.EqualFold(storage.ParentRelationshipName(field), relationshipName) {
			return name, field, true
		}
	}
	return "", storage.Field{}, false
}

func unknownRelationshipResult() dml.Result {
	failure := unknownRequestKey()
	return dml.Result{StatusCode: failure.StatusCode, Error: failure.Message, Errors: []dml.Error{*failure}}
}

// requestDML runs the deployed triggers on a data request's writes.
type requestDML struct {
	dml.RequestEngine
	server  *Server
	request *http.Request
	user    storage.Record
	checked bool // refusedRows has seen the rows with their places in the request.
}

func plainDML(org *storage.OrgState) *requestDML {
	return &requestDML{RequestEngine: dml.RequestEngine{Engine: dml.NewEngine(org)}}
}

func (s *Server) wireDML(r *http.Request, org *storage.OrgState, access *vm.DataAccess) *requestDML {
	user := s.currentUser(r, "")
	return &requestDML{RequestEngine: engineForAccess(r, org, access), server: s, request: r, user: user}
}

func (e *requestDML) Insert(rows []storage.Record) []dml.Result { return e.save("insert", rows, "") }

func (e *requestDML) Update(rows []storage.Record) []dml.Result { return e.save("update", rows, "") }

func (e *requestDML) Delete(rows []storage.Record) []dml.Result { return e.save("delete", rows, "") }

func (e *requestDML) Undelete(rows []storage.Record) []dml.Result {
	return e.save("undelete", rows, "")
}

func (e *requestDML) UpsertWithExternalID(rows []storage.Record, field string) []dml.Result {
	return e.save("upsert", rows, field)
}

// zone is the time zone of the user who saves.
func (e *requestDML) zone() *time.Location { return userZone(e.user, e.Org) }

func (e *requestDML) save(op string, rows []storage.Record, field string) []dml.Result {
	if e.server != nil && e.request != nil && !e.checked {
		if kept, refused := e.server.refusedRows(e.request, op, rows, field); refused != nil {
			var saved []dml.Result
			if len(kept) != 0 {
				e.checked = true
				saved = e.save(op, kept, field)
				e.checked = false
			}
			return (&compositeSObjectBody{failed: refused}).results(saved)
		}
	}
	if results, ok := e.triggered(op, rows, field); ok {
		return results
	}
	return e.saveWithoutTriggers(op, rows, field)
}

// triggered saves through the VM when the save of these rows can start a
// trigger, ask the validation rule of a parent or start flows of several rows. The rows go in runs, and each run sees what the one before saved.
func (e *requestDML) triggered(op string, rows []storage.Record, field string) ([]dml.Result, bool) {
	if e.server == nil || len(rows) == 0 {
		return nil, false
	}
	// The interviews of several rows run together, as Apex runs them.
	flows := len(rows) > 1 && op != "undelete" && e.startsRecordFlow(op, rows)
	if e.server.runtime == nil && !flows {
		return nil, false
	}
	// The rule is in the metadata. A trigger needs a VM to answer, which costs as
	// much as the save of a few rows.
	if !flows && !e.parentRuleMayRefuse(op, rows) {
		if len(e.server.runtime.Triggers) == 0 {
			return nil, false
		}
		probe := e.Org.CloneCopyOnWrite()
		machine, end := e.server.saveMachine(e.request, &probe, e.user)
		reaches := machine.ReachesTriggers(op, rows)
		end()
		if !reaches {
			return nil, false
		}
	}
	options := e.Options
	options.UpsertRowsAreNew = op == "upsert"
	results := make([]dml.Result, 0, len(rows))
	for len(rows) != 0 {
		run := e.nextRun(op, rows, field)
		var saved []dml.Result
		if len(run.Rows) != 0 {
			var handled bool
			if saved, handled = e.saveWithTriggers(op, run.Rows, field, options); !handled {
				saved = e.saveWithoutTriggers(op, run.Rows, field)
			}
		}
		results = append(results, (&compositeSObjectBody{failed: run.Denied}).results(saved)...)
		rows = rows[run.Len():]
	}
	return results, true
}

func (e *requestDML) startsRecordFlow(op string, rows []storage.Record) bool {
	previous := ""
	for _, row := range rows {
		if row.Object == previous {
			continue
		}
		previous = row.Object
		if name, ok := storage.ResolveObjectName(*e.Org, row.Object); ok && dml.HasRecordFlow(e.Org.Objects[name].Definition, op) {
			return true
		}
	}
	return false
}

// nextRun checks the caller's access to the rows that one save can take. The
// engine matches the rows of an upsert, as its own upsert does. A record that
// comes twice in an update is saved twice.
func (e *requestDML) nextRun(op string, rows []storage.Record, field string) dml.UpsertRun {
	if op == "upsert" {
		return e.NextUpserts(rows, field)
	}
	run := dml.UpsertRun{Denied: make(map[int]dml.Result)}
	seen := make(map[storage.ID]bool)
	for i, row := range rows {
		if op == "update" && row.ID != "" {
			key := storage.IDIdentityKey(row.ID)
			if seen[key] {
				break
			}
			seen[key] = true
		}
		if e.Check != nil {
			if failure := e.Check(op, row); failure != nil {
				run.Denied[i] = dml.Result{ID: row.ID, StatusCode: failure.StatusCode, Error: failure.Message, Fields: failure.Fields, Errors: []dml.Error{*failure}}
				continue
			}
		}
		run.Rows = append(run.Rows, row)
	}
	return run
}

func (e *requestDML) saveWithoutTriggers(op string, rows []storage.Record, field string) []dml.Result {
	switch op {
	case "insert":
		return e.RequestEngine.Insert(rows)
	case "update":
		return e.RequestEngine.Update(rows)
	case "delete":
		return e.RequestEngine.Delete(rows)
	case "undelete":
		return e.RequestEngine.Undelete(rows)
	}
	return e.RequestEngine.UpsertWithExternalID(rows, field)
}

func (e *requestDML) saveWithTriggers(op string, rows []storage.Record, field string, options dml.Options) ([]dml.Result, bool) {
	s := e.server
	// Work in a private org so a failed trigger cannot publish nested writes.
	next := e.Org.CloneCopyOnWrite()
	machine, end := s.saveMachine(e.request, &next, e.user)
	machine.SetCurrentNamespace(s.Source.Project.Namespace)
	machine.SetBlockerReadable(e.BlockerReadable)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if caps, ok := vm.LimitCapsForProfile(s.LimitProfile); ok {
		machine.SetLimitCaps(caps)
	}
	if s.LimitCaps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(s.LimitCaps)
	}
	results, handled := machine.ApplyTriggeredDML(op, rows, field, options)
	end()
	if handled {
		if success, _ := compositeMutationOutcomes(results); success {
			e.Org.Replace(next)
		}
	}
	return results, handled
}

// saveMachine runs the triggers of one save on org. The VM gives the org the
// time of its transaction, which end takes back.
func (s *Server) saveMachine(r *http.Request, org *storage.OrgState, user storage.Record) (machine *vm.VM, end func()) {
	now, today := org.Now, org.Today
	if s.runtime != nil {
		machine = s.runtime.CloneRuntime(nil)
	} else {
		machine = vm.New(nil)
	}
	machine.SetOrg(org)
	if user.ID != "" {
		machine.SetCurrentUser(user)
	}
	machine.EnableDeferredFutures()
	machine.SetEventSubscriber(s.eventSubscriber(org))
	if r != nil {
		machine.SetContext(r.Context())
	}
	return machine, func() { org.Now, org.Today = now, today }
}
