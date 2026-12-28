package server

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) requestEngine(r *http.Request, org *storage.OrgState) dml.RequestEngine {
	return engineForAccess(r, org, s.dataAccess(r))
}

func engineForAccess(r *http.Request, org *storage.OrgState, access *vm.DataAccess) dml.RequestEngine {
	engine := dml.RequestEngine{Engine: dml.NewEngine(org)}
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

func relationshipFieldByName(def storage.ObjectDefinition, relationshipName string) (string, storage.Field, bool) {
	for name, field := range def.Fields {
		if field.RelationshipName != "" && strings.EqualFold(field.RelationshipName, relationshipName) {
			if field.APIName == "" {
				field.APIName = name
			}
			return name, field, true
		}
	}
	return "", storage.Field{}, false
}

func unknownRelationshipResult() dml.Result {
	failure := unknownRequestKey()
	return dml.Result{StatusCode: failure.StatusCode, Error: failure.Message, Errors: []dml.Error{*failure}}
}

// savesRunApex lets a save through the server's data APIs run Apex: the
// triggers of the project, and what a record flow calls. It is off in 0.5.5, so
// each save takes the engine's route, as in 0.5.4. The way through the VM, in
// triggered and saveCollection, is for 0.5.6: it still has to give every value
// back in the form that the request sent.
const savesRunApex = false

// requestDML runs the deployed triggers on a data request's writes, once
// savesRunApex allows it.
type requestDML struct {
	dml.RequestEngine
	server  *Server
	request *http.Request
	user    storage.Record
}

func plainDML(org *storage.OrgState) *requestDML {
	return &requestDML{RequestEngine: dml.RequestEngine{Engine: dml.NewEngine(org)}}
}

func (s *Server) wireDML(r *http.Request, org *storage.OrgState, access *vm.DataAccess) *requestDML {
	user := s.currentUser(r, "")
	return &requestDML{RequestEngine: engineForAccess(r, org, access), server: s, request: r, user: user}
}

func (e *requestDML) Insert(rows []storage.Record) []dml.Result {
	if results, ok := e.triggered("insert", rows, ""); ok {
		return results
	}
	return e.RequestEngine.Insert(rows)
}

func (e *requestDML) Update(rows []storage.Record) []dml.Result {
	if results, ok := e.triggered("update", rows, ""); ok {
		return results
	}
	return e.RequestEngine.Update(rows)
}

func (e *requestDML) Delete(rows []storage.Record) []dml.Result {
	if results, ok := e.triggered("delete", rows, ""); ok {
		return results
	}
	return e.RequestEngine.Delete(rows)
}

func (e *requestDML) UpsertWithExternalID(rows []storage.Record, field string) []dml.Result {
	if results, ok := e.triggered("upsert", rows, field); ok {
		return results
	}
	return e.RequestEngine.UpsertWithExternalID(rows, field)
}

// triggered saves through the VM when the project has triggers for these rows.
// A restricted caller's rows are checked first, and only the allowed ones run.
// An upsert stays on the engine, which picks the operation of each row after
// it saved the one before. The VM would match all keys first and in raw form.
func (e *requestDML) triggered(op string, rows []storage.Record, field string) ([]dml.Result, bool) {
	s := e.server
	if !savesRunApex || s == nil || s.runtime == nil || len(s.runtime.Triggers) == 0 || len(rows) == 0 || op == "upsert" {
		return nil, false
	}
	allowed := rows
	var denied map[int]dml.Result
	if e.Check != nil {
		allowed = make([]storage.Record, 0, len(rows))
		for i, row := range rows {
			if failure := e.Check(op, row); failure != nil {
				if denied == nil {
					denied = make(map[int]dml.Result)
				}
				denied[i] = dml.Result{ID: row.ID, StatusCode: failure.StatusCode, Error: failure.Message, Fields: failure.Fields, Errors: []dml.Error{*failure}}
				continue
			}
			allowed = append(allowed, row)
		}
		if len(allowed) == 0 {
			return nil, false
		}
	}
	// Work in a private org so a failed trigger cannot publish nested writes.
	next := e.Org.CloneCopyOnWrite()
	machine, end := s.saveMachine(e.request, &next, e.user)
	machine.SetCurrentNamespace(s.Source.Project.Namespace)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if caps, ok := vm.LimitCapsForProfile(s.LimitProfile); ok {
		machine.SetLimitCaps(caps)
	}
	if s.LimitCaps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(s.LimitCaps)
	}
	results, handled := machine.ApplyTriggeredDML(op, allowed, field, e.Options)
	end()
	if handled {
		if success, _ := compositeMutationOutcomes(results); success {
			e.Org.Replace(next)
		}
		if len(denied) != 0 {
			results = (&compositeSObjectBody{failed: denied}).results(results)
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
