package server

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

type reportLayoutObservation struct {
	name              string
	legacyFilter      bool
	API               string
	LayoutCount       int
	LayoutQueryStatus string
	MetadataMatches   []string
	MetadataStatus    string
}

func nativeReportLayoutObservations(t *testing.T) []reportLayoutObservation {
	t.Helper()
	observations := readNativeReportLayoutObservations(t, "org.tsv", 50, 68)
	older := readNativeReportLayoutObservations(t, "native-2026-12-02-api68.tsv", 68, 68)[0]
	older.name += "_2026-12-02"
	older.legacyFilter = true
	return append(observations, older)
}

func readNativeReportLayoutObservations(t *testing.T, fileName string, first, last int) []reportLayoutObservation {
	t.Helper()
	file, err := os.Open("../apextest/testdata/conformance/nulls_order_report_layout_boundary/" + fileName)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != last-first+2 || !slices.Equal(rows[0], []string{"api", "observation"}) {
		t.Fatal("invalid native report-layout matrix")
	}
	observations := make([]reportLayoutObservation, 0, len(rows)-1)
	for i, row := range rows[1:] {
		var observation reportLayoutObservation
		if err := json.Unmarshal([]byte(row[1]), &observation); err != nil {
			t.Fatal(err)
		}
		if row[0] != fmt.Sprintf("%d.0", first+i) || observation.API != row[0] {
			t.Fatalf("invalid native version in row %v", row)
		}
		observation.name = observation.API
		observations = append(observations, observation)
	}
	return observations
}

func TestReportLayoutMetadataSOAPNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	srv := New(&org)
	defer srv.Close()
	for _, want := range nativeReportLayoutObservations(t) {
		t.Run(want.name, func(t *testing.T) {
			body := fmt.Sprintf(`<soapenv:Envelope xmlns:soapenv="%s" xmlns:met="%s">
				<soapenv:Body><met:describeMetadata><met:asOfVersion>%s</met:asOfVersion></met:describeMetadata></soapenv:Body>
				</soapenv:Envelope>`, soapEnvelopeNamespace, metadataSOAPNamespace, want.API)
			req := httptest.NewRequest(http.MethodPost, "/services/Soap/m/"+want.API, strings.NewReader(body))
			req.Header.Set("Content-Type", "text/xml; charset=UTF-8")
			req.Header.Set("SOAPAction", `""`)
			res := httptest.NewRecorder()
			srv.ServeHTTP(res, req)
			if want.MetadataStatus != "OK" || res.Code != http.StatusOK {
				t.Fatalf("native %s, Glade HTTP %d: %s", want.MetadataStatus, res.Code, res.Body.String())
			}
			var got struct {
				Objects []struct {
					Name string `xml:"xmlName"`
				} `xml:"Body>describeMetadataResponse>result>metadataObjects"`
			}
			if err := xml.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			var matches []string
			for _, object := range got.Objects {
				switch object.Name {
				case "ServiceReport", "PrivacyPolicy", "CustomSite":
					matches = append(matches, object.Name)
				case "PrivacyPolicyDefinition":
					if !want.legacyFilter {
						matches = append(matches, object.Name)
					}
				}
			}
			slices.Sort(matches)
			if !slices.Equal(matches, want.MetadataMatches) {
				t.Fatalf("metadata matches %v, native %v", matches, want.MetadataMatches)
			}
		})
	}
}
