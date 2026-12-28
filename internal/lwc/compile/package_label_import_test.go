package compile

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

func packageLabelImportProject(t *testing.T) project.Project {
	t.Helper()
	root := t.TempDir()
	label := func(name string) string {
		path := filepath.Join(root, name+".labels-meta.xml")
		writeCompileFixtureFile(t, path, `<CustomLabels><labels><fullName>`+name+`</fullName><language>en_US</language><value>Text</value></labels></CustomLabels>`)
		return path
	}
	provider := project.Project{Root: root, SourceAPIVersion: "67.0", Namespace: "garden", LabelFiles: []string{label("Other")}}
	artifact, err := packageartifact.Build("garden", "1.0", provider, schema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "garden.json")
	if err := packageartifact.WriteJSON(path, artifact); err != nil {
		t.Fatal(err)
	}
	return project.Project{
		Root: root, SourceAPIVersion: "67.0", LabelFiles: []string{label("LocalOnly"), label("FamilyL13Label")},
		ManagedPackageDependencies: []project.ManagedPackageDependency{
			{Namespace: "garden", ArtifactPath: path, Status: "loaded"},
		},
	}
}

// Adding a section to the import map cannot move subscriber labels into it.
func TestPackageLabelImports(t *testing.T) {
	p := packageLabelImportProject(t)
	cfg, err := loadSalesforceImports(p, []string{
		"@salesforce/label/garden.LocalOnly", "@salesforce/label/GARDEN.LocalOnly",
		"@salesforce/label/c.LocalOnly", "@salesforce/label/unknown.LocalOnly",
		"@salesforce/label/garden.Other", "@salesforce/label/c.Other",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Run("subscriber", func(t *testing.T) {
		if !cfg.Labels["c.LocalOnly"] {
			t.Error("lost subscriber import")
		}
		for _, name := range []string{"garden.LocalOnly", "GARDEN.LocalOnly", "unknown.LocalOnly", "c.Other"} {
			if cfg.Labels[name] {
				t.Errorf("imported %s from the wrong section", name)
			}
		}
	})
	t.Run("provider", func(t *testing.T) {
		if !cfg.Labels["garden.Other"] {
			t.Error("missing qualified package import")
		}
	})
}

// Replay the local and unknown sections from l13_salesforce.json alongside
// the offline package. Only its own label should compile under its name.
func TestPackageLabelBundles(t *testing.T) {
	repo, err := FindRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"59.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			p := packageLabelImportProject(t)
			p.SourceAPIVersion = api
			cases := []struct {
				bundle, label string
				valid         bool
			}{
				{"localLabel", "C.FamilyL13Label", true},
				{"missingSection", "L13MissingNamespace.FamilyL13Label", false},
				{"localOnly", "c.LocalOnly", true},
				{"packageLabel", "garden.Other", true},
				{"wrongOwner", "garden.LocalOnly", false},
			}
			for _, tc := range cases {
				base := filepath.Join(p.Root, "lwc", tc.bundle, tc.bundle)
				writeCompileFixtureFile(t, base+".js", `import { LightningElement } from 'lwc';
					import value from '@salesforce/label/`+tc.label+`';
					export default class Notice extends LightningElement { valueResult = value; }`)
				writeCompileFixtureFile(t, base+".html", `<template><span>{valueResult}</span></template>`)
				writeCompileFixtureFile(t, base+".js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><isExposed>false</isExposed></LightningComponentBundle>`)
				p.LWCFiles = append(p.LWCFiles, base+".js")
				p.LWCHTMLFiles = append(p.LWCHTMLFiles, base+".html")
				p.LWCMetaFiles = append(p.LWCMetaFiles, base+".js-meta.xml")
			}
			results, err := CompileBatch(p, Options{OutDir: t.TempDir(), RepoRoot: repo})
			if err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				result, ok := results["lwc/"+tc.bundle]
				if !ok {
					t.Fatalf("missing bundle %s", tc.bundle)
				}
				if tc.valid {
					if _, compiled := result.Manifest.Modules["c:"+tc.bundle]; result.Err != nil || !compiled {
						t.Errorf("failed to compile %s: %v", tc.label, result.Err)
					}
				} else if result.Err == nil || !strings.Contains(result.Err.Error(), "Invalid reference "+tc.label+" of type label in file "+tc.bundle+".js") {
					t.Errorf("expected invalid label reference for %s, got %v", tc.label, result.Err)
				}
			}
		})
	}
}
