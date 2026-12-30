package server

import (
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// The server keeps the debug logs of the jobs as ApexLog records, in memory,
// where "sf apex list log", "sf apex get log" and VS Code read them. A request
// that asks for a log (a SOAP DebuggingHeader) records its jobs; there are no
// trace flags. The oldest logs go first past either limit, and all of
// them end with the process. A log longer than the byte limit is cut while it is
// written.
const (
	maxApexLogs        = 100
	maxApexLogBytes    = 5 << 20
	maxApexStatusBytes = 1 << 10
)

type apexLog struct {
	record storage.Record
	body   string
}

// size is what a log costs the store: its texts.
func (log apexLog) size() int {
	return len(log.body) + len(log.record.Fields["Status"].String)
}

// apexLogStore is guarded by Server.mu: only executeAnonymous appends, under
// the write lock.
type apexLogStore struct {
	logs        []apexLog
	bytes, next int
}

func (store *apexLogStore) add(body string, fields map[string]storage.Value) {
	store.next++
	if status := fields["Status"].String; len(status) > maxApexStatusBytes {
		fields["Status"] = storage.StringValue(strings.Clone(strings.ToValidUTF8(status[:maxApexStatusBytes], "")))
	}
	if room := maxApexLogBytes - len(fields["Status"].String); len(body) > room {
		body = strings.Clone(strings.ToValidUTF8(body[:room], ""))
	}
	fields["LogLength"] = storage.IntegerValue(int64(len(body)))
	record := storage.Record{ID: sequenceID("07L", store.next), Object: "ApexLog", Fields: fields}
	log := apexLog{record: record, body: body}
	store.logs = append(store.logs, log)
	store.bytes += log.size()
	for len(store.logs) > maxApexLogs || store.bytes > maxApexLogBytes {
		store.bytes -= store.logs[0].size()
		store.logs = slices.Delete(store.logs, 0, 1)
	}
}

func (store *apexLogStore) find(id string) (apexLog, bool) {
	for _, log := range store.logs {
		if string(log.record.ID) == id {
			return log, true
		}
	}
	return apexLog{}, false
}

// jobLogFields are the fields of a job's ApexLog that its kind decides.
//
// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/org.tsv batch,future,event,queueable,scheduled 62.0,68.0
func jobLogFields(job vm.JobLog) (operation, request, application, status string) {
	operation, request, application, status = "N/A", "Application", "Unknown", "Success"
	switch job.Kind {
	case "Future":
		operation, request = "FutureHandler", "Api"
	case "BatchApex":
		operation, request = "Batch Apex", "Api"
	case "ScheduledApex":
		operation = job.Name
	case "ApexTrigger":
		operation, application = "Platform Event Trigger", "Browser"
	case "Queueable":
		operation = "QueueableHandler"
	}
	if job.Finalizer {
		operation, application = "N/A", "Browser"
	}
	if job.Err != nil {
		// The message without the type of the exception.
		status = job.Err.Error()
		var fault *vm.RuntimeError
		if errors.As(job.Err, &fault) {
			status = fault.ExceptionMessage()
		}
	}
	return operation, request, application, status
}

// keepJobLogs records one ApexLog for each job.
func (s *Server) keepJobLogs(jobs []vm.JobLog, apiVersion string, user storage.Record) {
	for _, job := range jobs {
		user := user
		if job.UserID != "" && !storage.IDsEqual(storage.ID(job.UserID), user.ID) {
			if _, record, ok := storage.LookupRecordByID(s.Org.Objects["User"].Records, storage.ID(job.UserID)); ok {
				user = record
			} else {
				user = storage.Record{ID: storage.ID(job.UserID), Object: "User"}
			}
		}
		operation, request, application, status := jobLogFields(job)
		options := apexlog.JobOptions(job)
		options.MaxBytes, options.APIVersion = maxApexLogBytes-maxApexStatusBytes, apiVersion
		options.UserID, options.Username = storage.IDIdentityKey(user.ID).String(), userString(user, "Username", "")
		body := apexlog.Format(&job.Result, job.Err, options)
		s.apexLogs.add(body, map[string]storage.Value{
			"Application": storage.StringValue(application),
			// Glade does not time jobs.
			"DurationMilliseconds": storage.IntegerValue(0),
			"Location":             storage.StringValue("Monitoring"),
			"LogUserId":            storage.IDValue(user.ID),
			"Operation":            storage.StringValue(operation),
			"Request":              storage.StringValue(request),
			"StartTime":            storage.DateTimeValue(time.Now().UTC().Format("2006-01-02T15:04:05.000+0000")),
			"Status":               storage.StringValue(status),
		})
	}
}

// apexLogReader tells which logs the requester may read: the logs of the
// user's own jobs, and for an administrator every log. Where that cannot be
// established, none.
func (s *Server) apexLogReader(r *http.Request) (readable func(apexLog) bool, administrator bool) {
	none := func(apexLog) bool { return false }
	if s.Org == nil {
		return none, false
	}
	selected, user := selectedUserID(r, ""), s.currentUser(r, "")
	// An unknown user is not the one the server falls back to.
	if selected != "" && !storage.IDsEqual(selected, user.ID) {
		return none, false
	}
	profiles := s.Org.Objects["Profile"].Records
	if s.dataAccess(r) == nil {
		_, profile, ok := storage.LookupRecordByID(profiles, storage.ID(userString(user, "ProfileId", "")))
		// An org without profiles has nothing to tell its own user apart by.
		administrator = ok && !profile.System.IsDeleted && storage.ProfileName(profile) == "System Administrator" ||
			len(profiles) == 0 && selected == ""
	}
	return func(log apexLog) bool {
		return administrator || user.ID != "" && storage.IDsEqual(user.ID, log.record.Fields["LogUserId"].ID)
	}, administrator
}

// apexLogOrg is what a Tooling query of ApexLog reads.
func (s *Server) apexLogOrg(r *http.Request) storage.OrgState {
	readable, administrator := s.apexLogReader(r)
	definition := toolingObjectDefinition("ApexLog", "Apex Debug Log", "07L", []string{"Application", "Location", "Operation", "Request", "Status"})
	for name, fieldType := range map[string]storage.FieldType{
		"DurationMilliseconds": storage.FieldInteger,
		"LogLength":            storage.FieldInteger,
		"LogUserId":            storage.FieldReference,
		"StartTime":            storage.FieldDateTime,
	} {
		definition.Fields[name] = storage.Field{APIName: name, Type: fieldType}
	}
	definition.Relations = []storage.Relationship{{Field: "LogUserId", ParentObjects: []string{"User"}, ParentRelationship: "LogUser"}}
	storage.PrepareRelationshipTargets(&definition)
	// A profile file says nothing about the fields of ApexLog: only an explicit
	// "no" hides one.
	a := s.dataAccess(r)
	if a != nil {
		maps.DeleteFunc(definition.Fields, func(name string, _ storage.Field) bool { return name != "Id" && a.Refuses("ApexLog", name) })
	}
	table := storage.NewObjectState(definition)
	// A filter on LogUser reaches no other user's row.
	var users, own storage.ObjectState
	if s.Org != nil {
		users = s.Org.Objects["User"]
		shown := users.Definition
		if a != nil {
			// The fields of LogUser are User's.
			shown.Fields = maps.Clone(shown.Fields)
			maps.DeleteFunc(shown.Fields, func(name string, _ storage.Field) bool {
				return name != "Id" && name != "Name" && !a.ReadField("User", name)
			})
		}
		own = storage.NewObjectState(shown)
	}
	for _, log := range s.apexLogs.logs {
		if !readable(log) {
			continue
		}
		table.PutRecord(log.record.ID, log.record)
		if !administrator && s.Org != nil {
			if id, user, ok := storage.LookupRecordByID(users.Records, log.record.Fields["LogUserId"].ID); ok {
				own.PutRecord(id, user)
			}
		}
	}
	org := storage.NewOrgState()
	org.Objects["ApexLog"] = table
	switch {
	case s.Org == nil:
	case administrator:
		org.Objects["User"] = users
	default:
		org.Objects["User"] = own
	}
	return org
}

// selectApexLogs returns the row count of a query of the logs and its rows,
// none for a bare count.
func selectApexLogs(org storage.OrgState, query soql.Query, ctx soql.ExecutionContext) (int, []storage.Record, error) {
	result, err := soql.ExecuteWithCacheAndContext(org, query, nil, ctx)
	if err != nil {
		return 0, nil, err
	}
	if count, ok := restBareCount(query, result); ok {
		return count, nil, nil
	}
	return result.Rows, result.Records, nil
}

func (s *Server) handleApexLogQuery(w http.ResponseWriter, r *http.Request, version, queryText string, query soql.Query) {
	query.Object = "ApexLog"
	org := s.apexLogOrg(r)
	// The REST shape: LogUser is a record of its own.
	ctx := soql.ExecutionContext{APIVersion: strings.TrimPrefix(version, "v"), RESTProjection: true, SeparateRelationshipIDs: true}
	if a := s.dataAccess(r); a != nil && a.Refuses("ApexLog", "") {
		writeDeniedQuery(w, queryText, "ApexLog", "")
		return
	}
	total, rows, err := selectApexLogs(org, query, ctx)
	if err != nil {
		writeQueryExecutionError(w, queryText, err, errInvalidField)
		return
	}
	// The store holds fewer logs than one query page.
	payload := s.queryRecordsPayload(rows, version, &query)
	for i, record := range payload {
		if attributes, ok := record["attributes"].(map[string]any); ok && i < len(rows) {
			attributes["url"] = toolingRecordPayload(rows[i], version)["attributes"].(map[string]any)["url"]
		}
	}
	writeJSON(w, http.StatusOK, toolingQueryEnvelope(query.Object, total, true, payload, ""))
}

// handleApexLogRecord serves tooling/sobjects/ApexLog/{id} and its Body.
func (s *Server) handleApexLogRecord(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	a := s.dataAccess(r)
	log, ok := s.apexLogs.find(parts[0])
	readable, _ := s.apexLogReader(r)
	if !ok || !readable(log) {
		writeSalesforceError(w, errUnknownRecord)
		return
	}
	if a != nil {
		if a.Refuses("ApexLog", "") {
			writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
			return
		}
		// The Body is a field of the log as the others are.
		if len(parts) == 2 && a.Refuses("ApexLog", "Body") {
			writeDeniedQuery(w, "SELECT Body FROM ApexLog", "ApexLog", "Body")
			return
		}
	}
	if len(parts) == 1 {
		payload := toolingRecordPayload(log.record, version)
		if a != nil {
			maps.DeleteFunc(payload, func(name string, _ any) bool {
				return name != "attributes" && name != "Id" && a.Refuses("ApexLog", name)
			})
		}
		writeJSON(w, http.StatusOK, payload)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	_, _ = io.WriteString(w, log.body)
}
