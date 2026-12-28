package server

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

type lwcLocalObjectOption struct {
	APIName     string `json:"apiName"`
	Label       string `json:"label"`
	PluralLabel string `json:"pluralLabel,omitempty"`
	KeyPrefix   string `json:"keyPrefix,omitempty"`
	RecordCount int    `json:"recordCount"`
}

type lwcLocalObjectSearchPayload struct {
	Objects []lwcLocalObjectOption `json:"objects"`
}

type lwcLocalRecordOption struct {
	ID      string         `json:"id"`
	APIName string         `json:"apiName"`
	Title   string         `json:"title"`
	Fields  map[string]any `json:"fields,omitempty"`
}

type lwcLocalRecordSearchPayload struct {
	ObjectAPIName string                 `json:"objectApiName"`
	Records       []lwcLocalRecordOption `json:"records"`
}

func (s *Server) handleLightningLocalObjects(w http.ResponseWriter, r *http.Request) {
	s = &Server{Org: s.lightningReadOrg(), Source: s.Source, access: s.dataAccess(r)}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	writeJSON(w, http.StatusOK, lwcLocalObjectSearchPayload{Objects: s.localObjectOptions(query, 50)})
}

func (s *Server) handleLightningLocalRecords(w http.ResponseWriter, r *http.Request) {
	org := s.lightningRequestOrg()
	defer s.rememberLightningObjects(org)
	objectName := strings.TrimSpace(r.URL.Query().Get("object"))
	s = &Server{Org: org, Source: s.Source, access: s.dataAccess(r)}
	if objectName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "object query parameter is required"})
		return
	}
	canonical, object, ok := findOrgObject(s.Org, objectName)
	if !ok || s.access != nil && !s.access.Object(canonical, "isAccessible") {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": fmt.Sprintf("object not found: %s", objectName)})
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	writeJSON(w, http.StatusOK, lwcLocalRecordSearchPayload{
		ObjectAPIName: canonical,
		Records:       s.lwcLocalRecordOptions(canonical, object, query, 50),
	})
}

func (s *Server) ensureLocalOrg() *storage.OrgState {
	if s.Org == nil {
		org := storage.NewOrgState()
		s.Org = &org
	}
	return s.Org
}

func lwcLocalObjectOptions(org *storage.OrgState, query string, limit int) []lwcLocalObjectOption {
	return (&Server{Org: org}).localObjectOptions(query, limit)
}

func (s *Server) localObjectOptions(query string, limit int) []lwcLocalObjectOption {
	org := s.Org
	if org == nil || limit <= 0 {
		return nil
	}
	search := strings.ToLower(strings.TrimSpace(query))
	type candidate struct {
		name, key string
		option    lwcLocalObjectOption
	}
	var matches []candidate
	for name, object := range org.Objects {
		if org.SuppressesSpreadObject(name) {
			continue
		}
		apiName := lwcLocalObjectAPIName(name, object)
		label := labelOrFallback(object.Definition.Label, apiName)
		if search != "" && !strings.Contains(strings.ToLower(apiName+" "+label+" "+object.Definition.PluralLabel), search) {
			continue
		}
		matches = append(matches, candidate{name, strings.ToLower(apiName), lwcLocalObjectOption{
			APIName:     apiName,
			Label:       label,
			PluralLabel: object.Definition.PluralLabel,
			KeyPrefix:   object.Definition.KeyPrefix,
			RecordCount: len(object.Records),
		}})
	}
	sort.Slice(matches, func(i, j int) bool {
		left, right := matches[i], matches[j]
		if left.option.RecordCount != right.option.RecordCount {
			return left.option.RecordCount > right.option.RecordCount
		}
		return left.key < right.key
	})
	out := make([]lwcLocalObjectOption, 0, min(len(matches), limit))
	for _, match := range matches {
		if s.access != nil && !s.access.Object(match.name, "isAccessible") {
			continue
		}
		out = append(out, match.option)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func lwcLocalObjectAPIName(fallback string, object storage.ObjectState) string {
	if strings.TrimSpace(object.Definition.APIName) != "" {
		return object.Definition.APIName
	}
	return fallback
}

func (s *Server) lwcLocalRecordOptions(objectName string, object storage.ObjectState, query string, limit int) []lwcLocalRecordOption {
	if limit <= 0 {
		return nil
	}
	search := strings.ToLower(strings.TrimSpace(query))
	ids := make([]string, 0, len(object.Records))
	for id := range object.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	out := make([]lwcLocalRecordOption, 0)
	for _, id := range ids {
		record := object.Records[storage.ID(id)]
		record.ID = storage.ID(id)
		record.Object = objectName
		if record.System.IsDeleted || s.access != nil && !s.access.Visible(objectName, record) {
			continue
		}
		if s.access != nil {
			record = readableRow(s.access, objectName, record)
		}
		if !lwcLocalRecordMatches(record, search) {
			continue
		}
		out = append(out, lwcLocalRecordOption{
			ID:      string(record.ID),
			APIName: objectName,
			Title:   lwcLocalRecordTitle(record),
			Fields:  lwcLocalRecordFields(record),
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func lwcLocalRecordMatches(record storage.Record, search string) bool {
	if search == "" {
		return true
	}
	if strings.Contains(strings.ToLower(string(record.ID)), search) {
		return true
	}
	if strings.Contains(strings.ToLower(lwcLocalRecordTitle(record)), search) {
		return true
	}
	for _, value := range record.Fields {
		if strings.Contains(strings.ToLower(fmt.Sprint(storageValueJSON(value))), search) {
			return true
		}
	}
	return false
}

func lwcLocalRecordTitle(record storage.Record) string {
	if value, ok := record.Fields["Name"]; ok {
		return fmt.Sprint(storageValueJSON(value))
	}
	return string(record.ID)
}

func lwcLocalRecordFields(record storage.Record) map[string]any {
	fields := map[string]any{}
	for _, name := range []string{"Name"} {
		if value, ok := record.Fields[name]; ok {
			fields[name] = storageValueJSON(value)
		}
	}
	return fields
}
