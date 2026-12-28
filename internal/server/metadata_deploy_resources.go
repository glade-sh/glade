package server

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

func deployMediaType(r *http.Request) string {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return media
}

// Validate the complete options document and archive before publishing the job or its resources.
func (s *Server) deployMultipart(w http.ResponseWriter, r *http.Request) {
	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	boundary := params["boundary"]
	if err != nil || boundary == "" || r.Body == nil {
		writeSalesforceError(w, errInvalidArgumentType, "missing multipart boundary or body")
		return
	}
	reader, err := newDeployMultipartReader(r.Body, boundary)
	if err != nil {
		writeSalesforceError(w, errInvalidArgumentType, err.Error())
		return
	}
	var options map[string]json.RawMessage
	var archive []byte
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeSalesforceError(w, errInvalidArgumentType, err.Error())
			return
		}
		switch part.FormName() {
		case "json", "entity_content":
			if options != nil {
				writeSalesforceError(w, errInvalidArgumentType, "duplicate deploy options")
				return
			}
			request := r.Clone(r.Context())
			request.Body = io.NopCloser(part)
			var ok bool
			options, ok = decodeOptionalJSONObject(w, request)
			if !ok {
				return
			}
		case "file":
			if archive != nil {
				writeSalesforceError(w, errInvalidArgumentType, "duplicate deployment archive")
				return
			}
			archive, err = readDeployFile(part, maxLocalRequestBodyBytes)
			if err != nil {
				writeSalesforceError(w, errInvalidArgumentType, err.Error())
				return
			}
		}
	}
	checkOnly, err := metadataDeployCheckOnly(options)
	if err != nil {
		writeSalesforceError(w, errInvalidArgumentType, err.Error())
		return
	}
	tests, ok := metadataDeployTests(w, options)
	if !ok {
		return
	}
	components, err := readDeployResources(archive)
	if err != nil {
		writeSalesforceError(w, errInvalidArgumentType, err.Error())
		return
	}
	job, err := s.prepareDeploy(r.Context(), components, checkOnly, tests)
	if err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	job = s.publishMetadataJob(job)
	writeJSON(w, http.StatusCreated, map[string]any{"id": job.ID})
}

// NextPart reports io.EOF for a closing delimiter and for missing headers at
// the end of the transport. Give the parser a line break so it can recognize
// a final delimiter at EOF, then use a distinct error for physical exhaustion.
func newDeployMultipartReader(body io.Reader, boundary string) (*multipart.Reader, error) {
	source := bufio.NewReader(body)
	opening := []byte("--" + boundary)
	closing := []byte("--" + boundary + "--")
	for {
		line, err := source.ReadSlice('\n')
		if err != nil {
			return nil, err
		}
		ending := "\n"
		if bytes.HasSuffix(line, []byte("\r\n")) {
			ending = "\r\n"
		}
		delimiter := bytes.TrimRight(line[:len(line)-len(ending)], " \t")
		if bytes.Equal(delimiter, closing) {
			return nil, errors.New("missing deployment archive")
		}
		if bytes.Equal(delimiter, opening) {
			stream := io.MultiReader(bytes.NewReader(line), source, strings.NewReader(ending), missingDeployClose{})
			return multipart.NewReader(stream, boundary), nil
		}
	}
}

type missingDeployClose struct{}

func (missingDeployClose) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

func readDeployFile(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, fmt.Errorf("deployment exceeds %d bytes", limit)
	}
	return data, err
}

func readDeployResources(archive []byte) ([]metadataComponent, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	remaining := int64(maxLocalRequestBodyBytes)
	read := func(name string) ([]byte, error) {
		f, err := zr.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		data, err := readDeployFile(f, remaining)
		remaining -= int64(len(data))
		return data, err
	}
	raw, err := read("package.xml")
	if err != nil {
		return nil, err
	}
	var manifest struct {
		XMLName xml.Name `xml:"Package"`
		Types   []struct {
			Name    string   `xml:"name"`
			Members []string `xml:"members"`
		} `xml:"types"`
	}
	if err := xml.Unmarshal(raw, &manifest); err != nil {
		return nil, err
	}
	var components []metadataComponent
	for _, group := range manifest.Types {
		if group.Name == "ApexClass" || group.Name == "ApexTrigger" {
			folder, ext := "classes/", ".cls"
			if group.Name == "ApexTrigger" {
				folder, ext = "triggers/", ".trigger"
			}
			for _, name := range group.Members {
				if !fs.ValidPath(name) || path.Base(name) != name || strings.TrimSpace(name) != name {
					return nil, errors.New("invalid Apex class member")
				}
				filename := folder + name + ext
				content, err := read(filename)
				if err != nil {
					return nil, err
				}
				meta, err := read(filename + "-meta.xml")
				if err != nil {
					return nil, err
				}
				var descriptor struct {
					XMLName    xml.Name
					APIVersion string `xml:"apiVersion"`
					Status     string `xml:"status"`
				}
				if err := xml.Unmarshal(meta, &descriptor); err != nil {
					return nil, err
				}
				if descriptor.XMLName.Local != group.Name {
					return nil, fmt.Errorf("expected %s descriptor", group.Name)
				}
				inactive := group.Name == "ApexTrigger" && strings.EqualFold(strings.TrimSpace(descriptor.Status), "Inactive")
				components = append(components, metadataComponent{Type: group.Name, FullName: name, FileName: filename, Content: string(content), APIVersion: strings.TrimSpace(descriptor.APIVersion), Inactive: inactive})
			}
			continue
		}
		if group.Name != "StaticResource" {
			return nil, fmt.Errorf("unsupported deployment component type %q", group.Name)
		}
		for _, name := range group.Members {
			if !fs.ValidPath(name) || path.Base(name) != name || strings.TrimSpace(name) != name || visualforce.ValidateStaticResourceName(name) != nil {
				return nil, errors.New("invalid static resource member")
			}
			filename := "staticresources/" + name + ".resource"
			content, err := read(filename)
			if err != nil {
				return nil, err
			}
			meta, err := read(filename + "-meta.xml")
			if err != nil {
				return nil, err
			}
			var descriptor struct {
				XMLName      xml.Name `xml:"StaticResource"`
				ContentType  string   `xml:"contentType"`
				CacheControl string   `xml:"cacheControl"`
			}
			if err := xml.Unmarshal(meta, &descriptor); err != nil {
				return nil, err
			}
			components = append(components, metadataComponent{Type: group.Name, FullName: name, FileName: filename, Content: string(content), ContentType: descriptor.ContentType, CacheControl: descriptor.CacheControl, Deployed: true})
		}
	}
	return components, nil
}

func (m *SourceMetadata) putDeployedResource(c *metadataComponent) {
	m.putToolingComponent(c, map[string]storage.Value{
		"Name": storage.StringValue(c.FullName), "Body": storage.StringValue(c.Content),
		"ContentType": storage.StringValue(c.ContentType), "CacheControl": storage.StringValue(c.CacheControl),
	})
}

func (m *SourceMetadata) nextToolingID(object string) storage.ID {
	o, ok := m.ToolingOrg.Objects[object]
	if !ok {
		return sequenceID(writableToolingDefinition(object).KeyPrefix, 1)
	}
	for n := len(o.Records) + 1; ; n++ {
		id := sequenceID(o.Definition.KeyPrefix, n)
		if _, ok := o.Records[id]; !ok {
			return id
		}
	}
}

func (m *SourceMetadata) ensureWritableToolingObject(object string) {
	if _, ok := m.ToolingOrg.Objects[object]; ok {
		return
	}
	if m.ToolingOrg.Objects == nil {
		m.ToolingOrg = storage.NewOrgState()
	}
	m.ToolingOrg.Objects[object] = storage.ObjectState{Definition: writableToolingDefinition(object)}
}

func writableToolingDefinition(name string) storage.ObjectDefinition {
	if name == "ApexClass" {
		return toolingObjectDefinition("ApexClass", "Apex Class", "01p", []string{"Name", "Body", "BodyCrc", "ApiVersion", "Status", "IsValid", "LengthWithoutComments", "NamespacePrefix"})
	}
	if name == "ApexTrigger" {
		return toolingObjectDefinition("ApexTrigger", "Apex Trigger", "01q", []string{"Name", "Body", "BodyCrc", "ApiVersion", "Status", "IsValid", "LengthWithoutComments", "TableEnumOrId"})
	}
	if name == "MetadataContainer" {
		return toolingObjectDefinition(name, "Metadata Container", "1dc", []string{"Name"})
	}
	return toolingObjectDefinition(name, "Static Resource", "081", []string{"Name", "Body", "ContentType", "CacheControl", "Description"})
}

func (s *Server) createMetadataContainer(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeOptionalJSONObject(w, r)
	if !ok {
		return
	}
	var name string
	for key, raw := range body {
		if !strings.EqualFold(key, "Name") {
			writeSalesforceError(w, errInvalidField, fmt.Sprintf("No such column '%s' on sobject of type MetadataContainer", key))
			return
		}
		if err := json.Unmarshal(raw, &name); err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
	}
	if strings.TrimSpace(name) == "" {
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "REQUIRED_FIELD_MISSING", Message: "Required fields are missing: [Name]", Fields: []string{"Name"}}})
		return
	}
	const object = "MetadataContainer"
	for id, existing := range s.Source.ToolingOrg.Objects[object].Records {
		if existing.Fields["Name"].String == name {
			writeJSON(w, http.StatusBadRequest, []map[string]any{{"errorCode": "DUPLICATE_VALUE", "fields": []string{}, "message": "duplicate value found: Name duplicates value on record with id: " + string(id)}})
			return
		}
	}
	id := s.Source.nextToolingID(object)
	saved := storage.SavedToolingRecord{Object: object, Name: name, ID: id}
	if err := s.saveToolingRecords(saved); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	s.Source.ToolingOrg = s.Source.ToolingOrg.CloneObjectsShallow(0)
	s.Source.putSavedMetadataContainer(saved)
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "success": true, "errors": []string{}})
}
