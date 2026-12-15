package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// capi2_subtype/org.tsv:2-4: the discriminator appears in JSON, not on the object.
func TestCapi2OutputSubtypeProbe(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			p.writeClass("CapiSubtypeTest", `@IsTest private class CapiSubtypeTest {
    @IsTest static void probe() {
     ConnectApi.TextSegment s = new ConnectApi.TextSegment(); s.text = 'hi';
     ConnectApi.LinkSegment l = new ConnectApi.LinkSegment();
     ConnectApi.FeedBody b = new ConnectApi.FeedBody();
     Map<String,Object> text = (Map<String,Object>) JSON.deserializeUntyped(JSON.serialize(s));
     Map<String,Object> link = (Map<String,Object>) JSON.deserializeUntyped(JSON.serialize(l));
     Map<String,Object> body = (Map<String,Object>) JSON.deserializeUntyped(JSON.serialize(b));
     System.assertEquals('Text', text.get('type'));
     System.assertEquals('Link', link.get('type'));
     System.assertEquals(null, s.type);
     System.assertEquals(false, body.containsKey('type'));
    }
   }`)
			r := p.run()
			if s := r.Summary(); s.Total != 1 || s.Passed != 1 {
				t.Fatalf("summary=%#v problem=%q", s, firstRunProblem(r))
			}
		})
	}
}

func TestCapi2SubtypeNativeCaptures(t *testing.T) {
	replayCapi2NativeProbes(t, "capi2_subtype", "CapiSubtypeProbe", map[string]string{
		"output-subtype": "probe.cls",
	})
}

// capi2_segments/org.tsv:2-7 covers every direct MessageSegment subtype,
// including the non-instantiable ComplexSegment and explicitly assigned type.
func TestCapi2SegmentSubtypeFamily(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			p.writeClass("CapiSegmentsTest", `@IsTest private class CapiSegmentsTest {
    @IsTest static void probe() {
     Map<String,String> cases = new Map<String,String>{'EntityLinkSegment'=>'EntityLink','FieldChangeNameSegment'=>'FieldChangeName','FieldChangeValueSegment'=>'FieldChangeValue','HashtagSegment'=>'Hashtag','InlineImageSegment'=>'InlineImage','LinkSegment'=>'Link','MarkupBeginSegment'=>'MarkupBegin','MarkupEndSegment'=>'MarkupEnd','MentionSegment'=>'Mention','MoreChangesSegment'=>'MoreChanges','ResourceLinkSegment'=>'ResourceLink','TextSegment'=>'Text'};
     for(String name : cases.keySet()) {
      Object item = Type.forName('ConnectApi.'+name).newInstance();
      Map<String,Object> data = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(item));
      System.assertEquals(cases.get(name), data.get('type'), name);
     }
     ConnectApi.TextSegment s = new ConnectApi.TextSegment(); s.type = ConnectApi.MessageSegmentType.Mention;
     Map<String,Object> data = (Map<String,Object>) JSON.deserializeUntyped(JSON.serialize(s,true));
     System.assertEquals('Text', data.get('type'));
     System.assertEquals(ConnectApi.MessageSegmentType.Mention, s.type);
     List<Object> nested = (List<Object>)JSON.deserializeUntyped(JSON.serialize(new List<ConnectApi.MessageSegment>{s}));
     System.assertEquals('Text', ((Map<String,Object>)nested[0]).get('type'));
    }
   }`)
			r := p.run()
			if s := r.Summary(); s.Total != 1 || s.Passed != 1 {
				t.Fatalf("summary=%#v problem=%q", s, firstRunProblem(r))
			}
		})
	}
}

func TestCapi2SegmentNativeCaptures(t *testing.T) {
	replayCapi2NativeProbes(t, "capi2_segments", "CapiCapture", map[string]string{
		"segment-family": "segments.cls",
		"assigned-field": "assigned.cls",
	})
}

func replayCapi2NativeProbes(t *testing.T, family, class string, sources map[string]string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], "\t") != "api\troute\tcase\tresult" {
		t.Fatal("missing native capture rows or invalid header")
	}
	for _, row := range rows[1:] {
		if len(row) != 4 || row[1] != "istest" || sources[row[2]] == "" {
			t.Fatalf("invalid native capture row: %q", row)
		}
		api, name, want := row[0], row[2], row[3]
		t.Run(api+"/"+name, func(t *testing.T) {
			p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			p.writeClass(class, readTestFile(t, filepath.Join(dir, sources[name])))
			r := p.run()
			if len(r.Suites) != 1 || len(r.Suites[0].Cases) != 1 {
				t.Fatalf("expected one probe result, got %+v", r.Summary())
			}
			entry := r.Suites[0].Cases[0]
			if entry.Status != testreport.StatusFail || entry.Problem == nil || entry.Problem.Type != "System.AssertException" {
				t.Fatalf("expected native observation assertion, got %s, %+v", entry.Status, entry.Problem)
			}
			if got := entry.Problem.Message; got != "Assertion Failed: CAPTURE|"+want {
				t.Fatalf("Salesforce %q; Glade %q", want, got)
			}
		})
	}
}

// Existing native gap all.Announcements.deleteAnnouncement(String,String), API 67.0.
func TestCapi2AnnouncementUserIDProbe(t *testing.T) {
	p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	p.writeClass("CapiAnnouncementTest", `@IsTest private class CapiAnnouncementTest {
  @IsTest static void probe() {
   try { ConnectApi.Announcements.deleteAnnouncement(null, UserInfo.getUserId()); System.assert(false, 'expected argument failure'); }
   catch (ConnectApi.ConnectApiException e) { System.assert(e.getMessage().startsWith('Illegal value for parameter: \'announcementId\':')); }
  }
 }`)
	r := p.run()
	if s := r.Summary(); s.Total != 1 || s.Passed != 1 {
		t.Fatalf("summary=%#v problem=%q", s, firstRunProblem(r))
	}
}
