package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// boundBody is one body of testdata/bound_bodies. SELF is the class it is in.
type boundBody struct{ name, members, body string }

func readBoundBodies(t *testing.T) (classes map[string]string, files map[string][]boundBody) {
	t.Helper()
	paths, err := filepath.Glob("testdata/bound_bodies/*.txt")
	if err != nil || len(paths) < 2 {
		t.Fatalf("%d files, %v", len(paths), err)
	}
	classes, files = map[string]string{}, map[string][]boundBody{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(path) == "classes.txt" {
			for _, part := range strings.Split("\n"+string(raw), "\n=== ")[1:] {
				name, source, _ := strings.Cut(part, "\n")
				classes[strings.TrimSpace(name)] = source
			}
			continue
		}
		for _, part := range strings.Split("\n"+string(raw), "\n### ")[1:] {
			name, text, _ := strings.Cut(part, "\n")
			b := boundBody{name: strings.TrimSpace(name), body: text}
			if rest, ok := strings.CutPrefix(text, "members:\n"); ok {
				b.members, b.body, _ = strings.Cut(rest, "\n---\n")
			}
			files[filepath.Base(path)] = append(files[filepath.Base(path)], b)
		}
	}
	return classes, files
}

// writeBoundBodies gives every body a class with a static and an instance
// method, and a test class with two tests that run both, one of them three
// times.
func writeBoundBodies(t *testing.T, api string, classes map[string]string, bodies []boundBody) (root string, names map[string]string) {
	t.Helper()
	root, names = t.TempDir(), map[string]string{}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	base := filepath.Join(root, "force-app/main/default")
	write := func(name, source string) {
		writeFile(t, filepath.Join(base, "classes", name+".cls"), source)
		writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"),
			`<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	for name, source := range classes {
		write(name, source)
	}
	for i, b := range bodies {
		if b.name == "trigger_flow" {
			writeFile(t, filepath.Join(base, "triggers/AccountHand.trigger"), `trigger AccountHand on Account (before insert, after insert, after update) {
	Integer total = 5;
	if (Trigger.isBefore) { Handler.before(Trigger.new); } else { Handler.after(Trigger.newMap, Trigger.oldMap); }
	System.debug('trigger ' + total + Handler.depth);
}`)
		}
		class, test := fmt.Sprintf("S%03d", i), fmt.Sprintf("T%03d", i)
		names[test] = b.name
		self := strings.NewReplacer("SELF", class)
		write(class, self.Replace("public class SELF {\n"+b.members+"\n\tpublic static String run() {\n"+b.body+"\n\t}\n\tpublic String inst() {\n"+b.body+"\n\t}\n}\n"))
		write(test, self.Replace(`@IsTest
private class `+test+` {
	@IsTest static void loops() {
		for (Integer r = 0; r < 3; r++) {
			try { System.debug(SELF.run()); } catch (Exception e) { System.debug('caught ' + Env.fault(e)); }
			Env.said();
			try { System.debug(new SELF().inst()); } catch (Exception f) { System.debug('caught ' + Env.fault(f)); }
			Env.said();
		}
	}
	@IsTest static void bare() {
		System.debug(new SELF().inst());
		System.debug(SELF.run());
	}
}
`))
	}
	return root, names
}

func compareBoundBodies(t *testing.T, api string, verify bool) {
	classes, files := readBoundBodies(t)
	for file, bodies := range files {
		t.Run(strings.TrimSuffix(file, ".txt"), func(t *testing.T) {
			root, names := writeBoundBodies(t, api, classes, bodies)
			want := runProgram(t, root, false, false)
			got := runProgram(t, root, true, verify)
			if len(want) != 2*len(bodies) {
				t.Errorf("%d tests ran, want %d", len(want), 2*len(bodies))
			}
			for test, lines := range want {
				class, method, _ := strings.Cut(test, ".")
				if slices.Equal(got[test], lines) {
					continue
				}
				for i := 0; i < max(len(lines), len(got[test])); i++ {
					if a, b := lineAt(lines, i), lineAt(got[test], i); a != b {
						t.Errorf("%s %s line %d\nwant  %s\nbound %s", names[class], method, i, a, b)
					}
				}
			}
		})
	}
}

// Small bodies say the same in both tiers, on every pass and in another test.
func TestBoundBodiesSayTheSame(t *testing.T) { compareBoundBodies(t, "67.0", false) }

// The same with every kept answer and every value it gives compared with the
// interpreter's own. A difference fails the test.
func TestBoundBodiesKeepRightAnswers(t *testing.T) { compareBoundBodies(t, "67.0", true) }

func TestBoundBodiesSayTheSameAtOldVersions(t *testing.T) { compareBoundBodies(t, "61.0", false) }
