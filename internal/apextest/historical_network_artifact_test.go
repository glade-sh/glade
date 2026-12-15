package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestHistoricalNetworkInventoryWithBuildArtifacts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"quoteSettings":{"enableQuote":true}}}`)
	dir := filepath.Join(root, "force-app/main/default/classes")
	helper := filepath.Join(dir, "HistoricalNetwork.cls")
	writeFile(t, helper, strings.ReplaceAll(`
public class HistoricalNetwork {
    public static Integer staticField = FIELD_COUNT;
    public Integer instanceField = FIELD_COUNT;
    public static Integer staticBlock;
    static { staticBlock = FIELD_COUNT; }
    public Integer instanceBlock;
    { instanceBlock = FIELD_COUNT; }
    public Integer constructorCount;
    public HistoricalNetwork() { constructorCount = FIELD_COUNT; }
    public Integer setterCount;
    public Integer propertyCount {
        get { return FIELD_COUNT; }
        set { setterCount = FIELD_COUNT; }
    }
    public static String compactError() {
        try {
            Crypto.parseJwe(Blob.valueOf('eyJhbGciOiJFTE0xMjgifQ.e30.'));
        } catch (System.SecurityException e) {
            return e.getMessage();
        }
        return 'no exception';
    }
    public static void querySubscriberPermission() {
        Database.query('SELECT PermissionsAccessSubscriber FROM Profile LIMIT 1');
    }
    public static Integer fieldCount() {
        return FIELD_COUNT;
    }
}
`, "FIELD_COUNT", "Schema.getGlobalDescribe().get('Network').getDescribe().fields.getMap().keySet().size()"))
	writeFile(t, filepath.Join(dir, "HistoricalNetworkTest.cls"), `
@IsTest
private class HistoricalNetworkTest {
    @IsTest static void seesSavedInventory() {
        HistoricalNetwork h = new HistoricalNetwork();
        h.propertyCount = 1;
        System.assertEquals(new List<Integer>{47,47,47,47,47,47,47,47}, new List<Integer>{
            HistoricalNetwork.fieldCount(), HistoricalNetwork.staticField, HistoricalNetwork.staticBlock,
            h.instanceField, h.instanceBlock, h.constructorCount, h.propertyCount, h.setterCount
        });
        System.assertEquals('Invalid JWE compact serialization. Expected 5 dot-separated parts, got 2',
            HistoricalNetwork.compactError());
        HistoricalNetwork.querySubscriberPermission();
    }
}
`)

	for _, api := range []string{"42.0", "042.00"} {
		t.Run(api, func(t *testing.T) {
			writeFile(t, helper+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index, artifacts := typesys.BuildWithArtifacts(p, s)
			run := Run(index, Options{BuildArtifacts: &artifacts, SourceDigests: artifacts.SourceDigests, NoDiskCache: true})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("API 42 saved Network describe: %v", firstRunProblem(run))
			}
		})
	}
}
