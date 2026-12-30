package gladecli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"modernc.org/sqlite"
)

// projectFault is a file or package of a project that did not load. The index
// goes on without it, but it is no removal: an org that has more than such a
// project keeps what it has.
type projectFault struct {
	message string
	// whole is set when nothing of the project can be used because of it.
	whole bool
	// dependency is set for a declared package that is not there. Such a
	// project can be meant to run without it.
	dependency bool
	path       string
}

func (f *projectFault) Error() string { return f.message }

// findProjectFault returns the first part of the project that did not load.
// Files with Apex are not looked at: apexFault covers their rows.
func findProjectFault(p project.Project, index typesys.Index, rules automation.Index, rulesErr error) *projectFault {
	for _, diag := range index.Diagnostics {
		switch {
		case diag.Code == "GLADESCHEMA001":
			return &projectFault{message: namedFault(p, diag.Message), whole: true}
		case diag.Code == "dependency_load_error":
			return &projectFault{message: diag.Message, dependency: true}
		}
	}
	if len(p.DependencyDiagnostics) != 0 {
		return &projectFault{message: p.DependencyDiagnostics[0].Message, dependency: true}
	}
	if rulesErr != nil {
		return &projectFault{message: rulesErr.Error()}
	}
	for _, diag := range rules.Diagnostics {
		if diag.Code == "GLADEAUTO003" { // a file that could not be loaded
			return &projectFault{message: filepath.ToSlash(diag.File) + ": " + diag.Message}
		}
	}
	return nil
}

// namedFault adds the file that is no XML when the message lacks it.
func namedFault(p project.Project, message string) string {
	if broken := brokenProjectFile(p); broken != nil && !strings.Contains(message, broken.path) {
		return filepath.ToSlash(broken.path) + ": " + message
	}
	return message
}

// brokenProjectFile returns the first metadata file of the project, or of a
// package loaded from source, that cannot be read.
func brokenProjectFile(p project.Project) *projectFault { return findBrokenFile(p, false, nil) }

// refusedFiles are the lists whose loaders refuse a project with a file they
// cannot read. The loader of every other list can skip one without a word.
var refusedFiles = map[string]bool{
	"ObjectFiles": true, "FieldFiles": true, "ValidationRuleFiles": true, "RecordTypeFiles": true, "CustomMetadataFiles": true,
	"GlobalValueSetFiles": true, "StandardValueSetFiles": true, "LabelFiles": true, "TranslationFiles": true,
}

// skippedProjectFile returns the first file that a loader skips. Every open of
// a database asks for it.
func skippedProjectFile(p project.Project) *projectFault {
	return findBrokenFile(p, false, refusedFiles)
}

// findBrokenFile takes a bare ampersand for an error only when strict is set:
// some loaders accept it and others do not.
func findBrokenFile(p project.Project, strict bool, without map[string]bool) *projectFault {
	paths := metadataFiles(p, without)
	broken := make([]error, len(paths))
	var next, first atomic.Int64
	first.Store(int64(len(paths)))
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(paths)) {
		workers.Go(func() {
			for {
				i := next.Add(1) - 1
				// Files after a broken one do not matter.
				if i >= first.Load() {
					return
				}
				data, err := p.ReadFile(paths[i])
				if err == nil {
					err = checkXML(data, strict)
				}
				if err == nil {
					continue
				}
				broken[i] = err
				for known := first.Load(); i < known && !first.CompareAndSwap(known, i); known = first.Load() {
				}
			}
		})
	}
	workers.Wait()
	if i := first.Load(); i < int64(len(paths)) {
		return &projectFault{message: fmt.Sprintf("%s: %v", filepath.ToSlash(paths[i]), broken[i]), path: paths[i]}
	}
	return brokenFeatureParameter(p)
}

// metadataFiles lists the metadata files of the project and of its packages
// with source, but for the lists in without.
func metadataFiles(p project.Project, without map[string]bool) []string {
	var out []string
	lists := reflect.ValueOf(p)
	for i := range lists.NumField() {
		field := lists.Type().Field(i)
		if !field.IsExported() || without[field.Name] || !strings.HasSuffix(field.Name, "Files") && !strings.HasSuffix(field.Name, "Metas") {
			continue
		}
		if paths, ok := lists.Field(i).Interface().([]string); ok {
			for _, path := range paths {
				if isMetadataXML(path) {
					out = append(out, path)
				}
			}
		}
	}
	for _, dependency := range p.ManagedPackageDependencies {
		if dependency.Status == "loaded" && dependency.ArtifactPath == "" && dependency.Project != nil {
			out = append(out, metadataFiles(*dependency.Project, without)...)
		}
	}
	return out
}

func brokenFeatureParameter(p project.Project) *projectFault {
	if path, err := resource.CheckFeatureParameters(p); err != nil {
		return &projectFault{message: fmt.Sprintf("%s: %v", filepath.ToSlash(path), err), path: path}
	}
	for _, dependency := range p.ManagedPackageDependencies {
		if dependency.Status == "loaded" && dependency.ArtifactPath == "" && dependency.Project != nil {
			if broken := brokenFeatureParameter(*dependency.Project); broken != nil {
				return broken
			}
		}
	}
	return nil
}

func isMetadataXML(path string) bool {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, "-meta.xml") {
		return true
	}
	switch filepath.Ext(lower) {
	case ".object", ".labels", ".translation", ".workflow", ".flow", ".profile", ".permissionset", ".permissionsetgroup",
		".tab", ".quickaction", ".layout", ".role", ".group", ".queue", ".network", ".site", ".sharingrules", ".duplicaterule",
		".matchingrule", ".assignmentrules", ".autoresponserules", ".globalvalueset", ".standardvalueset", ".namedcredential", ".remotesite":
		return true
	}
	return false
}

var bareAmpersand = regexp.MustCompile(`&(?:(?:amp|lt|gt|quot|apos|#[0-9]+|#x[0-9a-fA-F]+);)?`)

// checkXML reads the file to its end.
func checkXML(data []byte, strict bool) error {
	if !strict && bytes.IndexByte(data, '&') >= 0 {
		data = bareAmpersand.ReplaceAllFunc(data, func(match []byte) []byte {
			if len(match) == 1 {
				return []byte("&amp;")
			}
			return match
		})
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	elements := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && elements != 0 {
			return nil
		}
		if err != nil {
			return err
		}
		if _, ok := token.(xml.StartElement); ok {
			elements++
		}
	}
}

// memoryFault is findProjectFault for an org in memory. The error is one that
// OrgFromIndex goes on without and that refuses a project with a database.
func memoryFault(p project.Project, index typesys.Index, projectOrg storage.OrgState) (*projectFault, error) {
	scratch := storage.NewOrgState()
	if _, err := resource.ApplyProjectTolerant(&scratch, p); err != nil {
		return nil, errors.New(namedFault(p, err.Error()))
	}
	rules, err := automation.LoadProject(p)
	if fault := findProjectFault(p, index, rules, err); fault != nil {
		return fault, nil
	}
	if broken := brokenProjectFile(p); broken != nil {
		return broken, nil
	}
	if len(index.CustomMetadataRecords) != 0 {
		probe := projectOrg.CloneObjectsShallow(1)
		if err := storage.ApplyCustomMetadataRecords(&probe, index.CustomMetadataRecords, index.DeclaredPackageNamespaces()...); err != nil {
			return &projectFault{message: err.Error()}, nil
		}
	}
	return nil, nil
}

// apexFault reports a class or trigger that has no symbol because of an error.
func apexFault(index typesys.Index) bool {
	return slices.ContainsFunc(index.Diagnostics, func(diag diagnostic.Diagnostic) bool { return diag.Severity == diagnostic.Error })
}

// blocks says why the org must not take the project, or returns nil.
func (f *projectFault) blocks(org, projectOrg storage.OrgState) error {
	if f == nil {
		return nil
	}
	if f.whole {
		return f
	}
	if removed := storage.ProjectWouldRemove(org, projectOrg); removed != "" {
		return &projectFault{message: f.message + " (without this file the project lacks " + removed + ")"}
	}
	return nil
}

// dbWarner tells a person once per command that a database goes on with older
// definitions than its project has.
type dbWarner struct {
	w    io.Writer
	mu   sync.Mutex
	said map[string]bool
}

func newDBWarner(w io.Writer) *dbWarner { return &dbWarner{w: w, said: make(map[string]bool)} }

func (d *dbWarner) kept(path string, reason error) {
	if d == nil || d.w == nil || reason == nil {
		return
	}
	d.say(fmt.Sprintf("warning: %s keeps its older objects, fields, rules and labels, not those of the project: %s\n", filepath.ToSlash(path), keptReason(reason)))
}

// lacks says that a file of the project did not load and that the database
// has no earlier version of it.
func (d *dbWarner) lacks(path string, reason error) {
	fault, ok := errors.AsType[*projectFault](reason)
	if d == nil || d.w == nil || !ok || fault.dependency {
		return
	}
	d.say(fmt.Sprintf("warning: %s lacks a part of the project: %s\n", filepath.ToSlash(path), keptReason(fault)))
}

func (d *dbWarner) say(message string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.said[message] {
		d.said[message] = true
		fmt.Fprint(d.w, message)
	}
}

func (d *dbWarner) warned() bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.said) != 0
}

// keptReason is one line with what is wrong and what to do.
func keptReason(err error) string {
	var lost destructiveSchemaRefresh
	var fault *projectFault
	var sqliteErr *sqlite.Error
	switch {
	case errors.As(err, &lost):
		return "the project does not declare objects that have records: " + lost.objects() + ". Declare them, or start with a new database file."
	case errors.As(err, &fault):
		return strings.TrimRight(fault.message, ".") + ". Correct the file and try again."
	case errors.As(err, &sqliteErr):
		return "the database cannot be written now (" + err.Error() + "). Open it again when the file is writable and no other process holds it."
	}
	return strings.TrimRight(strings.ReplaceAll(err.Error(), "\n", " "), ".") + ". Correct this and try again."
}

// objects lists the objects with their number of records.
func (e destructiveSchemaRefresh) objects() string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(e.dropped)) {
		out = append(out, fmt.Sprintf("%s (%d)", name, e.dropped[name]))
	}
	return joinWords(out)
}
