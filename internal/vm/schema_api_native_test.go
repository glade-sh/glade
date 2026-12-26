package vm

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSchemaAPINativeConformance(t *testing.T) {
	file, err := os.Open("testdata/conformance/g2-schema-api/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	for _, row := range rows[1:] {
		storage.EnsureStandardObject(&org, row[3])
	}
	machine := New(nil)
	machine.SetOrg(&org)
	profile := Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user := Object("User")
	user.Fields["Profile"] = profile
	machine.testContext = &TestContext{CurrentUser: user}
	for _, row := range rows[1:] {
		probe, api, surface, object, field, want := row[0], row[1], row[2], row[3], row[4], row[5]
		if surface == "source" {
			continue
		}
		t.Run(strings.Join([]string{probe, api, surface, field}, "/"), func(t *testing.T) {
			machine.currentMethod = Method{ClassName: "SchemaAPIProbe", APIVersion: api, SourceContextBound: true}
			var got string
			switch surface {
			case "describe":
				present := false
				if _, _, ok := machine.describeAPI68ObjectDefinition(object); ok {
					fields := fieldMapGet(t, machine, fieldMapWrapper(t, machine, object))
					_, present = fields.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]
				}
				got = strconv.FormatBool(present)
			case "accessible", "createable", "referenceTo", "namePointing", "relationshipOrder", "searchPrefilterable":
				desc, err := machine.describeFieldValue(object, field)
				if err != nil {
					t.Fatal(err)
				}
				value := desc.Fields[surface]
				switch surface {
				case "referenceTo":
					targets := make([]string, 0, len(value.Coll.GetList()))
					for _, target := range value.Coll.GetList() {
						targets = append(targets, target.Fields["object"].Text)
					}
					encoded, err := json.Marshal(targets)
					if err != nil {
						t.Fatal(err)
					}
					got = string(encoded)
				case "relationshipOrder":
					got = value.String()
				default:
					got = strconv.FormatBool(value.Bool)
				}
			case "access":
				record := Object(object)
				_, _, err := machine.callSObjectMember(record, "get", []Value{String(field)})
				got = nativeSchemaException(t, err)
			case "dynamic-select", "dynamic-where", "dynamic-order", "dynamic-column", "inline-select", "object-query":
				query := fmt.Sprintf("SELECT %s FROM %s LIMIT 1", field, object)
				if surface == "dynamic-where" {
					query = fmt.Sprintf("SELECT Id FROM %s WHERE %s = null LIMIT 1", object, field)
				}
				if surface == "dynamic-order" {
					query = fmt.Sprintf("SELECT Id FROM %s ORDER BY %s LIMIT 1", object, field)
				}
				if surface == "object-query" {
					query = fmt.Sprintf("SELECT Id FROM %s LIMIT 1", object)
				}
				var err error
				if surface == "inline-select" {
					_, err = machine.executeInlineSOQL(query, &Result{})
				} else {
					_, err = machine.executeSOQL(query, &Result{})
				}
				got = nativeSchemaException(t, err)
				if surface == "object-query" || surface == "dynamic-column" {
					got, _, _ = strings.Cut(got, " If you")
				}
			default:
				t.Fatalf("unknown surface %q", surface)
			}
			if got != want {
				t.Errorf("got %q, native %q", got, want)
			}
		})
	}
}

func nativeSchemaException(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return "ok"
	}
	var fault *apexThrowError
	if !errors.As(err, &fault) {
		t.Fatal(err)
	}
	return "System." + strings.TrimPrefix(fault.value.Type, "System.") + ": " + fault.value.Fields["message"].Text
}
