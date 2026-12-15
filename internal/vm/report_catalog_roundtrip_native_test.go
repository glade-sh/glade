package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReportCatalogRoundTripNative(t *testing.T) {
	dir := "../resource/testdata/report_rows_capture/type-catalog-roundtrip"
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		p := strings.SplitN(line, "\t", 4)
		if len(p) != 4 {
			t.Fatalf("bad native row %q", line)
		}
		name := strings.TrimPrefix(p[2], "catalog-roundtrip-")
		if name == p[2] {
			t.Fatalf("bad case %s", p[2])
		}
		rows++
		t.Run(p[0]+"/"+p[1]+"/"+name, func(t *testing.T) {
			version := strings.TrimSuffix(p[0], ".0")
			hasSnapshot := version == "62" || version == "67"
			if !hasSnapshot {
				version = "62"
			}
			before, e := os.ReadFile(filepath.Join(dir, "before-"+name+"-"+version+".json"))
			if e != nil {
				t.Fatal(e)
			}
			after, e := os.ReadFile(filepath.Join(dir, "after-"+name+"-"+version+".json"))
			if e != nil {
				t.Fatal(e)
			}
			input := strings.TrimSpace(string(before))
			literal := strings.ReplaceAll(strings.ReplaceAll(input, `\`, `\\`), `'`, `\'`)
			code := `String raw='` + literal + `';Reports.ReportTypeMetadata b=(Reports.ReportTypeMetadata)JSON.deserialize(raw,Reports.ReportTypeMetadata.class);for(Reports.ReportTypeColumnCategory c:b.getCategories()){for(Reports.ReportTypeColumn f:c.getColumns().values()){if(f.getFilterValues()!=null && !f.getFilterValues().isEmpty()){} }}System.debug('B6JSON|'+JSON.serialize(b));`
			if !hasSnapshot {
				code = `String raw='` + literal + `';
Reports.ReportTypeMetadata b=(Reports.ReportTypeMetadata)JSON.deserialize(raw,Reports.ReportTypeMetadata.class);
String s=String.valueOf(raw==JSON.serialize(b))+'~'+b.getCategories().size()+'~'+
    b.getCategories()[0].getLabel()+'~'+b.getScopeInfo().getDefaultValue()+'~'+
    b.getStandardDateFilterDurationGroups().size();
Integer count=0;
for (Reports.ReportTypeColumnCategory category : b.getCategories()) {
    for (Reports.ReportTypeColumn field : category.getColumns().values()) {
        if (field.getFilterValues()!=null && !field.getFilterValues().isEmpty()) count++;
    }
}
System.debug('B6ROUND|'+s+'~'+count);`
			}
			program, e := CompileAnonymousWithOptions(code, CompileOptions{APIVersion: p[0]})
			if e != nil {
				t.Fatal(e)
			}
			m := New(nil)
			if p[1] == "seealldata" {
				m.EnableTestContext()
				m.SetTestSeeAllData(true)
			}
			out, e := m.Execute(program)
			if e != nil {
				t.Fatal(e)
			}
			if !hasSnapshot {
				if len(out.Debug) != 1 || out.Debug[0] != "B6ROUND|"+p[3] {
					t.Fatalf("catalog round trip: Glade=%q native=%q", out.Debug, p[3])
				}
				return
			}
			if len(out.Debug) != 1 || !strings.HasPrefix(out.Debug[0], "B6JSON|") {
				t.Fatalf("unexpected debug result")
			}
			var got, want any
			if e = json.Unmarshal([]byte(strings.TrimPrefix(out.Debug[0], "B6JSON|")), &got); e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(after, &want); e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("normalized catalog differs from captured native output for %s", name)
			}
		})
	}
	if rows != 19*2*3 {
		t.Fatalf("got %d native rows", rows)
	}
}
