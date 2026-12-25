package project

import (
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The matcher asks first whether a use can be there at all. That answers every
// source like the matcher of 0.5.0, which compares the declarations of each
// variable name before it looks for the use.
func TestSetupEvidenceOfTheCorpusMatchesTheReleasedMatcher(t *testing.T) {
	found := map[string]int{}
	compare := func(label, text string, metadata bool) {
		scan := setupEvidenceScan{raw: text, metadata: metadata}
		for _, rule := range featureEvidenceRules {
			variants := []map[string]bool{nil}
			if rule.feature == "PersonAccounts" {
				variants = append(variants, map[string]bool{"color__pc": true})
			}
			for _, custom := range variants {
				rule.customPersonFields = custom
				got, want := scan.matches(rule), originalMatchesSetupFeature(rule, text, metadata)
				if got != want {
					t.Fatalf("feature %s in %s: got %v, released %v\n%.2000s", rule.feature, label, got, want, text)
				}
				if got {
					found[rule.feature]++
				}
			}
		}
	}

	// Sources that hold none of these words cannot name any feature. A part of
	// them is compared too, and of the large ones, on which the released matcher
	// takes seconds.
	words := []string{"currencyisocode", "currencytype", "datedconversionrate", "convertcurrency", "person", "__pc", "isportalenabled", "usertype", "territory2", "network", "site."}
	roots, err := filepath.Glob("../*/testdata")
	if err != nil {
		t.Fatal(err)
	}
	files, others := 0, 0
	for _, root := range append(roots, "../../testdata") {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !suggestScannable(d.Name()) {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil || len(data) > suggestMaxFileBytes {
				return nil
			}
			text := string(data)
			folded := strings.ToLower(text)
			named := false
			for _, word := range words {
				named = named || strings.Contains(folded, word)
			}
			if !named || len(text) > 12<<10 {
				if others++; others%20 != 0 {
					return nil
				}
			}
			if ext := strings.ToLower(filepath.Ext(path)); ext == ".cls" || ext == ".trigger" {
				text = stripApexComments(text)
			}
			compare(path, text, strings.HasSuffix(d.Name(), ".xml"))
			files++
			return nil
		})
	}
	if files < 500 {
		t.Fatalf("only %d files", files)
	}
	for _, feature := range []string{"PersonAccounts", "MultiCurrency", "Communities", "Territory2"} {
		if found[feature] == 0 {
			t.Fatalf("no file of the corpus names %s", feature)
		}
	}

	// Declarations, uses and near misses in every order. The corpus seldom
	// declares one name with two types.
	fragments := []string{
		"Account a;", "Contact c = new Contact();", "User u;", "Opportunity o;", "Foo__c f;", "String a;", "Integer c;",
		"Map<String, Account> u;", "List<Foo__c> o;", "return a;", "throw a;", "Account a(", "Account[] rows;", "new Account a;",
		"a.PersonEmail = 'x';", "c.IsPersonAccount", "a.CurrencyIsoCode", "f.get('CurrencyIsoCode')", "rows.put( 'x__pc', 1);",
		"u.IsPortalEnabled = true;", "o.Territory2Id", "u . UserType == 'PowerPartner'", "f.CurrencyIsoCode='USD';",
		"new Account(PersonEmail = 'x');", "new Foo__c(CurrencyIsoCode='USD');", "new User(UserType='CustomerSuccess');",
		"new Opportunity(Territory2Id = null);", "PersonEmail = 'x';", "CurrencyIsoCode", "'a.PersonEmail'", "'IsPortalEnabled'",
		"Schema.getGlobalDescribe().get('Account').getDescribe().fields.getMap().get('CurrencyIsoCode');",
		"Account.SObjectType.getDescribe().fields.getMap().get('PersonEmail');", "Contact.IsPersonAccount", "User.IsPortalEnabled",
		"a.SObjectType.fields.Color__pc", "a.", "PersonHomePhone", "a\u212a.PersonEmail", "ſ.CurrencyIsoCode", "// a.PersonEmail", "/*", "*/", "'",
	}
	random := rand.New(rand.NewSource(1))
	for i := range 1500 {
		var parts []string
		for range 2 + random.Intn(9) {
			part := fragments[random.Intn(len(fragments))]
			switch random.Intn(12) {
			case 0:
				part = strings.ToLower(part)
			case 1:
				part = strings.ToUpper(part)
			}
			parts = append(parts, part)
		}
		separator := []string{" ", "\n", ""}[random.Intn(3)]
		text := strings.Join(parts, separator)
		if random.Intn(2) == 0 {
			text = stripApexComments(text)
		}
		compare(fmt.Sprintf("generated source %d", i), text, false)
	}
	t.Logf("%d files and 1500 generated sources, matches per feature %v", files, found)
}

// Few files use one of the fields. Comparing the declarations of each variable
// name is a pass per name over the file, so it waits until a use is possible.
func TestSetupEvidenceComparesDeclarationsOnlyForAPossibleUse(t *testing.T) {
	var body strings.Builder
	for i := range 200 {
		fmt.Fprintf(&body, "Account row%d;\nBox%d__c box%d;\n", i, i, i)
	}
	compared := func(rule featureEvidence, source string) float64 {
		return testing.AllocsPerRun(1, func() { matchesSetupFeature(rule, source, false) })
	}
	for _, rule := range featureEvidenceRules {
		var use string
		switch rule.feature {
		case "PersonAccounts":
			use = "row0.PersonEmail = 'x';"
		case "MultiCurrency":
			// The last object asked, so every object before it is asked too.
			use = "box199.CurrencyIsoCode = 'x';"
		default:
			continue
		}
		// The word is in the file, only not behind a dot.
		without := compared(rule, body.String()+"String s = 'CurrencyIsoCode PersonEmail';")
		with := compared(rule, body.String()+use)
		if without*3 > with {
			t.Errorf("%s: %.0f allocations without a use, %.0f with one", rule.feature, without, with)
		}
	}
}
