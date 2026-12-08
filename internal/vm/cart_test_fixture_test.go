package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func cartFixtureStorage(t *testing.T) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	// WebStore and WebCart exist only in the captured Order Management shape
	// (org_commerce_family/org.tsv); a plain org rejects them.
	storage.ApplyOrgShape(&org, []string{"OrderManagement"})
	for _, name := range []string{"Account", "WebStore", "WebCart"} {
		storage.EnsureStandardObject(&org, name)
		object := org.Objects[name]
		object.Records = map[storage.ID]storage.Record{}
		org.Objects[name] = object
	}
	return org
}

func createStorageCartFixture(t *testing.T, org *storage.OrgState) *VM {
	t.Helper()
	machine := New(nil)
	machine.SetOrg(org)
	machine.EnableTestContext()
	if _, handled := machine.cartTestFixture("createCart", []Value{{Kind: ValueObject, Type: "CartExtension.WebStoreTypeEnum", Text: "B2CE"}}); !handled {
		t.Fatal("cart fixture was not created")
	}
	return machine
}

func TestCartFixturePreservesSharedSnapshot(t *testing.T) {
	org := cartFixtureStorage(t)
	account := org.Objects["Account"]
	account.Records["001000000000001"] = storage.Record{ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Original")}}
	org.Objects["Account"] = account
	before := storage.SnapshotRuntimeOrg(&org)
	createStorageCartFixture(t, &org)
	if len(before.Objects["Account"].Records) != 1 {
		t.Fatal("cart creation changed a shared snapshot")
	}
}

func TestCartFixtureAppearsInIndexedQuery(t *testing.T) {
	org := cartFixtureStorage(t)
	cart := org.Objects["WebCart"]
	cart.Definition.Indexes = []storage.IndexDefinition{{Name: "WebCart.Name", Object: "WebCart", Fields: []string{"Name"}}}
	org.Objects["WebCart"] = cart
	storage.RebuildIndexes(&org)
	machine := createStorageCartFixture(t, &org)
	program, err := CompileAnonymous("System.assertEquals(1, [SELECT COUNT() FROM WebCart WHERE Name='My Cart']);")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestCartTestUtilGetCartFromImportedFixture(t *testing.T) {
	org := cartFixtureStorage(t)
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{
		Name: "WebCart",
		Records: []storage.FixtureRecord{{
			ID:     "001000000000001AAA",
			Fields: map[string]storage.Value{"Name": storage.StringValue("Imported cart")},
		}},
	}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}

	program, err := CompileAnonymousWithOptions(`
CartExtension.Cart cart = CartExtension.CartTestUtil.getCart('001000000000001AAA');
System.assertEquals('001000000000001AAA', cart.id);
System.assertEquals('Imported cart', cart.getName());
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestCartTestUtilGetCartWithProjectOverload(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
CartExtension.Cart cart = CartExtension.CartTestUtil.getCart('001000000000001AAA');
System.assertEquals('001000000000001AAA', cart.id);
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.EnableTestContext()
	if err := machine.RegisterMethod(Method{
		Name:       "CartExtension.CartTestUtil.getCart",
		ClassName:  "CartExtension.CartTestUtil",
		ReturnType: "CartExtension.Cart",
		Params:     []Param{{Name: "cartId", Type: "String"}},
		IsStatic:   true,
		Access:     "public",
		APIVersion: "67.0",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestCartTestUtilGetsStoredWebCartWithSharedFixtureID(t *testing.T) {
	const sharedID = "001000000000001"
	org := cartFixtureStorage(t)
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{
		{Name: "Account", Records: []storage.FixtureRecord{{
			ID: sharedID, Fields: map[string]storage.Value{"Name": storage.StringValue("Fixture account")},
		}}},
		{Name: "WebCart", Records: []storage.FixtureRecord{{
			ID: sharedID, Fields: map[string]storage.Value{"Name": storage.StringValue("Fixture cart")},
		}}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	program, err := CompileAnonymous(`
CartExtension.Cart cart = CartExtension.CartTestUtil.getCart('` + sharedID + `');
System.assertEquals('Fixture cart', cart.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
