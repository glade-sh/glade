package sema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestProjectKnowledgeDataCategoryGroupInTrigger(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, "config")
	if err := os.Mkdir(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSemaFile(t, filepath.Join(configDir, "project-scratch-def.json"),
		`{"edition":"Developer","settings":{"knowledgeSettings":{"enableKnowledge":true}}}`)
	classFile := filepath.Join(root, "Probe.cls")
	triggerFile := filepath.Join(root, "ProbeTrigger.trigger")
	const query = "  System.debug([SELECT Id FROM Knowledge__kav WHERE PublishStatus='Draft' WITH DATA CATEGORY Guides__c AT General__c]);"
	writeSemaFile(t, classFile, "public class Probe { public void run() {\n"+query+"\n} }\n")
	writeSemaFile(t, triggerFile, "trigger ProbeTrigger on Account (before insert) {\n"+query+"\n}\n")
	p := project.Project{
		Root:             root,
		ApexFiles:        []string{classFile, triggerFile},
		SourceAPIVersion: "62.0",
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	if index.HasErrors() || len(index.Triggers) != 1 || index.Triggers[0].EffectiveAPIVersion != "62.0" {
		t.Fatalf("expected API 62 source-backed trigger, got triggers=%+v diagnostics=%+v", index.Triggers, index.Diagnostics)
	}

	opts := AnalyzeOptions{BuildArtifacts: &artifacts}
	const want = "Invalid data category group name provided: Guides. There is no category group matching the provided data category group developer name."
	problems := CheckProjectKnowledgeDataCategories(index, p, opts)
	files := map[string]bool{classFile: true, triggerFile: true}
	for _, d := range problems {
		if !files[d.File] || d.Severity != diagnostic.Error || d.Code != "GLADESEMA_QUERY_DATA_CATEGORY" ||
			d.Message != want || d.NativeMessage != want || d.Range == nil || d.Range.Start.Line != 2 || d.Range.Start.Column != 16 {
			t.Errorf("unexpected data category diagnostic: %+v", d)
		}
		delete(files, d.File)
	}
	if len(files) != 0 || len(problems) != 2 {
		t.Errorf("expected one data category diagnostic for each file, missing %v: %+v", files, problems)
	}
	p.DataCategoryGroupFiles = []string{filepath.Join(root, "Guides.datacategorygroup-meta.xml")}
	if got := CheckProjectKnowledgeDataCategories(index, p, opts); len(got) != 0 {
		t.Fatalf("expected the existing category group to resolve in both files: %+v", got)
	}
}

func TestTriggerKnowledgeDataCategoryGroup(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "KnowledgeProbe.trigger")
	writeSemaFile(t, file, "trigger KnowledgeProbe on Account (before insert) {\n    Integer n = [SELECT COUNT() FROM Knowledge__kav WHERE PublishStatus='Draft' WITH DATA CATEGORY Guides__c AT General__c];\n}")
	p := project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{file}}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	index.OrgShapeFeatures = []string{"KnowledgeEnabled"}
	opts := AnalyzeOptions{BuildArtifacts: &artifacts}
	const want = "Invalid data category group name provided: Guides. There is no category group matching the provided data category group developer name."
	ds := CheckProjectKnowledgeDataCategories(index, p, opts)
	if len(ds) != 1 || ds[0].Code != "GLADESEMA_QUERY_DATA_CATEGORY" || ds[0].Severity != diagnostic.Error ||
		ds[0].NativeMessage != want || ds[0].File != file || ds[0].Range == nil ||
		ds[0].Range.Start.Line != 2 || ds[0].Range.Start.Column != 17 {
		t.Fatalf("want missing group error on trigger query, got %+v", ds)
	}
	p.DataCategoryGroupFiles = []string{filepath.Join(root, "Guides.datacategorygroup-meta.xml")}
	if ds := CheckProjectKnowledgeDataCategories(index, p, opts); len(ds) != 0 {
		t.Fatalf("existing category group produced diagnostics: %+v", ds)
	}
}

func TestKnowledgeCategoryGroupInTrigger(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "CategoryProbe.trigger")
	writeSemaFile(t, path, "trigger CategoryProbe on Account (before insert) { List<Knowledge__kav> rows = [SELECT Id FROM Knowledge__kav WITH DATA CATEGORY Guides__c AT General__c]; }")
	p := project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{path}}
	idx, art := typesys.BuildWithArtifacts(p, schema.Schema{})
	idx.OrgShapeFeatures = []string{"KnowledgeEnabled"}
	opts := AnalyzeOptions{BuildArtifacts: &art}
	ds := CheckProjectKnowledgeDataCategories(idx, p, opts)
	if len(ds) != 1 || ds[0].Code != "GLADESEMA_QUERY_DATA_CATEGORY" || ds[0].File != path {
		t.Fatalf("missing group: %v", ds)
	}
	p.DataCategoryGroupFiles = []string{"Guides.datacategorygroup-meta.xml"}
	if ds := CheckProjectKnowledgeDataCategories(idx, p, opts); len(ds) != 0 {
		t.Fatalf("declared group: %v", ds)
	}
}
