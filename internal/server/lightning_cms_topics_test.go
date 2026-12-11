package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/connectapifixture"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestLightningWireApexReplaysProjectCMSTopics(t *testing.T) {
	const signature = connectapifixture.CMSByTopicsMethod + "(String, List<String>, Integer, Integer, String, String)"
	fixtures := fmt.Sprintf(`[
	  {"id":"garden-en","signature":%[1]q,"args":["0DB000000000001",["Garden","News"],0,3,"en_US","Bulletin"],
	    "result":{"total":1,"items":[{"managedContentId":"bulletin-one","language":"en_US","contentUrlName":"rain-garden",
	      "contentNodes":{"title":{"nodeType":"Text","value":"Rain garden"},
	        "excerpt":{"nodeType":"RichText","value":"&lt;p&gt;Water slowly.&lt;/p&gt;"},
	        "bannerImage":{"nodeType":"Media","url":"/media/garden.png"}}}]}},
	  {"id":"garden-fr","signature":%[1]q,"args":["0DB000000000001",["Garden","News"],0,3,"fr","Bulletin"],
	    "result":{"total":1,"items":[{"managedContentId":"bulletin-one","language":"fr","contentUrlName":"jardin-pluvial",
	      "contentNodes":{"title":{"nodeType":"Text","value":"Jardin pluvial"}}}]}},
	  {"id":"absent","signature":%[1]q,"args":["0DB000000000001",["Absent"],0,3,"en_US","Bulletin"],
	    "result":{"total":0,"items":[]}},
	  {"id":"no-topics","signature":%[1]q,"args":["0DB000000000001",[],0,3,"en_US","Bulletin"],
	    "error":"No topics were supplied"}
	]`, signature)
	const controller = `public class BulletinView {
    @AuraEnabled(cacheable=true)
    public static ConnectApi.ManagedContentVersionCollection browse(
        List<String> topics, Integer pageSize, Boolean absoluteUrls
    ) {
        if (absoluteUrls) {
            return ConnectApi.ManagedContent.getManagedContentByTopics(
                Network.getNetworkId(), topics, 0, pageSize, UserInfo.getLanguage(), 'Bulletin', true
            );
        }
        return ConnectApi.ManagedContent.getManagedContentByTopics(
            Network.getNetworkId(), topics, 0, pageSize, UserInfo.getLanguage(), 'Bulletin'
        );
    }
}`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeLightningFixtureFile(t, filepath.Join(root, "sfdx-project.json"),
				fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			classFile := filepath.Join(root, "force-app/main/default/classes/BulletinView.cls")
			writeLightningFixtureFile(t, classFile, controller)
			writeLightningFixtureFile(t, classFile+"-meta.xml",
				fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			projectSchema, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			const frenchUser = "005000000000777AAA"
			addUser(&org, frenchUser, "local@example.test", "local@example.test", "Local Reader")
			storage.ApplyOrgShape(&org, []string{"Communities", "NetworksEnabled"})
			network := org.Objects["Network"]
			network.Records["0DB000000000001"] = storage.Record{
				ID: "0DB000000000001", Object: "Network",
				Fields: map[string]storage.Value{
					"Name":          storage.StringValue("Local Community"),
					"Status":        storage.StringValue("Live"),
					"UrlPathPrefix": storage.StringValue("local"),
				},
			}
			org.Objects["Network"] = network
			record := org.Objects["User"].Records[frenchUser]
			record.Fields["LanguageLocaleKey"] = storage.StringValue("fr")
			org.Objects["User"].Records[frenchUser] = record
			handler := newLightningTestServer(t, &org, source)
			handler.SetProjectIndex(typesys.Build(p, projectSchema))
			if handler.runtimeErr != nil {
				t.Fatal(handler.runtimeErr)
			}

			type response struct {
				data, exception, message, fixtureID string
			}
			wire := func(topics, user string, pageSize int, absoluteUrls bool) response {
				t.Helper()
				body := fmt.Sprintf(`{"className":"BulletinView","method":"browse","cacheable":true,"params":{"topics":%s,"pageSize":%d,"absoluteUrls":%t}}`, topics, pageSize, absoluteUrls)
				req := httptest.NewRequest(http.MethodPost, "/lightning/wire/apex", strings.NewReader(body))
				if user != "" {
					req.Header.Set("X-GLADE-User-Id", user)
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				var decoded struct {
					Data  json.RawMessage
					Error *struct {
						Body struct{ Message, ExceptionType string }
					}
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &decoded); rec.Code != http.StatusOK || err != nil {
					t.Fatalf("wire status %d, response %s, error %v", rec.Code, rec.Body.String(), err)
				}
				out := response{data: string(decoded.Data), fixtureID: rec.Header().Get(connectAPIFixtureHeader)}
				if decoded.Error != nil {
					out.exception = decoded.Error.Body.ExceptionType
					out.message = decoded.Error.Body.Message
				}
				return out
			}
			assertContent := func(user, fixtureID, language, slug, title string) {
				t.Helper()
				got := wire(`["Garden","News"]`, user, 3, false)
				var collection struct {
					Total int
					Items []struct {
						ManagedContentID string
						Language         string
						ContentURLName   string
						ContentNodes     map[string]struct{ NodeType, Value, URL string }
					}
				}
				if err := json.Unmarshal([]byte(got.data), &collection); err != nil || got.message != "" ||
					got.fixtureID != fixtureID || collection.Total != 1 || len(collection.Items) != 1 {
					t.Fatalf("wire = %#v, decode %v", got, err)
				}
				item := collection.Items[0]
				if item.ManagedContentID != "bulletin-one" || item.Language != language || item.ContentURLName != slug ||
					item.ContentNodes["title"].NodeType != "Text" || item.ContentNodes["title"].Value != title {
					t.Fatalf("unexpected item %#v", item)
				}
				if language == "en_US" && (item.ContentNodes["excerpt"].NodeType != "RichText" ||
					item.ContentNodes["excerpt"].Value != "&lt;p&gt;Water slowly.&lt;/p&gt;" ||
					item.ContentNodes["bannerImage"].NodeType != "Media" || item.ContentNodes["bannerImage"].URL != "/media/garden.png") {
					t.Fatalf("unexpected rich text or media %#v", item.ContentNodes)
				}
			}
			unconfigured := wire(`["Garden","News"]`, "", 3, false)
			wrongOrder := wire(`["News","Garden"]`, "", 3, false)
			wrongSize := wire(`["Garden","News"]`, "", 4, false)
			sevenArgs := wire(`["Garden","News"]`, "", 3, true)
			servicesPath := filepath.Join(root, ".glade", "services.yml")
			fixturePath := filepath.Join(root, ".glade", "topics.json")
			writeLightningFixtureFile(t, servicesPath, "version: 0\nconnectApiFixtures: [topics.json]\n")
			writeLightningFixtureFile(t, fixturePath, fixtures)

			assertContent("", "garden-en", "en_US", "rain-garden", "Rain garden")
			assertContent(frenchUser, "garden-fr", "fr", "jardin-pluvial", "Jardin pluvial")
			if got := wire(`["Absent"]`, "", 3, false); got != (response{data: `{"items":[],"total":0}`, fixtureID: "absent"}) {
				t.Fatalf("empty result = %#v", got)
			}
			if got := wire(`[]`, "", 3, false); got != (response{data: "null", exception: "ConnectApi.ConnectApiException",
				message: "local ConnectApi fixture no-topics: No topics were supplied", fixtureID: "no-topics"}) {
				t.Fatalf("empty list error = %#v", got)
			}
			for _, tc := range []struct {
				topics   string
				pageSize int
				absolute bool
				want     response
			}{
				{`["News","Garden"]`, 3, false, wrongOrder},
				{`["Garden","News"]`, 4, false, wrongSize},
				{`["Garden","News"]`, 3, true, sevenArgs},
			} {
				if got := wire(tc.topics, "", tc.pageSize, tc.absolute); got != tc.want || got.fixtureID != "" {
					t.Fatalf("unmatched call (%s, %d, %t) = %#v, want %#v", tc.topics, tc.pageSize, tc.absolute, got, tc.want)
				}
			}

			writeLightningFixtureFile(t, fixturePath, strings.Replace(fixtures, "Rain garden", "Rain garden after reload", 1))
			assertContent("", "garden-en", "en_US", "rain-garden", "Rain garden after reload")
			if err := os.Remove(servicesPath); err != nil {
				t.Fatal(err)
			}
			if got := wire(`["Garden","News"]`, "", 3, false); got != unconfigured || got.fixtureID != "" {
				t.Fatalf("removed config result = %#v, want %#v", got, unconfigured)
			}
		})
	}
}
