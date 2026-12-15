package server

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func validationRows(t *testing.T, dir, name, header string) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != header {
		t.Fatalf("%s: unexpected header", name)
	}
	var rows [][]string
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != strings.Count(header, "\t")+1 {
			t.Fatalf("%s:%d: malformed row", name, i+2)
		}
		rows = append(rows, row)
	}
	return rows
}

func TestToolingDependencyValidationNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/tooling_dependency_validation"
	files := []string{filepath.Join(dir, "CountDependency.cls"), filepath.Join(dir, "CountConsumer.cls")}
	index := typesys.Build(project.Project{Root: dir, SourceAPIVersion: "67.0", ApexFiles: files}, schema.Schema{})
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(index)
	t.Cleanup(func() { handler.Close() })
	replayValidationRequests(t, handler, dir)
}

func replayValidationRequests(t *testing.T, handler *Server, dir string) {
	t.Helper()
	cases := validationRows(t, dir, "cases.tsv", "case\tapi\tmethod\troute\tsource")
	observations := map[string][][]string{}
	for _, row := range validationRows(t, dir, "org.tsv", "case\tapi\trepeat\tutc\tstatus\tcontent_type\tallow\tbody") {
		key := row[0] + "/" + row[1]
		observations[key] = append(observations[key], row)
	}
	for _, c := range cases {
		key := c[0] + "/" + c[1]
		rows := observations[key]
		delete(observations, key)
		t.Run(key, func(t *testing.T) {
			if len(rows) != 2 || rows[0][2] != "1" || rows[1][2] != "2" || !reflect.DeepEqual(rows[0][4:], rows[1][4:]) {
				t.Fatal("expected two independent, agreeing native observations")
			}
			query := url.Values{"anonymousBody": {c[4]}}
			req := httptest.NewRequest(c[2], c[3]+"?"+query.Encode(), nil)
			if c[2] == "SOAP" {
				body := `<executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><String>` + html.EscapeString(c[4]) + `</String></executeAnonymous>`
				req = httptest.NewRequest("POST", c[3], strings.NewReader(soapEnvelope(body)))
				req.Header.Set("Content-Type", "text/xml")
				req.Header.Set("SOAPAction", "executeAnonymous")
			}
			req.Header.Set("Accept", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			native := rows[0]
			expectedBody := native[7]
			if strconv.Itoa(rec.Code) != native[4] || rec.Header().Get("Allow") != native[6] || strings.Split(rec.Header().Get("Content-Type"), ";")[0] != strings.Split(native[5], ";")[0] {
				t.Fatalf("Glade HTTP %d %s; native %s %s", rec.Code, rec.Header().Get("Content-Type"), native[4], native[5])
			}
			if c[2] == "SOAP" {
				var body string
				if err := json.Unmarshal([]byte(expectedBody), &body); err != nil {
					t.Fatal(err)
				}
				got, want := apexSOAPTokens(t, rec.Body.String()), apexSOAPTokens(t, body)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("Glade %s; native %s", rec.Body.String(), body)
				}
				return
			}
			compareDependencyJSON(t, rec.Body.String(), expectedBody)
		})
	}
	if len(observations) > 0 {
		t.Fatal("native observations without a case")
	}
}

func compareDependencyJSON(t *testing.T, actual, expected string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal([]byte(actual), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if object, ok := got.(map[string]any); ok {
		delete(object, "logs") // Glade's local debug output.
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Glade %s native %s", actual, expected)
	}
}

// Compare expanded names, element order, nil attributes and text. Prefix choices
// and the placement of namespace declarations do not change the SOAP message.
func apexSOAPTokens(t *testing.T, body string) []xml.Token {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(body))
	var tokens []xml.Token
	var elements []xml.StartElement
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return tokens
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			elements = append(elements, v.Copy())
			v.Attr = slices.DeleteFunc(v.Attr, func(attr xml.Attr) bool { return attr.Name.Space == "xmlns" || attr.Name.Local == "xmlns" })
			if len(v.Attr) == 0 {
				v.Attr = nil
			}
			tokens = append(tokens, xml.CopyToken(v))
		case xml.EndElement:
			elements = elements[:len(elements)-1]
			tokens = append(tokens, v)
		case xml.CharData:
			// SOAP faultcode holds a QName in character data. Its prefix must
			// resolve at this element, even when no element name uses it.
			if len(elements) > 0 && elements[len(elements)-1].Name.Local == "faultcode" {
				prefix, local, qualified := strings.Cut(string(v), ":")
				if qualified {
					var ns string
					for i := len(elements) - 1; i >= 0 && ns == ""; i-- {
						for _, attr := range elements[i].Attr {
							if attr.Name.Space == "xmlns" && attr.Name.Local == prefix {
								ns = attr.Value
								break
							}
						}
					}
					if ns == "" {
						t.Fatalf("unbound SOAP faultcode %q", v)
					}
					v = xml.CharData("{" + ns + "}" + local)
				}
			}
			if len(strings.TrimSpace(string(v))) != 0 {
				tokens = append(tokens, xml.CopyToken(v))
			}
		}
	}
}
