package apextest

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The records that external users read and edit, by the external sharing model
// of the object: Customer Community (XfCc), Customer Community Plus (XfCcp),
// Partner Community (XfPc) and guest (XfGu) users on ten custom objects, on
// Account, Contact, Case and Opportunity. The shapes differ in the standard
// objects: N has no object files, F none and an org that turns external models
// off, U declares the internal model only, P, R and
// W the external model Private, Read and ReadWrite, and S adds sharing sets and
// sharing rules. RUN-FACTS.txt has the legend.
//
// Not compared, and unchanged by these rows:
//   - the rights to delete and transfer, and deletes;
//   - what the edition refuses to set up (shares to Customer Community and guest
//     users and their group memberships);
//   - the rights of Customer Community users on Opportunities, which their
//     license excludes, and the direct UserRecordAccess of an Opportunity that an
//     administrator asks for a partner user;
//   - updates by guest users, which fail on the object permission;
//   - a Case of his own Contact that a Customer Community Plus or Partner user did
//     not insert (self): Salesforce lets him edit it when the user existed before
//     the Case and hides it otherwise (external_user_case_lead_sharing). Glade
//     does not know the order and answers as 0.5.0: hidden for Plus users, read
//     and, by the internal model, edit for Partner users;
//   - relationship queries (kin) without permission on the fields, and a relationship of two steps through a hidden record;
//   - Case Contacts that Salesforce fills in from a portal owner or creator (S, mate and gave).
//
// NATIVE external-sharing external_sharing/org.tsv istest 50.0,62.0,67.0,68.0
func TestExternalSharingMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "external_sharing")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		key := row["shape"] + "/" + row["api"]
		if native[key] == nil {
			native[key] = map[string]string{}
		}
		native[key][row["id"]+"."+row["method"]] = row["outcome"]
	}
	if len(native["N/67.0"]) == 0 || !maps.Equal(native["N/67.0"], native["N/68.0"]) {
		t.Fatal("the rows of 67.0 and 68.0 differ")
	}
	for _, api := range []string{"62.0", "67.0"} {
		// Not declaring a model is declaring Private.
		for name, outcome := range native["U/"+api] {
			if outcome != native["N/"+api][name] || outcome != native["P/"+api][name] {
				t.Fatalf("%s %s: the rows of N, U and P differ", api, name)
			}
		}
	}
	for _, run := range []struct{ shape, api string }{{"N", "62.0"}, {"N", "67.0"}, {"R", "62.0"}, {"W", "67.0"}, {"S", "62.0"}, {"F", "62.0"}} {
		t.Run(run.shape+"/"+run.api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+run.api+`"}`)
			// The Sites feature seeds the Guest-type profile that a deployed site creates natively.
			writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  features: [Sites]\n")
			definition := filepath.Join(root, "project-scratch-def.json")
			if run.shape == "F" {
				definition = filepath.Join(root, "shapes", "F", "project-scratch-def.json")
			}
			copyTree(t, definition, filepath.Join(project, "config", "project-scratch-def.json"), run.api)
			copyTree(t, filepath.Join(root, "project", "force-app"), filepath.Join(project, "force-app"), run.api)
			if run.shape != "N" && run.shape != "F" {
				copyTree(t, filepath.Join(root, "shapes", run.shape, "force-app"), filepath.Join(project, "force-app"), run.api)
			}
			selected := []string{"XfCcBTest", "XfCcpBTest", "XfPcBTest", "XfGuBTest"}
			switch run.shape {
			case "N":
				selected = append(selected, "XfCcATest", "XfCcpATest", "XfPcATest", "XfGuATest", "XfLoginTest", "XfGroupTest")
			case "S":
				selected = append(selected, "XfCcATest", "XfCcpATest", "XfGuATest")
			}
			slices.Sort(selected)
			result := Run(loadTestIndex(t, project), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			compared := 0
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					name := suite.Name + "." + test.MethodName
					message := ""
					if test.Problem != nil {
						message = test.Problem.Message
					}
					if test.MethodName == "kin" && run.api != "62.0" {
						continue
					}
					want, got := externalSharingViews(native[run.shape+"/"+run.api][name]), externalSharingViews(message)
					if len(want) == 0 || len(got) == 0 {
						if suite.Name == "XfGroupTest" {
							continue
						}
						t.Errorf("%s: no observation: %s", name, message)
						continue
					}
					for observed, value := range want {
						if externalSharingNotCompared(run.shape, suite.Name, test.MethodName, observed) {
							continue
						}
						compared++
						if got[observed] != value {
							t.Errorf("%s %s = %q, want %q", name, observed, got[observed], value)
						}
					}
				}
			}
			if compared < 500 {
				t.Errorf("compared %d observations", compared)
			}
		})
	}
}

func externalSharingNotCompared(shape, class, method, observed string) bool {
	way, view, _ := strings.Cut(observed, " ")
	update := strings.HasPrefix(view, "update")
	edit := update || view == "asked edit" || view == "self edit"
	switch {
	case class == "XfCcBTest" && method == "opportunity" && (edit || strings.HasSuffix(view, "read")),
		class == "XfCcpBTest" && method == "case" && way == "self",
		class == "XfPcBTest" && method == "case" && way == "self" && edit,
		class == "XfPcBTest" && method == "opportunity" && strings.HasPrefix(view, "asked"),
		strings.HasPrefix(class, "XfGu") && edit,
		shape == "S" && method == "case" && (way == "mate" || way == "gave"):
		return true
	}
	return false
}

// externalSharingViews spells out an observation: for every record the queries
// that return it, the access to read and to edit, as asked by an administrator
// and by the user, and the three updates.
func externalSharingViews(message string) map[string]string {
	_, text, found := strings.Cut(message, "XF ")
	if !found {
		return nil
	}
	text, _, _ = strings.Cut(text, " {")
	out := map[string]string{}
	if strings.HasPrefix(text, "ws:") {
		// kin: "ws:<rows> A=<name> H=<name> ... where:<rows> contacts:<rows>"
		text, _, _ = strings.Cut(strings.ReplaceAll(text, "=xf ", "=xf_"), " um:")
		view := ""
		for _, token := range strings.Fields(text) {
			name, value, _ := strings.Cut(strings.Replace(token, ":", "=", 1), "=")
			if name == "ws" || name == "wo" {
				view = name
			}
			if name != "HA" {
				out[view+" "+name] = value
			}
		}
		return out
	}
	for _, token := range strings.Fields(text) {
		way, value, ok := strings.Cut(token, "=")
		parts := strings.Split(value, "|")
		if !ok || len(parts) != 4 {
			continue
		}
		seen := strings.Split(parts[0], "+")
		for _, view := range []string{"ws", "wo", "um", "sm", "fs", "fo"} {
			out[way+" "+view] = map[bool]string{true: "seen", false: "hidden"}[slices.Contains(seen, view)]
		}
		for i, name := range []string{"asked", "self"} {
			if flags := parts[i+1]; len(flags) > 2 {
				out[way+" "+name+" read"], out[way+" "+name+" edit"] = flags[:1], flags[1:2]
			} else {
				out[way+" "+name+" read"], out[way+" "+name+" edit"] = flags, flags
			}
		}
		for i, status := range strings.Split(parts[3], ",") {
			if i < 3 {
				out[way+" update "+[]string{"with", "without", "user mode"}[i]] = status
			}
		}
	}
	return out
}
