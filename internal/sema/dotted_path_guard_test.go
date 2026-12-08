package sema

import (
	"math/rand"
	"strings"
	"testing"
)

// The dotted-path helpers return early on a dot count instead of splitting.
// These are the split-first forms they replaced.

func legacySemaLooksLikeSObjectDescribeFieldResultPath(expr string) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) == 5 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType") && semaFieldTokenPart(parts[2]) && strings.EqualFold(parts[3], "fields") && semaFieldTokenPart(parts[4]) {
		return true
	}
	if len(parts) == 4 && strings.EqualFold(parts[0], "SObjectType") && semaFieldTokenPart(parts[1]) && strings.EqualFold(parts[2], "fields") && semaFieldTokenPart(parts[3]) {
		return true
	}
	return false
}

func legacySemaLooksLikeSObjectFieldStringPropertyPath(expr string) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 5 || !semaDescribeFieldStringProperty(parts[len(parts)-1]) {
		return false
	}
	for i := 0; i < len(parts); i++ {
		if !strings.EqualFold(parts[i], "SObjectType") {
			continue
		}
		if i+3 < len(parts) &&
			strings.EqualFold(parts[i+1], "fields") &&
			semaFieldTokenPart(parts[i+2]) &&
			semaDescribeFieldStringProperty(parts[i+3]) &&
			i+4 == len(parts) {
			return true
		}
		if i+4 < len(parts) &&
			semaFieldTokenPart(parts[i+1]) &&
			strings.EqualFold(parts[i+2], "fields") &&
			semaFieldTokenPart(parts[i+3]) &&
			semaDescribeFieldStringProperty(parts[i+4]) &&
			i+5 == len(parts) {
			return true
		}
	}
	return false
}

func TestDottedPathGuardsMatchSplitFirstForms(t *testing.T) {
	check := func(expr string) {
		t.Helper()
		// Every guard relies on this: trimming never removes a dot, so the
		// number of parts is the dot count plus one.
		if got, want := strings.Count(expr, ".")+1, len(strings.Split(strings.TrimSpace(expr), ".")); got != want {
			t.Fatalf("dot count gives %d parts for %q, split gives %d", got, expr, want)
		}
		if got, want := semaLooksLikeSObjectDescribeFieldResultPath(expr), legacySemaLooksLikeSObjectDescribeFieldResultPath(expr); got != want {
			t.Fatalf("describe field result path %q = %v, want %v", expr, got, want)
		}
		if got, want := semaLooksLikeSObjectFieldStringPropertyPath(expr), legacySemaLooksLikeSObjectFieldStringPropertyPath(expr); got != want {
			t.Fatalf("field string property path %q = %v, want %v", expr, got, want)
		}
	}
	accepted := []string{
		"Schema.SObjectType.Account.fields.Name",
		"SObjectType.Account.fields.Name",
		" schema.sobjecttype.Account.FIELDS.Name ",
		"Schema.SObjectType.Account.fields.Name.label",
		"Account.SObjectType.fields.Name.name",
		"SObjectType.Account.fields.Name.RelationshipName",
		"x.Schema.SObjectType.Account.fields.Name.label",
	}
	for _, expr := range accepted {
		check(expr)
	}
	if !semaLooksLikeSObjectDescribeFieldResultPath(accepted[0]) || !semaLooksLikeSObjectDescribeFieldResultPath(accepted[1]) ||
		!semaLooksLikeSObjectFieldStringPropertyPath(accepted[3]) || !semaLooksLikeSObjectFieldStringPropertyPath(accepted[5]) {
		t.Fatal("expected the accepted shapes to match")
	}
	for _, expr := range []string{"", " ", ".", "..", "...", "....", ".....", "value", "a.b", "a.b.c", " . a . b ", "\t.\n", "Label.X", "System.Label.X"} {
		check(expr)
	}
	tokens := []string{"Schema", "schema", "SObjectType", "sobjecttype", "fields", "FIELDS", "Account", "Name", "label", "name", "relationshipName", "x", "", " ", "9", "a b", "é"}
	random := rand.New(rand.NewSource(20261130))
	for range 50000 {
		parts := make([]string, 1+random.Intn(7))
		for i := range parts {
			parts[i] = tokens[random.Intn(len(tokens))]
		}
		check(strings.Join(parts, "."))
	}
}
