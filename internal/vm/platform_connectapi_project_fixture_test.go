package vm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/connectapifixture"
)

func TestProjectConnectAPIFixtureSiloedTestGuard(t *testing.T) {
	for _, seeAllData := range []bool{false, true} {
		t.Run(fmt.Sprintf("SeeAllData=%t", seeAllData), func(t *testing.T) {
			machine := New(nil)
			machine.SetTestSeeAllData(seeAllData)
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
				t.Fatal("the local browser fixture loader ran inside an Apex test")
				return nil, nil
			}, nil)
			_, handled, err := machine.callProjectConnectAPIFixture(
				"ConnectApi.EinsteinLLM.generateMessagesForPromptTemplate", []Value{
					String("Greeting"), Object("ConnectApi.EinsteinPromptTemplateGenerationsInput"),
				}, nil)
			if handled || err != nil {
				t.Fatalf("browser fixture dispatch in Apex test = (%t, %v)", handled, err)
			}
		})
	}
}

func TestProjectConnectAPIFixtureResolvedStaticMethod(t *testing.T) {
	const inputType = "ConnectApi.EinsteinPromptTemplateGenerationsInput"
	method := Method{
		Name:       "ConnectApi.EinsteinLLM.generateMessagesForPromptTemplate",
		ClassName:  "ConnectApi.EinsteinLLM",
		ReturnType: "ConnectApi.EinsteinPromptTemplateGenerationsRepresentation",
		Params:     []Param{{Name: "promptTemplateDevName", Type: "String"}, {Name: "input", Type: inputType}},
		IsStatic:   true,
		Modifiers:  []string{"passive-generated", "static"},
	}
	machine := New(nil)
	machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
		return nil, errors.New("fixture loader failed")
	}, nil)
	_, err := machine.callMethod(method, []Value{String("Greeting"), Object(inputType)}, &Result{})
	var thrown *apexThrowError
	if !errors.As(err, &thrown) || thrown.value.Type != "ConnectApi.ConnectApiException" ||
		thrown.value.Fields["message"].Text != "invalid local ConnectApi fixture config: fixture loader failed" {
		t.Fatalf("resolved static method error = %v, want fixture config exception", err)
	}
}

func TestProjectConnectAPIFixtureCMSDelivery(t *testing.T) {
	const legacy = "ConnectApi.ManagedContent.getAllDeliveryChannels"
	const channels = "ConnectApi.ManagedContentDelivery.getChannels"
	const channel = "ConnectApi.ManagedContentDelivery.getManagedContentForChannel"
	const site = "ConnectApi.ManagedContentDelivery.getManagedContentForSite"
	path := filepath.Join(t.TempDir(), "fixtures.json")
	body := `[
  {"id":"legacy","signature":"ConnectApi.ManagedContent.getAllDeliveryChannels(Integer, Integer)","args":[0,250],"result":{"channels":[{"channelName":"Editorial"}]}},
  {"id":"channels","signature":"ConnectApi.ManagedContentDelivery.getChannels(Integer, Integer)","args":[0,250],"result":{"channels":[{"name":"Editorial"}]}},
  {"id":"channel","signature":"ConnectApi.ManagedContentDelivery.getManagedContentForChannel(String, String, String, Boolean)","args":["public", "article", "en_US", false],"result":{"contentBody":{"title":"Channel article"}}},
  {"id":"site","signature":"ConnectApi.ManagedContentDelivery.getManagedContentForSite(String, String, Boolean)","args":["community", "article", false],"result":{"contentBody":{"title":"Site article"}}}
]`
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := connectapifixture.Read([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	const legacySource = `
ConnectApi.ManagedContentChannelCollection page = ConnectApi.ManagedContent.getAllDeliveryChannels(0,250);
System.assertEquals('Editorial', page.channels[0].channelName);
`
	const modernSource = `
ConnectApi.ManagedContentDeliveryChannelsRepresentation page = ConnectApi.ManagedContentDelivery.getChannels(0,250);
System.assertEquals('Editorial', page.channels[0].name);
`
	const channelSource = `
ConnectApi.ManagedContentDeliveryDocument document = ConnectApi.ManagedContentDelivery.getManagedContentForChannel('public', 'article', 'en_US', false);
System.assertEquals('Channel article', document.contentBody.get('title'));
`
	const siteSource = `
ConnectApi.ManagedContentDeliveryDocument document = ConnectApi.ManagedContentDelivery.getManagedContentForSite('community', 'article', false);
System.assertEquals('Site article', document.contentBody.get('title'));
`
	for _, tc := range []struct{ fixture, api, source string }{
		{"legacy", "50.0", legacySource},
		{"legacy", "61.0", legacySource},
		{"channels", "62.0", modernSource},
		{"channels", "68.0", modernSource},
		{"channel", "54.0", channelSource},
		{"site", "68.0", siteSource},
	} {
		t.Run(tc.fixture+"/"+tc.api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			var matched string
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) { return catalog, nil }, func(id string) { matched = id })
			if _, err := machine.Execute(program); err != nil || matched != tc.fixture {
				t.Fatalf("execute = %v, matched fixture %q; want %q", err, matched, tc.fixture)
			}
		})
	}
	for _, tc := range []struct{ callee, api string }{
		{legacy, "62.0"},
		{channels, "61.0"},
		{channel, "53.0"},
		{site, "53.0"},
	} {
		t.Run(tc.callee+"/"+tc.api, func(t *testing.T) {
			machine := New(nil)
			machine.currentMethod.APIVersion = tc.api
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
				t.Fatal("fixture loader ran outside the method's source API range")
				return nil, nil
			}, nil)
			if _, handled, err := machine.callProjectConnectAPIFixture(tc.callee, nil, nil); handled || err != nil {
				t.Fatalf("dispatch outside the method's source API range = %t, %v", handled, err)
			}
		})
	}
}

func TestProjectConnectAPIFixtureCommerceCart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixtures.json")
	const fixtures = `[
  {"id":"create","signature":"ConnectApi.CommerceCart.createCart(String, ConnectApi.CartInput)","args":["store",{"name":"Draft"}],"result":{"cartId":"basket-a"}},
  {"id":"summary","signature":"ConnectApi.CommerceCart.getCartSummary(String, String, String)","args":["store",null,"active"],"result":{"cartId":"basket-b"}},
  {"id":"items","signature":"ConnectApi.CommerceCart.getCartItems(String, String, String)","args":["store",null,"basket-a"],"result":{"total":1}},
  {"id":"page","signature":"ConnectApi.CommerceCart.getCartItems(String, String, String, String)","args":["store",null,"basket-a","next"],"result":{"total":2}},
  {"id":"sorted","signature":"ConnectApi.CommerceCart.getCartItems(String, String, String, String, ConnectApi.CartItemSortOrder)","args":["store",null,"basket-a",null,"CreatedDateAsc"],"result":{"cartItems":[{"cartItem":{"cartItemId":"line-1"}}]}},
  {"id":"update","signature":"ConnectApi.CommerceCart.updateCartItem(String, String, String, String, ConnectApi.CartItemInput)","args":["store",null,"basket-a","line-1",{"quantity":"3"}],"result":{"cartItemId":"line-1","quantity":"3"}},
  {"id":"stock","signature":"ConnectApi.CommerceCart.addItemToCart(String, String, String, ConnectApi.CartItemInput)","args":["store",null,"basket-a",{"quantity":"3"}],"error":"out of stock"}
]`
	if err := os.WriteFile(path, []byte(fixtures), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := connectapifixture.Read([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	const source = `
ConnectApi.CartInput input = new ConnectApi.CartInput();
input.name = 'Draft';
ConnectApi.CartSummary created = ConnectApi.CommerceCart.createCart('store', input);
System.assertEquals('basket-a', created.cartId);
ConnectApi.CartSummary active = ConnectApi.CommerceCart.getCartSummary('store', null, 'active');
System.assertEquals('basket-b', active.cartId);
System.assertEquals(1, ConnectApi.CommerceCart.getCartItems('store', null, created.cartId).total);
System.assertEquals(2, ConnectApi.CommerceCart.getCartItems('store', null, created.cartId, 'next').total);
ConnectApi.CartItemCollection listed = ConnectApi.CommerceCart.getCartItems('store', null, created.cartId, null, ConnectApi.CartItemSortOrder.CreatedDateAsc);
System.assertEquals('line-1', listed.cartItems[0].cartItem.cartItemId);
ConnectApi.CartItemInput item = new ConnectApi.CartItemInput();
item.quantity = '3';
ConnectApi.CartItem updated = ConnectApi.CommerceCart.updateCartItem('store', null, created.cartId, 'line-1', item);
System.assertEquals('3', updated.quantity);
try {
    ConnectApi.CommerceCart.addItemToCart('store', null, created.cartId, item);
    System.assert(false, 'expected fixture error');
} catch (ConnectApi.ConnectApiException ex) {
    System.assertEquals('local ConnectApi fixture stock: out of stock', ex.getMessage());
}
`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			var matched []string
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) { return catalog, nil }, func(id string) { matched = append(matched, id) })
			if _, err := machine.Execute(program); err != nil {
				t.Fatalf("cart workflow after fixtures %v: %v", matched, err)
			}
			if want := []string{"create", "summary", "items", "page", "sorted", "update", "stock"}; !slices.Equal(matched, want) {
				t.Fatalf("matched fixtures %v, want %v", matched, want)
			}
		})
	}
}

func TestProjectConnectAPIFixtureLeavesUnlistedCommerceOverloadsOnLocalPath(t *testing.T) {
	const source = `
ConnectApi.CartItemInput item = new ConnectApi.CartItemInput();
item.quantity = '1';
ConnectApi.CartSummary cart = ConnectApi.CommerceCart.getCartSummary('store', null, 'active', 'USD');
System.assertEquals(null, cart.cartId);
ConnectApi.CartItemCollection page = ConnectApi.CommerceCart.getCartItems('store', null, 'active', null, 10, ConnectApi.CartItemSortOrder.CreatedDateAsc);
System.assertEquals(null, page.total);
ConnectApi.CartItem added = ConnectApi.CommerceCart.addItemToCart('store', null, 'active', item, 'USD');
System.assertEquals('0ci000000000001', added.cartItemId);
`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
		t.Fatal("an unlisted overload tried to load the project's fixture catalog")
		return nil, nil
	}, nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestProjectConnectAPIFixtureCommerceProductReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixtures.json")
	const fixtures = `[
  {"id":"detail","signature":"ConnectApi.CommerceCatalog.getProduct(String, String, String, List<String>, Boolean, List<String>, Boolean, Boolean, Boolean)","args":["store","sku","buyer",null,false,null,false,true,false],"result":{"id":"sku","fields":{"Name":"Graphite Pencils","Description":"Box of ten","StockKeepingUnit":"P10"},"defaultImage":{"url":"/media/pencils.png"}}},
  {"id":"selected-fields","signature":"ConnectApi.CommerceCatalog.getProduct(String, String, String, List<String>, Boolean, List<String>, Boolean, Boolean, Boolean)","args":["store","sku","buyer",["Name"],false,["images"],false,true,false],"result":{"id":"sku","fields":{"Name":"Graphite Pencils"}}},
  {"id":"no-entitlement","signature":"ConnectApi.CommerceCatalog.getProduct(String, String, String, List<String>, List<String>, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean)","args":["store","sku","buyer",["Name"],null,false,false,false,true,true,true,true],"result":{"id":"sku","fields":{"Name":"Graphite Pencils"}}},
  {"id":"no-cache","signature":"ConnectApi.CommerceCatalog.getProduct(String, String, String, List<String>, List<String>, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, String)","args":["store","sku","buyer",["Name"],null,false,false,false,true,true,true,true,"true"],"result":{"id":"sku","fields":{"Name":"Graphite Pencils"}}},
  {"id":"dynamic-attributes","signature":"ConnectApi.CommerceCatalog.getProduct(String, String, String, List<String>, List<String>, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, Boolean, String)","args":["store","sku","buyer",["Name"],null,false,false,false,true,true,true,true,false,"true"],"result":{"id":"sku","fields":{"Name":"Graphite Pencils"}}},
  {"id":"price","signature":"ConnectApi.CommerceStorePricing.getProductPrice(String, String, String)","args":["store","sku","buyer"],"result":{"currencyIsoCode":"USD","listPrice":"5.00","unitPrice":"4.00"}},
  {"id":"restricted","signature":"ConnectApi.CommerceStorePricing.getProductPrice(String, String, String)","args":["store","sku","other-buyer"],"error":"price unavailable"}
]`
	if err := os.WriteFile(path, []byte(fixtures), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := connectapifixture.Read([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	const detailSource = `
ConnectApi.ProductDetail detail = ConnectApi.CommerceCatalog.getProduct('store', 'sku', 'buyer', null, false, null, false, true, false);
System.assertEquals('sku', detail.id);
System.assertEquals('Graphite Pencils', detail.fields.get('Name'));
System.assertEquals('Box of ten', detail.fields.get('Description'));
System.assertEquals('P10', detail.fields.get('StockKeepingUnit'));
System.assertEquals('/media/pencils.png', detail.defaultImage.url);
ConnectApi.ProductDetail selected = ConnectApi.CommerceCatalog.getProduct('store', 'sku', 'buyer', new List<String>{'Name'}, false, new List<String>{'images'}, false, true, false);
System.assertEquals('Graphite Pencils', selected.fields.get('Name'));
System.assertEquals(1, selected.fields.size());
`
	const noEntitlementSource = `
ConnectApi.ProductDetail withoutEntitlement = ConnectApi.CommerceCatalog.getProduct('store', 'sku', 'buyer', new List<String>{'Name'}, null, false, false, false, true, true, true, true);
System.assertEquals('Graphite Pencils', withoutEntitlement.fields.get('Name'));
`
	const noCacheSource = `
ConnectApi.ProductDetail noCache = ConnectApi.CommerceCatalog.getProduct('store', 'sku', 'buyer', new List<String>{'Name'}, null, false, false, false, true, true, true, true, 'true');
System.assertEquals('Graphite Pencils', noCache.fields.get('Name'));
`
	const dynamicAttributeSource = `
ConnectApi.ProductDetail currentDetail = ConnectApi.CommerceCatalog.getProduct('store', 'sku', 'buyer', new List<String>{'Name'}, null, false, false, false, true, true, true, true, false, 'true');
System.assertEquals('Graphite Pencils', currentDetail.fields.get('Name'));
`
	const priceSource = `
ConnectApi.ProductPrice price = ConnectApi.CommerceStorePricing.getProductPrice('store', 'sku', 'buyer');
System.assertEquals('USD', price.currencyIsoCode);
System.assertEquals('5.00', price.listPrice);
System.assertEquals('4.00', price.unitPrice);
try {
    ConnectApi.CommerceStorePricing.getProductPrice('store', 'sku', 'other-buyer');
    System.assert(false, 'expected fixture error');
} catch (ConnectApi.ConnectApiException ex) {
    System.assertEquals('local ConnectApi fixture restricted: price unavailable', ex.getMessage());
}
`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			var source string
			var want []string
			if version <= 63 {
				source += detailSource
				want = append(want, "detail", "selected-fields")
			}
			if version >= 57 && version <= 64 {
				source += noEntitlementSource
				want = append(want, "no-entitlement")
			}
			if version >= 64 && version <= 65 {
				source += noCacheSource
				want = append(want, "no-cache")
			}
			if version >= 65 {
				source += dynamicAttributeSource
				want = append(want, "dynamic-attributes")
			}
			source += priceSource
			want = append(want, "price", "restricted")
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			var matched []string
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) { return catalog, nil }, func(id string) { matched = append(matched, id) })
			if _, err := machine.Execute(program); err != nil {
				t.Fatalf("product reads after fixtures %v: %v", matched, err)
			}
			if !slices.Equal(matched, want) {
				t.Fatalf("matched fixtures %v, want %v", matched, want)
			}
		})
	}
}

func TestProjectConnectAPIFixtureCommerceCartDeletes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixtures.json")
	const fixtures = `[
  {"id":"delete-item","signature":"ConnectApi.CommerceCart.deleteCartItem(String, String, String, String)","args":["store",null,"basket","line"],"result":null},
  {"id":"delete-cart","signature":"ConnectApi.CommerceCart.deleteCart(String, String, String)","args":["store",null,"basket"],"result":null},
  {"id":"delete-denied","signature":"ConnectApi.CommerceCart.deleteCart(String, String, String)","args":["store",null,"locked"],"error":"denied"}
]`
	if err := os.WriteFile(path, []byte(fixtures), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := connectapifixture.Read([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	const source = `
ConnectApi.CommerceCart.deleteCartItem('store', null, 'basket', 'line');
ConnectApi.CommerceCart.deleteCart('store', null, 'basket');
try {
    ConnectApi.CommerceCart.deleteCart('store', null, 'locked');
    System.assert(false, 'expected the configured failure');
} catch (ConnectApi.ConnectApiException e) {
    System.assertEquals('local ConnectApi fixture delete-denied: denied', e.getMessage());
}
try {
    ConnectApi.CommerceCart.deleteCartItem('store', null, 'basket', 'other');
    System.assert(false, 'expected unmatched arguments');
} catch (ConnectApi.ConnectApiException e) {
    System.assert(e.getMessage().startsWith('no local ConnectApi fixture matches'));
}
`
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			var matched []string
			machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
				return catalog, nil
			}, func(id string) { matched = append(matched, id) })
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if want := []string{"delete-item", "delete-cart", "delete-denied"}; !slices.Equal(matched, want) {
				t.Fatalf("matched fixtures = %v, want %v", matched, want)
			}
		})
	}
}
