package connectapifixture

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogMatchesOverloadAndExactJSONArguments(t *testing.T) {
	two := Signature(einsteinMethod, []string{"String", einsteinInput})
	three := Signature(einsteinMethod, []string{"String", "String", einsteinInput})
	path := filepath.Join(t.TempDir(), "responses.json")
	if err := os.WriteFile(path, []byte(fmt.Sprintf(`[
  {"id":"two","signature":%q,"args":["hello",{"inputParams":{"name":"Ada","region":null}}],"result":{}},
  {"id":"three","signature":%q,"args":["hello",null,{"inputParams":{"name":"Ada"}}],"result":null,"error":"offline"}
]`, two, three)), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := Read([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		label, signature, expected string
		args                       []any
	}{
		{"unordered object", two, "two", []any{"hello", json.RawMessage(`{"inputParams":{"region":null,"name":"Ada"}}`)}},
		{"missing map member", two, "", []any{"hello", json.RawMessage(`{"inputParams":{"name":"Ada"}}`)}},
		{"other overload", three, "three", []any{"hello", nil, json.RawMessage(`{"inputParams":{"name":"Ada"}}`)}},
		{"different argument", three, "", []any{"hello", "", json.RawMessage(`{"inputParams":{"name":"Ada"}}`)}},
	} {
		t.Run(c.label, func(t *testing.T) {
			fixture, found, err := catalog.Match(c.signature, c.args)
			if err != nil || found != (c.expected != "") || fixture.ID != c.expected {
				t.Fatalf("match = %q, %v, %v; want %q", fixture.ID, found, err, c.expected)
			}
			if c.expected == "three" && (fixture.Result != nil || fixture.Error != "offline") {
				t.Fatalf("matched legacy error fixture = %#v", fixture)
			}
		})
	}
}

func TestCatalogRejectsAmbiguousAndMalformedFixtures(t *testing.T) {
	signature := Signature(einsteinMethod, []string{"String", einsteinInput})
	success := fmt.Sprintf(`{"id":"greeting","signature":%q,"args":["hello",null],"result":{}}`, signature)
	duplicateID := strings.ReplaceAll(success, "hello", "hi")
	duplicateRequest := strings.ReplaceAll(success, "greeting", "duplicate")
	twoOutcomes := strings.ReplaceAll(success, `"result":{}`, `"result":{},"error":"offline"`)
	for _, c := range []struct {
		json, want string
	}{
		{"[" + success + "," + duplicateID + "]", "duplicate ConnectApi fixture id"},
		{"[" + success + "," + duplicateRequest + "]", "match the same request"},
		{"[" + twoOutcomes + "]", "exactly one result"},
		{"[" + success + "] []", "exactly one JSON document"},
		{strings.ReplaceAll("["+success+"]", einsteinMethod, "ConnectApi.Other.call"), "unsupported signature"},
	} {
		path := filepath.Join(t.TempDir(), "responses.json")
		if err := os.WriteFile(path, []byte(c.json), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read([]string{path}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("Read returned %v, want %q", err, c.want)
		}
	}
}

func TestCatalogCMSDeliverySignatures(t *testing.T) {
	for _, method := range []string{cmsContentForChannel, cmsContentForSite} {
		for _, tc := range []struct {
			types string
			args  string
			valid bool
		}{
			{"String, String, Boolean", `["channel", "article", false]`, true},
			{"String, String, String, Boolean", `["channel", "article", "en_US", false]`, true},
			{"String, String, String, Boolean, Integer, Boolean, Boolean", `["channel", "article", "en_US", true, 1, true, false]`, true},
			{"String, String, Boolean, Integer", `["channel", "article", true, 1]`, false},
		} {
			t.Run(method+"("+tc.types+")", func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "responses.json")
				body := fmt.Sprintf(`[{"id":"article","signature":%q,"args":%s,"result":{}}]`, method+"("+tc.types+")", tc.args)
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
				if _, err := Read([]string{path}); (err == nil) != tc.valid {
					t.Fatalf("Read returned %v, expected valid=%t", err, tc.valid)
				}
			})
		}
	}
}

func TestCatalogCommerceProductSignatures(t *testing.T) {
	const product = "ConnectApi.CommerceCatalog.getProduct"
	const price = "ConnectApi.CommerceStorePricing.getProductPrice"
	const productTypes = "String, String, String, List<String>, Boolean, List<String>, Boolean, Boolean, Boolean"
	for _, tc := range []struct {
		method, types, args, wantError string
	}{
		{product, productTypes, `["store","sku","buyer",["Name"],false,["images"],false,true,false]`, ""},
		{product, productTypes, `["store","sku","buyer",["Name",1],false,null,false,true,false]`, "argument 4 does not match list<string>"},
		{product, "String, String, String", `["store","sku","buyer"]`, "unsupported signature"},
		{price, "String, String, String", `["store","sku","buyer"]`, ""},
		{price, "String, String, String, String", `["store","sku","buyer","USD"]`, "unsupported signature"},
	} {
		signature := tc.method + "(" + tc.types + ")"
		t.Run(signature+"/"+tc.wantError, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "responses.json")
			body := fmt.Sprintf(`[{"id":"product","signature":%q,"args":%s,"result":{}}]`, signature, tc.args)
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Read([]string{path})
			if (tc.wantError == "" && err != nil) ||
				(tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError))) {
				t.Fatalf("Read returned %v, want error containing %q", err, tc.wantError)
			}
		})
	}
	for _, tc := range []struct {
		api            string
		product, price bool
	}{
		{"48.0", false, false},
		{"49.0", true, true},
		{"63.0", true, true},
		{"64.0", true, true},
		{"68.0", true, true},
	} {
		if got := SupportsVersion(product, tc.api); got != tc.product {
			t.Errorf("getProduct fixture at API %s = %t, want %t", tc.api, got, tc.product)
		}
		if got := SupportsVersion(price, tc.api); got != tc.price {
			t.Errorf("getProductPrice fixture at API %s = %t, want %t", tc.api, got, tc.price)
		}
	}
}

func TestCatalogCommerceProductOverloadVersionWindows(t *testing.T) {
	const product = "ConnectApi.CommerceCatalog.getProduct"
	for _, tc := range []struct {
		types string
		first int
		last  int
	}{
		{"String,String,String,List<String>,Boolean,List<String>,Boolean,Boolean,Boolean", 49, 63},
		{"String,String,String,List<String>,List<String>,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean", 57, 64},
		{"String,String,String,List<String>,List<String>,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,String", 64, 65},
		{"String,String,String,List<String>,List<String>,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,Boolean,String", 65, 68},
	} {
		types := strings.Split(tc.types, ",")
		for version := 48; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			want := version >= tc.first && version <= tc.last
			if got := SupportsOverload(product, types, api); got != want {
				t.Errorf("%d-argument getProduct fixture at API %s = %t, want %t", len(types), api, got, want)
			}
		}
	}
}

func TestCatalogCommerceCartDeleteOutcomes(t *testing.T) {
	for _, tc := range []struct {
		method string
		types  []string
		args   string
	}{
		{"deleteCart", []string{"String", "String", "String"}, `["store",null,"basket"]`},
		{"deleteCartItem", []string{"String", "String", "String", "String"}, `["store",null,"basket","line"]`},
	} {
		t.Run(tc.method, func(t *testing.T) {
			callee := "ConnectApi.CommerceCart." + tc.method
			signature := Signature(callee, tc.types)
			for _, api := range []string{"48.0", "49.0", "62.0", "68.0"} {
				if got, want := SupportsOverload(callee, tc.types, api), api != "48.0"; got != want {
					t.Errorf("SupportsOverload at %s = %t, want %t", api, got, want)
				}
			}
			for _, outcome := range []struct {
				name   string
				fields string
				valid  bool
			}{
				{"null", `,"result":null`, true},
				{"error", `,"error":"denied"`, true},
				{"omitted", "", false},
				{"object", `,"result":{}`, false},
				{"both", `,"result":null,"error":"denied"`, false},
				{"blank error", `,"error":" "`, false},
			} {
				t.Run(outcome.name, func(t *testing.T) {
					path := filepath.Join(t.TempDir(), "fixtures.json")
					body := fmt.Sprintf(`[{"id":"delete","signature":%q,"args":%s%s}]`, signature, tc.args, outcome.fields)
					if err := os.WriteFile(path, []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
					if _, err := Read([]string{path}); (err == nil) != outcome.valid {
						t.Fatalf("Read returned %v, want valid = %t", err, outcome.valid)
					}
				})
			}
		})
	}
}
