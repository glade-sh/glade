package server

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func (s *Server) saveToolingRecords(records ...storage.SavedToolingRecord) error {
	next := withToolingRecords(*s.Org, records)
	if err := s.persistOrg(next); err != nil {
		return err
	}
	s.Org.Replace(next)
	return nil
}

func withToolingRecords(next storage.OrgState, records []storage.SavedToolingRecord) storage.OrgState {
	current := slices.Clone(next.Metadata.ToolingRecords)
	for _, record := range records {
		index := slices.IndexFunc(current, func(old storage.SavedToolingRecord) bool {
			return old.ID == record.ID
		})
		if index < 0 {
			current = append(current, record)
		} else {
			current[index] = record
		}
	}
	next.Metadata.ToolingRecords = current
	resource.ApplySavedStaticResources(&next, records)
	return next
}

func (s *Server) restoreToolingRecords() error {
	if s.Org == nil {
		return nil
	}
	saved := s.Org.Metadata.ToolingRecords
	if len(saved) == 0 {
		return nil
	}
	resource.ApplySavedStaticResources(s.Org, saved)
	s.Source.Components = slices.Clone(s.Source.Components)
	s.Source.ToolingOrg = s.Source.ToolingOrg.CloneObjectsShallow(3)
	var sourceErr error
	for _, record := range saved {
		switch record.Object {
		case "MetadataContainer":
			s.Source.putSavedMetadataContainer(record)
		case "StaticResource":
			component := metadataComponent{
				Type: record.Object, FullName: record.Name, ID: record.ID,
				FileName: "staticresources/" + record.Name + ".resource",
				Content:  string(record.Body), ContentType: record.ContentType,
				CacheControl: record.CacheControl, Deployed: true,
			}
			s.Source.putDeployedResource(&component)
		case "ApexClass", "Metadata.ApexClass", storage.SavedActiveTrigger, storage.SavedInactiveTrigger:
			inactive := record.Object == storage.SavedInactiveTrigger
			if inactive {
				record.Object = storage.SavedActiveTrigger
			}
			// Tooling creates fill gaps. A deploy replaces the component.
			if record.Object == "ApexClass" {
				if _, found := s.Source.componentBy[metadataComponentKey(record.Object, record.Name)]; found {
					continue
				}
			}
			record.Object = strings.TrimPrefix(record.Object, "Metadata.")
			path, err := s.stageApex(record.Object, record.Name, string(record.Body), record.APIVersion, inactive)
			if err != nil {
				sourceErr = err
				continue
			}
			s.Source.putSavedApex(&record, path, inactive)
		}
	}
	s.Source.sortAndIndexComponents()
	return sourceErr
}

func (s *Server) installSavedToolingRuntime(index typesys.Index) bool {
	if s.toolingSourceErr != nil {
		s.setProjectRuntime(index, nil, s.toolingSourceErr)
		return true
	}
	if len(s.toolingSources) == 0 {
		return false
	}
	p := s.Source.Project.WithInputs(nil)
	objects, err := schema.LoadProject(p)
	if err != nil {
		s.setProjectRuntime(index, nil, err)
		return true
	}
	index = typesys.Build(p, objects)
	machine, err := apextest.NewProjectRuntimeForRequest(index)
	if err == nil {
		err = resource.ApplyProjectEventSubscribers(s.Org, index, nil)
	}
	s.setProjectRuntime(index, machine, err)
	return true
}

// A replacement can compile the same files while an old request still
// uses them. Only the last server to release a path removes its directory.
var stagedClasses = struct {
	sync.Mutex
	process string
	users   map[string]int
}{process: rand.Text(), users: make(map[string]int)}

func (s *Server) stageToolingClass(name, source, api string) (string, error) {
	return s.stageApex("ApexClass", name, source, api, false)
}

func (s *Server) stageApex(kind, name, source, api string, inactive bool) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("invalid Apex name")
	}
	root := s.Source.Project.Root
	if root == "" {
		root = os.TempDir()
	}
	ext := ".cls"
	if kind == "ApexTrigger" {
		ext = ".trigger"
	}
	status := "Active"
	if inactive {
		status = "Inactive"
	}
	meta := "<" + kind + " xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>" + api + "</apiVersion><status>" + status + "</status></" + kind + ">"
	hash := sha256.New()
	fmt.Fprintf(hash, "%d:%s%d:%s", len(name), name, len(meta), meta)
	hash.Write([]byte(source))
	dir := filepath.Join(root, fmt.Sprintf(".glade-apex-%s-%x", stagedClasses.process, hash.Sum(nil)))
	path := filepath.Join(dir, name+ext)
	stagedClasses.Lock()
	defer stagedClasses.Unlock()
	if s.toolingSources[path] {
		return path, nil
	}
	if stagedClasses.users[path] == 0 {
		if err := os.Mkdir(dir, 0700); err != nil {
			return "", err
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			os.RemoveAll(dir)
			return "", err
		}
		if err := os.WriteFile(path+"-meta.xml", []byte(meta), 0600); err != nil {
			os.RemoveAll(dir)
			return "", err
		}
	}
	if s.toolingSources == nil {
		s.toolingSources = make(map[string]bool)
	}
	s.toolingSources[path] = true
	stagedClasses.users[path]++
	return path, nil
}

func (s *Server) releaseToolingClass(path string) error {
	stagedClasses.Lock()
	defer stagedClasses.Unlock()
	if !s.toolingSources[path] {
		return nil
	}
	delete(s.toolingSources, path)
	stagedClasses.users[path]--
	if stagedClasses.users[path] != 0 {
		return nil
	}
	delete(stagedClasses.users, path)
	return os.RemoveAll(filepath.Dir(path))
}

func (s *Server) releaseToolingSources() (err error) {
	for path := range s.toolingSources {
		err = errors.Join(err, s.releaseToolingClass(path))
	}
	return err
}

func (m *SourceMetadata) putSavedMetadataContainer(record storage.SavedToolingRecord) {
	m.ensureWritableToolingObject(record.Object)
	storage.EnsureMutableObjectRecords(&m.ToolingOrg, record.Object)
	m.addToolingRecord(record.Object, record.ID, map[string]storage.Value{"Name": storage.StringValue(record.Name)})
}

func (m *SourceMetadata) putSavedApex(record *storage.SavedToolingRecord, path string, inactive bool) {
	source := string(record.Body)
	fields := apexToolingSourceFields(record.Name, source, record.APIVersion)
	if record.Object == "ApexTrigger" {
		fields["TableEnumOrId"] = storage.StringValue(triggerObjectName(source))
		if inactive {
			fields["Status"] = storage.StringValue("Inactive")
		}
	} else if m.Project.Namespace != "" {
		fields["NamespacePrefix"] = storage.StringValue(m.Project.Namespace)
	}
	component := metadataComponent{Type: record.Object, FullName: record.Name, FileName: path, ID: record.ID, Content: source, APIVersion: record.APIVersion, Inactive: inactive}
	m.putToolingComponent(&component, fields)
	record.ID = component.ID
	// Classes and triggers can have the same stem.
	files := slices.Clone(m.Project.ApexFiles)
	files = slices.DeleteFunc(files, func(old string) bool { return strings.EqualFold(filepath.Base(old), filepath.Base(path)) })
	m.Project.ApexFiles = append(files, path)
}

func (m *SourceMetadata) putToolingComponent(component *metadataComponent, fields map[string]storage.Value) {
	m.ensureWritableToolingObject(component.Type)
	storage.EnsureMutableObjectRecords(&m.ToolingOrg, component.Type)
	object := m.ToolingOrg.Objects[component.Type]
	key := metadataComponentKey(component.Type, component.FullName)
	replace := slices.IndexFunc(m.Components, func(old metadataComponent) bool {
		return metadataComponentKey(old.Type, old.FullName) == key
	})
	if component.ID == "" {
		if replace < 0 {
			component.ID = m.nextToolingID(component.Type)
		} else {
			component.ID = m.Components[replace].ID
		}
	}
	if replace >= 0 && m.Components[replace].ID != component.ID {
		object.DeleteRecord(m.Components[replace].ID)
	}
	if existing, occupied := object.Records[component.ID]; occupied && (replace < 0 || m.Components[replace].ID != component.ID) {
		// Project inventory IDs are assigned at discovery and can shift when
		// files change. Keep the saved ID and move the conflicting project row.
		existing.ID = m.nextToolingID(component.Type)
		object.PutRecord(existing.ID, existing)
		for i := range m.Components {
			if m.Components[i].Type == component.Type && m.Components[i].ID == component.ID {
				m.Components[i].ID = existing.ID
				break
			}
		}
	}
	m.ToolingOrg.Objects[component.Type] = object
	if replace < 0 {
		m.Components = append(m.Components, *component)
	} else {
		m.Components[replace] = *component
	}
	m.addToolingRecord(component.Type, component.ID, fields)
}
