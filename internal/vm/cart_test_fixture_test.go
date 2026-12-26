package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func cartFixtureStorage(t *testing.T) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	const api = "67.0"
	native := testutil.VersionedTSV(t, "../apextest/testdata/conformance/org_commerce_family/versioned-org.tsv", api)
	plain := storage.NewOrgState()
	org.APIVersion, plain.APIVersion = api, api
	storage.ApplyProjectOrgShape(&plain, nil)
	storage.ApplyOrgShape(&org, []string{"OrderManagement"})
	checked := 0
	for line := range strings.SplitSeq(native, "\n") {
		row := strings.Split(line, "\t")
		name := row[0]
		if name != "WebStore" && name != "WebCart" {
			continue
		}
		if len(row) != 5 || row[2] != "00Q" || row[4] != "111" ||
			plain.AllowsStandardObject(name) != (row[2][0] == '1') || org.AllowsStandardObject(name) != (row[4][0] == '1') {
			t.Fatalf("%s API %s isTest availability differs from native %v", name, api, row)
		}
		checked++
	}
	if checked != 2 {
		t.Fatalf("read %d native WebStore/WebCart rows, want 2", checked)
	}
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

func TestCartTestUtilLoadsStoredItemDeliveryGroup(t *testing.T) {
	for _, field := range []string{"CartDeliveryGroupId", "cartdeliverygroupid"} {
		t.Run(field, func(t *testing.T) {
			org := cartFixtureStorage(t)
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			cart, ok := machine.cartTestFixture("createCart", nil)
			if !ok {
				t.Fatal("cart fixture was not created")
			}
			for _, record := range org.Objects["CartItem"].Records {
				group := record.Fields["CartDeliveryGroupId"]
				delete(record.Fields, "CartDeliveryGroupId")
				record.Fields[field] = group
			}
			loaded, ok := machine.cartTestFixture("getCart", []Value{cart.Fields["id"]})
			if !ok {
				t.Fatal("cart fixture was not loaded")
			}
			groups := loaded.Fields["__cartList_getcartdeliverygroups"].Fields[cartListItemsField].Coll.GetList()
			items := loaded.Fields["__cartList_getcartitems"].Fields[cartListItemsField].Coll.GetList()
			if len(groups) != 1 || len(items) != 1 {
				t.Fatalf("got %d groups and %d items, want one of each", len(groups), len(items))
			}
			if linked := items[0].Fields["cartDeliveryGroup"]; linked.Ref != groups[0].Ref {
				t.Fatal("stored item did not link to its delivery group")
			}
		})
	}
}

func TestCartTestUtilLoadsChildrenWithEquivalentCartID(t *testing.T) {
	const short = "0a60000000000Ab"
	long := storage.ID(storage.ID18(short))
	for _, tc := range []struct {
		name            string
		cart, reference storage.ID
	}{
		{"short cart", short, long},
		{"long cart", long, short},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := cartFixtureStorage(t)
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{{Name: "WebCart", Records: []storage.FixtureRecord{{ID: tc.cart}}}}
			for _, child := range []struct{ object, parentField string }{
				{"CartDeliveryGroup", "CartId"},
				{"CartItem", "CartId"},
				{"WebCartAdjustmentBasis", "WebCartId"},
				{"CartValidationOutput", "CartId"},
			} {
				fixture.Objects = append(fixture.Objects, storage.FixtureObject{Name: child.object, Records: []storage.FixtureRecord{
					{ID: "001000000000001", Fields: map[string]storage.Value{child.parentField: storage.IDValue(tc.reference)}},
					{ID: "001000000000002", Fields: map[string]storage.Value{child.parentField: storage.IDValue("0a60000000000ab")}},
				}})
			}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			cart, ok := machine.cartTestFixture("getCart", []Value{String(string(tc.cart))})
			if !ok {
				t.Fatal("cart fixture was not loaded")
			}
			for _, accessor := range []string{"getcartdeliverygroups", "getcartitems", "getcartadjustmentbases", "getcartvalidationoutputs"} {
				items := cart.Fields["__cartList_"+accessor].Fields[cartListItemsField].Coll.GetList()
				if len(items) != 1 {
					t.Errorf("%s loaded %d children, want 1", accessor, len(items))
					continue
				}
				if id, _ := idValueText(items[0].Fields["id"]); !storage.IDsEqual(storage.ID(id), "001000000000001") {
					t.Errorf("%s loaded the other cart's child", accessor)
				}
			}
		})
	}
}

func TestCartTestUtilLoadsChildrenWithLowercaseStoredKeys(t *testing.T) {
	const cartID = storage.ID("0a60000000000Ab")
	org := cartFixtureStorage(t)
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{Name: "WebCart", Records: []storage.FixtureRecord{{ID: cartID}}}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	// Write the children straight into storage: ApplyFixture would correct
	// the field-name case before the loader saw it.
	for _, child := range []struct{ object, parentField string }{
		{"CartDeliveryGroup", "cartid"},
		{"CartItem", "cartid"},
		{"WebCartAdjustmentBasis", "webcartid"},
		{"CartValidationOutput", "cartid"},
	} {
		fields := map[string]storage.Value{child.parentField: storage.IDValue(cartID)}
		const childID = storage.ID("001000000000001")
		if child.object == "CartItem" {
			fields["type"] = storage.StringValue("Charge")
			// The delivery group stored above under the same child Id.
			fields["cartdeliverygroupid"] = storage.IDValue(childID)
		}
		storage.EnsureMutableObjectRecords(&org, child.object)
		object, ok := org.Objects[child.object]
		if !ok {
			t.Fatalf("cart storage has no %s object", child.object)
		}
		object.PutRecord(childID, storage.Record{Object: child.object, ID: childID, Fields: fields})
		org.Objects[child.object] = object
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	cart, ok := machine.cartTestFixture("getCart", []Value{String(string(cartID))})
	if !ok {
		t.Fatal("cart fixture was not loaded")
	}
	for _, accessor := range []string{"getcartdeliverygroups", "getcartitems", "getcartadjustmentbases", "getcartvalidationoutputs"} {
		if items := cart.Fields["__cartList_"+accessor].Fields[cartListItemsField].Coll.GetList(); len(items) != 1 {
			t.Errorf("%s loaded %d children, want 1", accessor, len(items))
		}
	}
	if items := cart.Fields["__cartList_getcartitems"].Fields[cartListItemsField].Coll.GetList(); len(items) == 1 {
		if kind := items[0].Fields["type"]; kind.Text != "CHARGE" {
			t.Errorf("stored type=Charge loaded as %q, want CHARGE", kind.Text)
		}
		if group, ok := items[0].Fields["cartDeliveryGroup"]; !ok || group.Kind == ValueNull {
			t.Error("stored cartdeliverygroupid did not resolve the item's delivery group")
		}
	}
}

func TestCartTestUtilKeepsImportedDeliveryGroupLinks(t *testing.T) {
	const cartID storage.ID = "0a6000000000001"
	const short storage.ID = "0a5000000000001"
	long := storage.ID(storage.ID18(string(short)))
	other := short + "555"
	for _, tc := range []struct {
		name   string
		groups []storage.ID
		want   storage.ID
	}{
		{"exact short", []storage.ID{short, long}, short},
		{"different suffix", []storage.ID{short, other}, short},
		{"equivalent width", []storage.ID{long, other}, long},
		{"different suffix only", []storage.ID{other}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := cartFixtureStorage(t)
			groups := storage.FixtureObject{Name: "CartDeliveryGroup"}
			for _, id := range tc.groups {
				groups.Records = append(groups.Records, storage.FixtureRecord{
					ID: id, Fields: map[string]storage.Value{"CartId": storage.IDValue(cartID)},
				})
			}
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{
				{Name: "WebCart", Records: []storage.FixtureRecord{{ID: cartID}}},
				groups,
				{Name: "CartItem", Records: []storage.FixtureRecord{{
					ID: "001000000000001",
					Fields: map[string]storage.Value{
						"CartId":              storage.IDValue(cartID),
						"CartDeliveryGroupId": storage.IDValue(short),
					},
				}}},
			}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			cart, ok := machine.cartTestFixture("getCart", []Value{String(string(cartID))})
			if !ok {
				t.Fatal("cart fixture was not loaded")
			}
			items := cart.Fields["__cartList_getcartitems"].Fields[cartListItemsField].Coll.GetList()
			if len(items) != 1 {
				t.Fatalf("loaded %d items, want 1", len(items))
			}
			group := items[0].Fields["cartDeliveryGroup"]
			if got := group.Fields["id"].Text; got != string(tc.want) {
				t.Fatalf("loaded delivery group %q, want %q", got, tc.want)
			}
		})
	}
}
