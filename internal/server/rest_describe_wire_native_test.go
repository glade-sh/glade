package server_test

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func readNativeRESTDescribe(t *testing.T, profile, api, object string, result any) {
	t.Helper()
	path := filepath.Join("../apextest/testdata/conformance/standard_describe_profiles", profile, "api"+api, "default", "describes.json.gz")
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var capture struct {
		Describes map[string]json.RawMessage `json:"describes"`
	}
	if err := json.NewDecoder(reader).Decode(&capture); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(capture.Describes[object], result); err != nil {
		t.Fatalf("native %s/%s %s describe: %v", profile, api, object, err)
	}
}

func readRESTDescribe(t *testing.T, org *storage.OrgState, api, object string, result any) {
	t.Helper()
	handler := server.New(org)
	defer handler.Close()
	rec := httptest.NewRecorder()
	path := "/services/data/v" + api + ".0/sobjects/" + object + "/describe"
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s describe status = %d, want 200", object, rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), result); err != nil {
		t.Fatal(err)
	}
}

func TestRESTChangeEventCapabilitiesNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		for _, object := range []string{"Account", "Contact", "Order", "PendingOrderSummary"} {
			event := storage.ChangeEventAPIName(object)
			t.Run(api+"/"+event, func(t *testing.T) {
				var native map[string]json.RawMessage
				readNativeRESTDescribe(t, "PU", api, event, &native)
				org := restDescribeProfileOrg(t, "PU")
				if !storage.EnsureChangeEventObject(&org, event) {
					t.Fatalf("could not install %s", event)
				}
				var actual map[string]json.RawMessage
				readRESTDescribe(t, &org, api, event, &actual)
				for _, capability := range []string{"queryable", "createable", "updateable", "deletable"} {
					want := string(native[capability])
					createable := capability == "createable" && object == "PendingOrderSummary"
					if want != strconv.FormatBool(createable) {
						t.Fatalf("native %s = %s, want %t", capability, want, createable)
					}
					if got := string(actual[capability]); got != want {
						t.Errorf("%s = %s, want %s", capability, got, want)
					}
				}
			})
		}
	}
}

type restDescribeFields struct {
	Fields []map[string]json.RawMessage `json:"fields"`
}

func (d restDescribeFields) field(t *testing.T, name string) map[string]json.RawMessage {
	t.Helper()
	for _, field := range d.Fields {
		if string(field["name"]) == `"`+name+`"` {
			return field
		}
	}
	t.Fatalf("describe omitted %s", name)
	return nil
}
