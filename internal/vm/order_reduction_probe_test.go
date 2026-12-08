package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// R5G2-22 captures both the deployed setting and the categories in OrderStatus.
func TestOrderReductionProbe(t *testing.T) {
	const enabled = orderProbeSetup + `
List<Order> parents = new List<Order>{
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='MapleDraft'),
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='MapleDraft')
};
insert parents;
insert new OrderItem(OrderId=parents[1].Id, PricebookEntryId=price.Id, Quantity=1, UnitPrice=10);
parents[1].Status='MapleActivated';
update parents[1];
Id draftId = parents[0].Id;
Id activatedId = parents[1].Id;
System.assertEquals('Draft', [SELECT StatusCode FROM Order WHERE Id=:draftId].StatusCode);
System.assertEquals('Activated', [SELECT StatusCode FROM Order WHERE Id=:activatedId].StatusCode);
List<Order> reductions = new List<Order>();
for (Order parent : parents) reductions.add(new Order(AccountId=customer.Id,
    EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='Draft', IsReductionOrder=true, OriginalOrderId=parent.Id));
List<Database.SaveResult> outcome = Database.insert(reductions, false);
System.assertEquals(false, outcome[0].isSuccess());
System.assertEquals(1, outcome[0].getErrors().size());
Database.Error failure = outcome[0].getErrors()[0];
System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, failure.getStatusCode());
System.assertEquals(new List<String>{'OriginalOrderId'}, failure.getFields());
System.assertEquals(' You can\'t create a reduction order while the original order is still in Draft status.', failure.getMessage());
System.assertEquals(true, outcome[1].isSuccess());
`
	const disabled = orderProbeSetup + `
Order parent = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='Draft');
insert parent;
Database.SaveResult outcome = Database.insert(new Order(AccountId=customer.Id, EffectiveDate=Date.today(),
    Pricebook2Id=bookId, Status='Draft', IsReductionOrder=true, OriginalOrderId=parent.Id), false);
System.assertEquals(false, outcome.isSuccess());
System.assertEquals(1, outcome.getErrors().size());
Database.Error failure = outcome.getErrors()[0];
System.assertEquals(StatusCode.INSUFFICIENT_ACCESS_OR_READONLY, failure.getStatusCode());
System.assertEquals(0, failure.getFields().size());
System.assertEquals('You don\'t have permission to create reduction orders.', failure.getMessage());
`
	root := t.TempDir()
	files := map[string]string{
		"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`,
		"force-app/main/default/settings/Order.settings-meta.xml": `<OrderSettings xmlns="http://soap.sforce.com/2006/04/metadata"><enableReductionOrders>true</enableReductionOrders></OrderSettings>`,
		"force-app/main/default/standardValueSets/OrderStatus.standardValueSet-meta.xml": `<StandardValueSet xmlns="http://soap.sforce.com/2006/04/metadata">
<standardValue><fullName>Draft</fullName><label>Draft</label><default>true</default><groupingString>Draft</groupingString></standardValue>
<standardValue><fullName>Activated</fullName><label>Activated</label><default>false</default><groupingString>Activated</groupingString></standardValue>
<standardValue><fullName>MapleDraft</fullName><label>Maple Draft</label><default>false</default><groupingString>Draft</groupingString></standardValue>
<standardValue><fullName>MapleActivated</fullName><label>Maple Activated</label><default>false</default><groupingString>Activated</groupingString></standardValue>
</StandardValueSet>`,
	}
	for name, data := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := schema.LoadProject(loaded)
	if err != nil {
		t.Fatal(err)
	}
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		if api != 62 && api != 67 {
			t.Run(version+"/disabled", func(t *testing.T) {
				runFinanceOrderProbe(t, api, disabled)
			})
		}
		t.Run(version+"/enabled", func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = version
			registry := sobject.BuildDescribeRegistry(metadata)
			for name, describe := range registry.Objects {
				org.Objects[name] = storage.ObjectState{
					Definition: sobject.ToObjectDefinition(describe),
					Records:    make(map[storage.ID]storage.Record),
				}
			}
			storage.EnsureDeterministicPlatformData(&org)
			storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(loaded))
			org.EnableLazyStandardSpread()
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(enabled, CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
