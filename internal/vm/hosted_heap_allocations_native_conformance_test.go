package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

func TestHostedHeapAllocationsNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/hosted_heap_allocations/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 572 {
		t.Fatalf("native allocation rows = %d, err = %v", len(rows), err)
	}
	observations := make(map[string][]string)
	for _, row := range rows[1:] {
		key := strings.Join(row[:3], "/")
		observations[key] = append(observations[key], row[3])
	}
	for _, row := range rows[1:] {
		key := strings.Join(row[:3], "/")
		values := observations[key]
		if len(values) == 0 {
			continue
		}
		delete(observations, key)
		t.Run(key, func(t *testing.T) {
			observationsPerCase := 1
			if key == "58.0/anonymous/analytics_id" {
				observationsPerCase = 2
			}
			if len(values) != observationsPerCase || len(values) == 2 && values[0] == values[1] {
				t.Fatalf("native heap observations = %v, want %d distinct values", values, observationsPerCase)
			}
			api, route, shape := row[0], row[1], row[2]
			want, err := strconv.Atoi(row[3])
			if err != nil {
				t.Fatal(err)
			}
			major := strings.TrimSuffix(api, ".0")
			label := "HostedBoundaryLabels" + major + ".Interaction"
			page := "new PageReference('/apex/HostedBoundaryProbe" + major + "')"
			analytics := "IsvPartners.AppAnalytics.logCustomInteraction(" + label + ".Opened);"
			var warm, operation, verify string
			sample := "Integer after = Limits.getHeapSize();"
			switch shape {
			case "legacy_map_literal_difference":
				checkLegacyHeapMapLiteral(t, api, route, want)
				return
			case "subscriber_map_literal_difference":
				if route != "isTest" {
					t.Fatalf("explicit event delivery requires a saved test, got %q", route)
				}
				checkSubscriberHeapMapLiteral(t, api, want)
				return
			case "queueable_map_literal_difference":
				if route != "isTest" {
					t.Fatalf("Queueable capture requires a saved test, got %q", route)
				}
				checkQueueableHeapMapLiteral(t, api, want)
				return
			case "string_substring":
				checkHeapStringSubstrings(t, api, route, want)
				return
			case "map_literal":
				sample = `Map<String,Object> values = new Map<String,Object>{'a' => 7, 'heap' => Limits.getHeapSize() - before};
Integer after = (Integer) values.get('heap') + before;`
			case "analytics_cold":
				operation = analytics
			case "analytics_warm":
				warm, operation = analytics, analytics
			case "analytics_warm_enum":
				warm, operation = "Object label = "+label+".Opened;", analytics
			case "analytics_id":
				operation = strings.TrimSuffix(analytics, ");") + ", (Id)null);"
			case "analytics_warm_id":
				warm, operation = strings.TrimSuffix(analytics, ");")+", (Id)null);", analytics
			case "page_live_header":
				warm = "PageReference ref = new PageReference('/x');"
				operation = "ref.getHeaders().put('X-Heap', 'x'.repeat(250000));"
				verify = "System.assertEquals(250000, ref.getHeaders().get('X-Heap').length());"
			case "page_live_cookie":
				warm = "PageReference ref = new PageReference('/x');"
				operation = "ref.setCookies(new List<Cookie>{new Cookie('heap', 'x'.repeat(2000), '/', 60, false)});"
				verify = "System.assertEquals(2000, ref.getCookies().get('heap').getValue().length());"
			case "page_constructor":
				operation = "PageReference ref = " + page + ";"
			case "page_failure":
				operation = "try { " + page + ".getContent(); } catch (Exception ex) {}"
			case "page_failure_warm_reference":
				warm = "PageReference ref = " + page + ";"
				operation = "try { ref.getContent(); } catch (Exception ex) {}"
			case "page_failure_external_helper":
				operation = "try { HeapRenderer.render(" + page + "); } catch (Exception ex) {}"
			case "page_failure_repeated":
				operation = "try { " + page + ".getContent(); } catch (Exception ex) {}"
				warm = operation
			case "page_constructor_repeated":
				warm = "PageReference warm = " + page + ";"
				operation = "PageReference ref = " + page + ";"
			default:
				t.Fatalf("unknown native allocation case %q", shape)
			}
			compile := func(source string) ir.Program {
				t.Helper()
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				return program
			}
			machine := New(nil)
			if err := machine.RegisterClass(Class{Name: label, EnumValues: []string{"Opened"}, APIVersion: api}); err != nil {
				t.Fatal(err)
			}
			if shape == "page_failure_external_helper" {
				if err := machine.RegisterClass(Class{
					Name: "HeapRenderer", APIVersion: api,
					Methods: map[string]Method{
						"render": {
							IsStatic: true, APIVersion: api, Access: "public", ReturnType: "Blob",
							Params:  []Param{{Name: "ref", Type: "PageReference"}},
							Program: compile("return ref.getContent();"),
						},
					},
				}); err != nil {
					t.Fatal(err)
				}
			}
			assertion := fmt.Sprintf("System.assertEquals(%d, after - before);", want)
			if len(values) > 1 {
				for _, value := range values[1:] {
					if _, err := strconv.Atoi(value); err != nil {
						t.Fatal(err)
					}
				}
				assertion = "System.assert(new List<Integer>{" + strings.Join(values, ",") + "}.contains(after - before));"
			}
			body := compile(fmt.Sprintf("%s\nInteger before = Limits.getHeapSize();\n%s\n%s\n%s\n%s",
				warm, operation, sample, verify, assertion))
			switch route {
			case "anonymous":
				_, err = machine.Execute(body)
			case "isTest":
				machine.EnableTestContext()
				if err := machine.RegisterClass(Class{
					Name: "HeapAllocationTest", IsTest: true, APIVersion: api,
					Methods: map[string]Method{
						"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: body},
					},
				}); err != nil {
					t.Fatal(err)
				}
				_, err = machine.ExecuteTestInClass(compile("measure();"), "HeapAllocationTest")
			default:
				t.Fatalf("unknown native allocation route %q", route)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
