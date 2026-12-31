package gladecli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

// Two source projects can have a custom metadata record of one name. A record
// keeps its ID by its file, also when the two exchange their values, when a file
// moves and when the database was made by an earlier release.
func TestDBSameNameRecordsKeepTheirIDs(t *testing.T) {
	const own, moved = "force-app/main/default/customMetadata/Conf.shared.md-meta.xml", "force-app/other/customMetadata/Conf.shared.md-meta.xml"
	for _, kind := range []string{"database", "memory"} {
		t.Run(kind, func(t *testing.T) {
			p := newDevReloadProject(t, "first")
			second := filepath.Join(filepath.Dir(p.root), "second")
			writeTestFile(t, filepath.Join(second, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeTestFile(t, filepath.Join(p.root, "glade.yml"), "project:\n  extraMetadataDirs: [\"../second/force-app\"]\n")
			beside := filepath.Join(second, "force-app/customMetadata/Conf.shared.md-meta.xml")
			write := func(first, other string) {
				writeTestFile(t, filepath.Join(p.root, own), reloadConf(first))
				writeTestFile(t, beside, reloadConf(other))
			}
			write("1", "2")
			db := ""
			if kind == "database" {
				db = filepath.Join(filepath.Dir(p.root), "org.sqlite")
			}
			run := p.start(db)
			ids := func() map[string]storage.ID {
				t.Helper()
				var org storage.OrgState
				if db == "" {
					org = *run.handler.(*server.Server).Org
				} else {
					store, opened, err := openDBStore(io.Discard, db, p.root)
					if err != nil {
						t.Fatal(err)
					}
					_ = store.Close()
					org = opened
				}
				out := map[string]storage.ID{}
				for id, row := range org.Objects["Conf__mdt"].Records {
					if row.Fields["DeveloperName"].String == "shared" {
						out[row.Fields["Value__c"].String] = id
					}
				}
				if len(out) != 2 {
					t.Fatalf("records of one name: %v", out)
				}
				return out
			}
			reload := func() {
				run.reloader.stale = true
				run.reloader.reload(run.handler, &run.output, nil)
			}
			before := ids()
			write("2", "1")
			reload()
			after := ids()
			if after["2"] != before["1"] || after["1"] != before["2"] {
				t.Errorf("after the swap: %v, before it: %v", after, before)
			}
			// A moved file is still the record of its name.
			writeTestFile(t, filepath.Join(p.root, moved), reloadConf("3"))
			if err := os.Remove(filepath.Join(p.root, own)); err != nil {
				t.Fatal(err)
			}
			reload()
			if last := ids(); last["3"] != after["2"] || last["1"] != after["1"] {
				t.Errorf("after the move: %v, before it: %v", last, after)
			}
		})
	}
}

// A file that a loader skips is named at every open, once per command.
func TestDBNamesASkippedFileAtEveryOpen(t *testing.T) {
	for name, path := range map[string]string{
		"Used.featureParameterInteger-meta.xml": "force-app/main/default/featureParameters/Used.featureParameterInteger-meta.xml",
		"Admin.profile-meta.xml":                "force-app/main/default/profiles/Admin.profile-meta.xml",
		"Reader.permissionset-meta.xml":         "force-app/main/default/permissionsets/Reader.permissionset-meta.xml",
	} {
		t.Run(name, func(t *testing.T) {
			p := newDevReloadProject(t, "first")
			db := filepath.Join(filepath.Dir(p.root), "org.sqlite")
			writeTestFile(t, filepath.Join(p.root, path), "<Broken")
			for i := range 3 {
				for _, args := range [][]string{{"db", "inspect"}, {"exec", "Integer x = 1;"}} {
					var stdout, stderr bytes.Buffer
					if code := Run(t.Context(), append(args, "--project", p.root, "--db", db), &stdout, &stderr); code != 0 {
						t.Fatalf("%v: exit %d: %s", args, code, stderr.String())
					}
					if got := stderr.String(); strings.Count(got, "warning: ") != 1 || !strings.Contains(got, name) {
						t.Errorf("round %d, %v: stderr = %q", i, args, got)
					}
				}
			}
		})
	}
}

// BenchmarkDBOpenLargeProject opens a database of a project with 400 objects,
// 12,000 fields and 40 profiles.
//
//	unchanged    nothing differs, as at almost every open
//	read pending a reading command, with a definition the database lacks
//	skipped files the search for a file that a loader skips, at every open
//	broken files  the search among all files, to name one in an error
func BenchmarkDBOpenLargeProject(b *testing.B) {
	root := b.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	write := func(path, body string) {
		if err := writeBenchmarkFile(filepath.Join(base, path), body); err != nil {
			b.Fatal(err)
		}
	}
	if err := writeBenchmarkFile(filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`); err != nil {
		b.Fatal(err)
	}
	var grants strings.Builder
	for object := range 400 {
		name := fmt.Sprintf("Large%03d__c", object)
		write("objects/"+name+"/"+name+".object-meta.xml", reloadObject(name))
		for field := range 30 {
			fieldName := fmt.Sprintf("Field%02d__c", field)
			write("objects/"+name+"/fields/"+fieldName+".field-meta.xml", reloadText(fieldName, 40))
			fmt.Fprintf(&grants, "<fieldPermissions><editable>true</editable><field>%s.%s</field><readable>true</readable></fieldPermissions>", name, fieldName)
		}
	}
	for profile := range 40 {
		write(fmt.Sprintf("profiles/Large%02d.profile-meta.xml", profile), reloadMeta("Profile", grants.String()))
	}
	db := filepath.Join(b.TempDir(), "org.sqlite")
	open := func(b *testing.B, reading bool) {
		store, _, err := openDBStoreWith(io.Discard, db, root, dbOpenOptions{reading: reading})
		if err != nil {
			b.Fatal(err)
		}
		_ = store.Close()
	}
	open(b, false)
	b.Run("unchanged", func(b *testing.B) {
		for b.Loop() {
			open(b, true)
		}
	})
	p, _, err := loadProjectIndex(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("skipped files", func(b *testing.B) {
		for b.Loop() {
			if broken := skippedProjectFile(p); broken != nil {
				b.Fatal(broken)
			}
		}
	})
	b.Run("broken files", func(b *testing.B) {
		for b.Loop() {
			if broken := brokenProjectFile(p); broken != nil {
				b.Fatal(broken)
			}
		}
	})
	write("objects/Large000__c/fields/Field00__c.field-meta.xml", reloadText("Field00__c", 41))
	b.Run("read pending", func(b *testing.B) {
		for b.Loop() {
			open(b, true)
		}
	})
}

func writeBenchmarkFile(path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}
