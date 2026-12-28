package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE guest_reference_insert/org.tsv:2-345 istest 50.0,62.0,67.0,68.0.
// Each saved method reports one parent and both DML forms in three sharing modes.
func TestGuestReferenceInsertNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "guest_reference_insert")
	type key struct{ api, stage, id string }
	native := map[key]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		k := key{row["api"], row["stage"], row["id"]}
		run := row["run"]
		if native[k] == nil {
			native[k] = map[string]string{}
		}
		if row["outcome"] == "" || native[k][run] != "" || run != "one" && run != "two" {
			t.Fatalf("invalid capture %v %s", k, run)
		}
		native[k][run] = row["outcome"]
	}
	if len(native) != 172 {
		t.Fatalf("got %d distinct probes", len(native))
	}
	gaps := map[key]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Split(row["api"], ",") {
			for _, id := range strings.Fields(row["id"]) {
				k := key{api, row["stage"], id}
				if native[k] == nil || gaps[k] != "" || row["glade"] == "" {
					t.Fatalf("invalid gap %v", k)
				}
				gaps[k] = row["glade"]
			}
		}
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, stage := range []string{"before", "site"} {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			copyTreePlain(t, filepath.Join(dir, "project-scratch-def.json"), filepath.Join(root, "config", "project-scratch-def.json"))
			base := filepath.Join("force-app", "main", "default")
			classes := []string{"OtherUserTest"}
			count := 5
			if stage == "site" {
				for _, sub := range []string{"objects", "pages", "sites"} {
					copyTreePlain(t, filepath.Join(dir, base, sub), filepath.Join(root, base, sub))
				}
				classes = append(classes, "ReferenceInsertTest", "OwnedParentTest")
				count += 33
			}
			for _, class := range classes {
				path := filepath.Join(base, "classes", class+".cls")
				copyTreePlain(t, filepath.Join(dir, path), filepath.Join(root, path))
				writeFile(t, filepath.Join(root, path+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			for _, tier := range []string{"interpreter", "bound"} {
				t.Run(api+"/"+stage+"/"+tier, func(t *testing.T) {
					defer vm.SetBoundTier(tier == "bound")()
					report := Run(index, Options{SelectedClasses: classes, Parallelism: 1, NoDiskCache: true})
					seen := map[key]bool{}
					matched := 0
					for _, suite := range report.Suites {
						for _, c := range suite.Cases {
							k := key{api, stage, c.ClassName + "." + c.MethodName}
							pair := native[k]
							if seen[k] || len(pair) != 2 || c.Problem == nil {
								t.Fatalf("unexpected, unpaired or missing observation %v", k)
							}
							seen[k] = true
							got := strings.TrimPrefix(c.Problem.Message, "Assertion Failed: ")
							if pair["one"] != pair["two"] && !strings.HasPrefix(k.id, "OtherUserTest.") {
								t.Fatalf("native runs disagree for %v", k)
							}
							if got == pair["one"] || got == pair["two"] {
								matched++
								if gaps[k] != "" {
									t.Errorf("%v matches now, remove its gap", k)
								}
							} else if gaps[k] == "" || got != gaps[k] {
								t.Errorf("%s %s %s %s got %q, want %q or %q", api, stage, tier, k.id, got, pair["one"], pair["two"])
							}
						}
					}
					if len(seen) != count {
						t.Fatalf("ran %d/%d probes: %+v", len(seen), count, report.Summary())
					}
					t.Logf("%d/%d probes match", matched, count)
				})
			}
		}
	}
}

// Communities alone seeds a local Guest without a deployed Site. Keep the
// 0.5.4 insert result for this local user, including partial saves.
func TestLocalGuestLookupInsert(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "guest_reference_insert")
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"64.0"}`)
	copyTreePlain(t, filepath.Join(dir, "project-scratch-def.json"), filepath.Join(root, "config", "project-scratch-def.json"))
	base := filepath.Join("force-app", "main", "default")
	copyTreePlain(t, filepath.Join(dir, base, "objects"), filepath.Join(root, base, "objects"))
	path := filepath.Join(root, base, "classes", "LocalGuestTest.cls")
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>64.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, path, `@IsTest private with sharing class LocalGuestTest {
    @IsTest static void hiddenParent() {
        User guest = [SELECT Id, UserType, ProfileId FROM User WHERE UserType = 'Guest' LIMIT 1];
        System.assertNotEquals(null, guest.ProfileId);
        System.assertEquals(0, [SELECT COUNT() FROM Site WHERE GuestUserId = :guest.Id AND SiteType = 'Visualforce']);
        Shelf__c parent = new Shelf__c(Name = 'shelf');
        insert parent;
        System.runAs(guest) {
            System.assertEquals('Guest', UserInfo.getUserType());
            System.assertEquals(0, [SELECT COUNT() FROM Shelf__c WHERE Id = :parent.Id]);
            Item__c item = new Item__c(Name = 'book', Shelf__c = parent.Id);
            insert item;
            System.assertNotEquals(null, item.Id);
            List<Item__c> items = new List<Item__c>{
                new Item__c(Name = 'empty'), new Item__c(Name = 'map', Shelf__c = parent.Id)};
            List<Database.SaveResult> results = Database.insert(items, false);
            System.assertEquals(2, results.size());
            System.assert(results[0].isSuccess());
            System.assert(results[1].isSuccess());
            System.assertEquals(items[1].Id, results[1].getId());
        }
    }
}`)
	index := loadTestIndex(t, root)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			report := Run(index, Options{SelectedClasses: []string{"LocalGuestTest"}, Parallelism: 1, NoDiskCache: true})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Error(c.Problem.Message)
					}
				}
			}
			if summary := report.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("local guest: %+v", summary)
			}
		})
	}
}

// The same lookup succeeds as the other user and fails as the Site guest.
// NATIVE guest_reference_insert/org.tsv:98-107,154-155 istest 62.0.
func TestSiteGuestOtherUserInsert(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "guest_reference_insert")
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"64.0"}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer","features":["Sites","Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`)
	base := filepath.Join("force-app", "main", "default")
	for _, sub := range []string{"objects", "pages", "sites"} {
		copyTreePlain(t, filepath.Join(dir, base, sub), filepath.Join(root, base, sub))
	}
	path := filepath.Join(root, base, "classes", "OtherUserInsertTest.cls")
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>64.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, path, `@IsTest private class OtherUserInsertTest {
    static String save(Id shelf) {
        Item__c item = new Item__c(Name = 'book', Shelf__c = shelf);
        try {
            insert item;
            System.assertNotEquals(null, item.Id);
            return 'saved';
        } catch (DmlException e) {
            return e.getDmlType(0) + '';
        }
    }
    @IsTest static void otherUser() {
        Shelf__c shelf = new Shelf__c(Name = 'shelf');
        insert shelf;
        User other = [SELECT Id FROM User WHERE Id != :UserInfo.getUserId() LIMIT 1];
        System.runAs(other) {
            System.assertEquals('saved', save(shelf.Id));
        }
    }
    @IsTest static void siteGuest() {
        Shelf__c shelf = new Shelf__c(Name = 'shelf');
        insert shelf;
        User guest = [SELECT Id, ProfileId FROM User WHERE UserType = 'Guest' LIMIT 1];
        System.assertEquals([SELECT GuestUserId FROM Site WHERE SiteType = 'Visualforce' LIMIT 1].GuestUserId, guest.Id);
        System.assertEquals(guest.Id, [SELECT Id FROM User WHERE ProfileId = :guest.ProfileId LIMIT 1].Id);
        System.runAs(guest) {
            System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', save(shelf.Id));
        }
    }
    @IsTest static void loopOrder() {
        List<User> users = Database.query('SELECT Id, UserType FROM User');
        Integer i = 0;
        Boolean seenGuest = false;
        for (User u : [SELECT Id, UserType FROM User WHERE IsActive = true]) {
            System.assertEquals(users[i].Id, u.Id);
            if (u.UserType == 'Guest') seenGuest = true;
            else System.assertEquals(false, seenGuest);
            i++;
        }
        System.assert(seenGuest);
        System.assertEquals(users.size(), i);
    }
}`)
	index := loadTestIndex(t, root)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			report := Run(index, Options{SelectedClasses: []string{"OtherUserInsertTest"}, Parallelism: 1, NoDiskCache: true})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
					}
				}
			}
			if summary := report.Summary(); summary.Total != 3 || summary.Passed != 3 {
				t.Fatalf("other user: %+v", summary)
			}
		})
	}
}
