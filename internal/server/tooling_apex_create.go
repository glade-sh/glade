package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// A Tooling create compiles the body at the request version. Keep the source
// and its sidecar together for subsequent compilation and executeAnonymous.
func (s *Server) createToolingApexClass(w http.ResponseWriter, r *http.Request, version string) {
	body, ok := decodeOptionalJSONObject(w, r)
	if !ok {
		return
	}
	var source string
	for field, raw := range body {
		switch strings.ToLower(field) {
		case "body":
			if err := json.Unmarshal(raw, &source); err != nil {
				writeSalesforceError(w, errMalformedJSON, err.Error())
				return
			}
		case "apiversion":
			// The request version supplies the stored version even when this field is supplied.
		default:
			writeSalesforceError(w, errInvalidField, "No such column '"+field+"' on sobject of type ApexClass")
			return
		}
	}
	if strings.TrimSpace(source) == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "Required fields are missing: [Body]")
		return
	}
	parsed := apexast.ParseSource("ApexClass.cls", source)
	for _, d := range parsed.Diagnostics {
		if d.Severity == diagnostic.Error {
			writeApexSaveError(w, d.Message)
			return
		}
	}
	if len(parsed.Declarations) != 1 || (parsed.Kind != apexast.FileKindClass && parsed.Kind != apexast.FileKindEnum && parsed.Kind != apexast.FileKindInterface) {
		writeApexSaveError(w, "Expected one top-level Apex type")
		return
	}
	name := parsed.Declarations[0].Name
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		writeApexSaveError(w, "Invalid Apex name")
		return
	}
	const object = "ApexClass"
	for _, component := range s.Source.Components {
		if component.Type == object && strings.EqualFold(component.FullName, name) {
			writeSalesforceError(w, errDuplicateValue, "Apex type already exists: "+name)
			return
		}
	}
	api := strings.TrimPrefix(version, "v")
	path, err := s.stageToolingClass(name, source, api)
	if err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	published := false
	defer func() {
		if !published {
			os.Remove(path)
			os.Remove(path + "-meta.xml")
		}
	}()
	p := s.Source.Project.WithInputs(nil)
	p.ApexFiles = append(slices.Clone(p.ApexFiles), path)
	objects, err := schema.LoadProject(p)
	if err != nil {
		writeSalesforceError(w, errStoreFailure)
		return
	}
	index, artifacts := typesys.BuildWithArtifacts(p, objects)
	analysis := sema.AnalyzeWithOptions(index, sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true, BuildArtifacts: &artifacts})
	for _, diagnostics := range [][]diagnostic.Diagnostic{index.Diagnostics, analysis.Diagnostics} {
		for _, d := range diagnostics {
			if d.File == path && d.Severity == diagnostic.Error {
				writeApexSaveError(w, d.Message)
				return
			}
		}
	}
	machine, err := apextest.NewProjectRuntimeForRequest(index)
	if err != nil {
		writeApexSaveError(w, err.Error())
		return
	}
	id := s.Source.nextToolingID(object)
	saved := storage.SavedToolingRecord{Object: object, Name: name, ID: id, Body: []byte(source), APIVersion: api}
	if err := s.saveToolingRecords(saved); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	s.Source.Components = slices.Clone(s.Source.Components)
	s.Source.ToolingOrg = s.Source.ToolingOrg.CloneObjectsShallow(0)
	s.Source.putSavedToolingClass(saved, path)
	s.Source.sortAndIndexComponents()
	s.Source.Project = p
	s.setProjectRuntime(index, machine, nil)
	published = true
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "success": true, "errors": []string{}})
}

func writeApexSaveError(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Message: message, Fields: []string{"Body"}}})
}
