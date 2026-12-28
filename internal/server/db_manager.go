package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/dbmanager"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) handleDBManagerShell(w http.ResponseWriter, r *http.Request, parts []string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	if len(parts) == 0 {
		s.serveDBManagerAsset(w, "web/index.html", "text/html; charset=utf-8")
		return
	}
	if len(parts) == 2 && parts[0] == "assets" {
		switch parts[1] {
		case "app.js":
			s.serveDBManagerAsset(w, "web/app.js", "text/javascript; charset=utf-8")
		case "styles.css":
			s.serveDBManagerAsset(w, "web/styles.css", "text/css; charset=utf-8")
		default:
			writeSalesforceError(w, errUnknownEndpoint, "unknown DB manager asset")
		}
		return
	}
	writeSalesforceError(w, errUnknownEndpoint, "unknown DB manager endpoint")
}

func (s *Server) serveDBManagerAsset(w http.ResponseWriter, name, contentType string) {
	data, err := fs.ReadFile(dbmanager.Assets, name)
	if err != nil {
		writeSalesforceError(w, errUnknownEndpoint, "DB manager asset not found")
		return
	}
	if name == "web/index.html" {
		data = []byte(strings.Replace(string(data), "__DB_GENERATION__", strconv.FormatUint(s.dbGeneration, 10), 1))
	}
	w.Header().Set("Content-Type", contentType)
	setDevNoStore(w)
	_, _ = w.Write(data)
}

func restrictDBCapabilities(a *vm.DataAccess, name string, c *dbmanager.ObjectCapabilities) {
	c.Createable = c.Createable && a.Object(name, "isCreateable")
	c.Updateable = c.Updateable && a.Object(name, "isUpdateable")
	c.Deletable = c.Deletable && a.Object(name, "isDeletable")
	c.Undeletable = c.Undeletable && c.Updateable
}

func readManager(org *storage.OrgState, a *vm.DataAccess) dbmanager.Manager {
	m := dbmanager.New(org)
	if a == nil {
		return m
	}
	return m.WithReadAccess(a, func(name string, obj storage.ObjectState) storage.ObjectDefinition {
		return readableSchema(a, name, obj).Definition
	})
}

func (s *Server) handleDBManagerAPI(w http.ResponseWriter, r *http.Request, parts []string) {
	// The shell pins one generation. A late refresh must not attach a
	// replacement database to controls still showing old record IDs.
	supplied := r.Header.Get("X-Glade-DB-Generation")
	browserWrite := r.Method != http.MethodGet && (s.RequireDBGeneration || r.Header.Get("Sec-Fetch-Mode") != "" || r.Header.Get("Origin") != "" || r.Referer() != "")
	if (supplied != "" || browserWrite) && supplied != strconv.FormatUint(s.dbGeneration, 10) {
		writeJSON(w, http.StatusConflict, []salesforceError{{ErrorCode: "STALE_DATABASE", Message: "The database changed. Reload this page before editing records."}})
		return
	}
	var a *vm.DataAccess
	manager := dbmanager.New(s.Org)
	if r.Method == http.MethodGet {
		a = s.dataAccess(r)
		manager = readManager(s.Org, a)
	}
	switch {
	case len(parts) == 0:
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"localOnly": true,
			"urls": map[string]string{
				"objects": "/services/data/" + versionFromRequest(r) + "/glade/db-manager/objects",
				"lookup":  "/services/data/" + versionFromRequest(r) + "/glade/db-manager/lookup",
			},
		})
	case len(parts) == 1 && parts[0] == "objects":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		list := manager.ListObjects(dbmanager.ListObjectsOptions{Query: r.URL.Query().Get("q")})
		if a != nil {
			for i := range list.Objects {
				obj := &list.Objects[i]
				restrictDBCapabilities(a, obj.Name, &obj.Capabilities)
			}
		}
		writeJSON(w, http.StatusOK, list)
	case len(parts) == 2 && parts[0] == "objects":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		detail, err := manager.ObjectDetail(parts[1])
		if err != nil {
			writeSalesforceError(w, errUnknownObject, err.Error())
			return
		}
		if a != nil {
			restrictDBCapabilities(a, detail.Name, &detail.Capabilities)
		}
		writeJSON(w, http.StatusOK, detail)
	case len(parts) == 3 && parts[0] == "objects" && parts[2] == "records":
		s.handleDBManagerRecords(w, r, manager, parts[1])
	case len(parts) == 4 && parts[0] == "objects" && parts[2] == "records":
		s.handleDBManagerRecord(w, r, manager, parts[1], parts[3])
	case len(parts) == 5 && parts[0] == "objects" && parts[2] == "records" && parts[4] == "undelete":
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		s.handleDBManagerMutation(w, r, func(m dbmanager.Manager) dbmanager.MutationResult {
			return m.UndeleteRecord(parts[1], parts[3])
		})
	case len(parts) == 1 && parts[0] == "lookup":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		result, err := manager.Lookup(dbmanager.LookupOptions{
			Object: r.URL.Query().Get("object"),
			Field:  r.URL.Query().Get("field"),
			Query:  r.URL.Query().Get("q"),
			Limit:  dbManagerIntQuery(r, "limit", 10),
		})
		if err != nil {
			writeSalesforceError(w, errInvalidField, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeSalesforceError(w, errUnknownGLADE, "unknown DB manager endpoint")
	}
}

func (s *Server) handleDBManagerRecords(w http.ResponseWriter, r *http.Request, manager dbmanager.Manager, objectName string) {
	switch r.Method {
	case http.MethodGet:
		records, err := manager.ListRecords(objectName, dbmanager.ListRecordsOptions{
			Query:          r.URL.Query().Get("q"),
			Limit:          dbManagerIntQuery(r, "limit", 50),
			Offset:         dbManagerIntQuery(r, "offset", 0),
			IncludeDeleted: dbManagerBoolQuery(r, "includeDeleted"),
		})
		if err != nil {
			writeSalesforceError(w, errUnknownObject, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, records)
	case http.MethodPost:
		var payload dbmanager.MutationPayload
		if rejectOversizeRequestBody(w, r) {
			return
		}
		if err := decodeJSONDocument(json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes)), &payload); err != nil {
			if writeRequestBodyLimitError(w, err) {
				return
			}
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
		s.handleDBManagerMutation(w, r, func(m dbmanager.Manager) dbmanager.MutationResult {
			return m.CreateRecord(objectName, payload)
		})
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

func (s *Server) handleDBManagerRecord(w http.ResponseWriter, r *http.Request, manager dbmanager.Manager, objectName, id string) {
	switch r.Method {
	case http.MethodGet:
		record, err := manager.RecordDetail(objectName, id)
		if err != nil {
			writeSalesforceError(w, errUnknownRecord, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, record)
	case http.MethodPatch:
		var payload dbmanager.MutationPayload
		if rejectOversizeRequestBody(w, r) {
			return
		}
		if err := decodeJSONDocument(json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes)), &payload); err != nil {
			if writeRequestBodyLimitError(w, err) {
				return
			}
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
		s.handleDBManagerMutation(w, r, func(m dbmanager.Manager) dbmanager.MutationResult {
			return m.UpdateRecord(objectName, id, payload)
		})
	case http.MethodDelete:
		s.handleDBManagerMutation(w, r, func(m dbmanager.Manager) dbmanager.MutationResult {
			return m.DeleteRecord(objectName, id)
		})
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
	}
}

func (s *Server) handleDBManagerMutation(w http.ResponseWriter, r *http.Request, mutate func(dbmanager.Manager) dbmanager.MutationResult) {
	next := s.Org.Clone()
	engine := s.requestEngine(r, &next)
	result := mutate(dbmanager.NewWithEngine(&engine))
	if !result.Success {
		writeDBManagerMutationFailure(w, result)
		return
	}
	if err := s.commitOrg(next); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	if engine.Check != nil {
		if a := s.dataAccess(r); a != nil {
			result.Record, _ = readManager(s.Org, a).RecordDetail(result.Record.Object, result.ID)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func writeDBManagerMutationFailure(w http.ResponseWriter, result dbmanager.MutationResult) {
	code := strings.TrimSpace(result.StatusCode)
	if code == "" {
		code = salesforceErrorCode(errDMLFailure)
	}
	message := strings.TrimSpace(result.Message)
	if message == "" {
		message = "DML operation failed"
	}
	writeJSON(w, http.StatusBadRequest, []salesforceError{{
		ErrorCode: code,
		Message:   message,
		Fields:    append([]string(nil), result.Fields...),
	}})
}

func dbManagerIntQuery(r *http.Request, name string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func dbManagerBoolQuery(r *http.Request, name string) bool {
	value, err := strconv.ParseBool(strings.TrimSpace(r.URL.Query().Get(name)))
	return err == nil && value
}
