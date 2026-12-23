package storage

import (
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// policyTestDefinition has a random part of the names a policy lists, in the
// spellings a definition can have, beside fields no policy knows.
func policyTestDefinition(random *rand.Rand, object string, policy *standardFieldPolicyObject, twins bool) ObjectDefinition {
	definition := ObjectDefinition{APIName: object, Fields: map[string]Field{}, Metadata: map[string]string{}}
	add := func(name string) { definition.Fields[name] = Field{APIName: name, Type: FieldString} }
	for _, name := range []string{"Id", "Name", "Other", "Custom__c", "pkg__Custom__c", "Caf\u00e9"} {
		add(name)
	}
	listed := map[string]bool{}
	for name := range policy.featureEnabledFields {
		listed[name] = true
	}
	for name := range policy.absent {
		listed[name] = true
	}
	for name := range policy.plainDeveloperAbsent {
		listed[name] = true
	}
	for name := range policy.gates {
		listed[name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		switch random.Intn(4) {
		case 0:
			add(name)
		case 1:
			add(strings.ToUpper(name))
		case 2:
			add(strings.ToUpper(name[:1]) + name[1:])
		}
		if twins && random.Intn(20) == 0 {
			add(name[:1] + strings.ToUpper(name[1:]))
		}
	}
	return definition
}

func TestPolicyNamesFoundInOnePassMatchFieldResolution(t *testing.T) {
	signatures := []string{
		"", canonicalFeatureSignature([]string{project.StandardFieldEditionDeveloper}),
		canonicalFeatureSignature([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}),
		canonicalFeatureSignature([]string{project.UnspecifiedStandardFieldShape}),
		canonicalFeatureSignature([]string{project.StandardFieldEditionDeveloper, "OrdersEnabled", "Quotes", "MultiCurrency", "Communities", "PersonAccounts"}),
	}
	random := rand.New(rand.NewSource(1222))
	policies := standardFieldPolicies()
	removals, present, resolver := 0, 0, 0
	for _, object := range slices.Sorted(maps.Keys(policies)) {
		policy := policies[object]
		for round := range 6 {
			definition := policyTestDefinition(random, object, policy, round == 5)
			found := policy.presentFeatureNames(definition.Fields)
			for name := range policy.featureEnabledFields {
				if _, exists := ResolveFieldName(definition, "", name); policy.has(&found, name) != exists {
					t.Fatalf("%s.%s: found %v, a field resolves %v", object, name, policy.has(&found, name), exists)
				} else if exists {
					present++
				}
			}
			for _, signature := range signatures {
				want, got := definition.Clone(), definition.Clone()
				for _, names := range [][]string{
					slices.Collect(maps.Keys(policy.absent)), slices.Collect(maps.Keys(policy.plainDeveloperAbsent)), slices.Collect(maps.Keys(policy.gates)),
				} {
					for _, name := range names {
						if standardOptionalFieldEnabledForDefinition(want, name, signature) {
							continue
						}
						if resolved, exists := ResolveFieldName(want, "", name); exists {
							delete(want.Fields, resolved)
							removals++
						}
					}
				}
				if !policy.removeDisabledPolicyFields(&got, signature) {
					resolver++
					if len(got.Fields) != len(definition.Fields) {
						t.Fatalf("%s: fields were removed before the names proved ambiguous", object)
					}
					continue
				}
				if !maps.EqualFunc(got.Fields, want.Fields, func(a, b Field) bool { return a.APIName == b.APIName }) {
					t.Fatalf("%s with %q: %d fields are left, want %d", object, signature, len(got.Fields), len(want.Fields))
				}
			}
		}
	}
	if removals < 1000 || present < 1000 || resolver < 20 {
		t.Errorf("%d removals, %d present names and %d ambiguous definitions are too few", removals, present, resolver)
	}
}

// A name without a namespace has one spelling, and one with a namespace up to
// three. The field found is the one a comparison with all three finds.
func TestResolveFieldNameTriesEachSpellingOnce(t *testing.T) {
	names := []string{"Name", "name", "Size__c", "size__C", "pkg__Size__c", "PKG__size__c", "other__Size__c", "Plain", "plain", "Kind__c", "pkg__Kind__c"}
	all := func(definition ObjectDefinition, namespace, name string) (string, bool) {
		prefixed, stripped := NamespaceTokenName(namespace, name), StripNamespaceToken(namespace, name)
		for _, exact := range []string{prefixed, name} {
			if _, ok := definition.Fields[exact]; ok {
				return exact, true
			}
		}
		for _, spelling := range []string{prefixed, name, stripped} {
			if _, ok := definition.Fields[spelling]; ok {
				return spelling, true
			}
			var match string
			for candidate := range definition.Fields {
				if strings.EqualFold(candidate, spelling) && (match == "" || candidate < match) {
					match = candidate
				}
			}
			if match != "" {
				return match, true
			}
		}
		return "", false
	}
	random := rand.New(rand.NewSource(3))
	found := 0
	for range 4000 {
		definition := ObjectDefinition{Fields: map[string]Field{}}
		for _, name := range names {
			if random.Intn(3) == 0 {
				definition.Fields[name] = Field{APIName: name}
			}
		}
		for _, namespace := range []string{"", "pkg"} {
			name := names[random.Intn(len(names))]
			want, exists := all(definition, namespace, name)
			if !exists {
				continue // Later rules may still find a field.
			}
			found++
			if got, ok := ResolveFieldName(definition, namespace, name); !ok || got != want {
				t.Fatalf("%q under %q = %q %v, want %q of %v", name, namespace, got, ok, want, slices.Sorted(maps.Keys(definition.Fields)))
			}
		}
	}
	if found < 2000 {
		t.Errorf("only %d names were found", found)
	}
}
