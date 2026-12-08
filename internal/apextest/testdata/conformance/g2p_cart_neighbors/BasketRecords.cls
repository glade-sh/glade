@IsTest public class BasketRecords {
 public static WebCart make(String status, Boolean split, Boolean items) {
    Account a = new Account(Name='Buyer'); insert a;
    WebStore s = new WebStore(Name='Store', OptionsCartCalculateEnabled=true, OptionsSplitShipmentEnabled=split); insert s;
    WebCart w = new WebCart(Name='Cart', AccountId=a.Id, WebStoreId=s.Id, Status=status); insert w;
    if (items) {
        CartDeliveryGroup g = new CartDeliveryGroup(Name='One', CartId=w.Id); insert g;
        insert new CartItem(Name='Parcel', CartDeliveryGroupId=g.Id, CartId=w.Id, SKU='sku', Type='Product', Quantity=1);
    }
    return w;
 }
}
