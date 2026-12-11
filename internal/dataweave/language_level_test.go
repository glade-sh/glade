package dataweave

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNativeEngineResourceLanguageLevel(t *testing.T) {
	rt := requireDataWeaveExecutable(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// Salesforce rejects expression and directive annotations at resource API 61
	// and accepts the same source at resource APIs 62, 63, and 68. The
	// legacy local diagnostic represented the 2.5 level as 2.5.0.
	const annotations = `%dw 2.8
output application/json
@Metadata(key="probeKey")
annotation ProbeKey(value: String)
---
@ProbeKey(value="owned")
{"label":"Glade"}`
	for _, version := range []string{"61.0", "62.0", "63.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			result, err := rt.Execute(ctx, Request{Name: "ownedAnnotations", APIVersion: version, Source: annotations})
			if version == "61.0" {
				var diagnostic *EngineError
				if !errors.As(err, &diagnostic) || diagnostic.Phase != "compile" ||
					!strings.Contains(diagnostic.Message, "Metadata annotations in expressions") ||
					!strings.Contains(diagnostic.Message, "your version level is `2.5.0`") {
					t.Fatalf("expected compile-time language level diagnostic, got %+v, %v", result, err)
				}
				return
			}
			var body struct{ Label string }
			if err != nil || json.Unmarshal(result.Data, &body) != nil || body.Label != "Glade" {
				t.Fatalf("expected annotated expression result, got %q, %v", result.Data, err)
			}
		})
	}

	// Salesforce accepts a newer header on an older resource for unchanged syntax.
	for _, header := range []string{"2.8", "2.9"} {
		t.Run("header_"+header, func(t *testing.T) {
			source := "%dw " + header + "\noutput text/plain\n---\n\"owned\"\n"
			result, err := rt.Execute(ctx, Request{Name: "ownedHeader", APIVersion: "61.0", Source: source})
			if err != nil || strings.TrimSpace(string(result.Data)) != "owned" {
				t.Fatalf("expected header control to execute, got %q, %v", result.Data, err)
			}
		})
	}
}
