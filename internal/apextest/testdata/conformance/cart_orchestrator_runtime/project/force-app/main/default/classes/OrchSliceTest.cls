@IsTest global class OrchSliceTest {
 global class Exec extends CartExtension.CartCalculateExecutorMock {
  global Exec() {}
  private void tag(CartExtension.CartCalculateCalculatorRequest r, String t) { callbacks.add(t); CartExtension.Cart c = r.getCart(); c.setName(c.getName() + ',' + t); }
  global override void prices(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'P'); }
  global override void promotions(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'M'); }
  global override void inventory(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'I'); }
  global override void shipping(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'S'); }
  global override void shippingPromotions(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'SP'); }
  global override void tax(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'T'); }
  global override void postShipping(CartExtension.CartCalculateCalculatorRequest r) { tag(r, 'PS'); }
 }
 static Exec executor = new Exec();
 static OrchSlice orchestrator = new OrchSlice(executor);
 private static CartExtension.Cart arrange(String status) {
  Account a = new Account(Name='My Account'); insert a;
  WebStore ws = new WebStore(Name='My WebStore'); insert ws;
  WebCart wc = new WebCart(Name='Cart', WebStoreId=ws.Id, AccountId=a.Id, Status=status); insert wc;
  CartDeliveryGroup dg = new CartDeliveryGroup(Name='G', CartId=wc.Id); insert dg;
  CartItem ci = new CartItem(Name='I', CartId=wc.Id, CartDeliveryGroupId=dg.Id); insert ci;
  return CartExtension.CartTestUtil.getCart(wc.Id);
 }
 private static void run(String method, String status, Set<String> flags) {
  Map<String,Object> o = new Map<String,Object>();
  try {
   CartExtension.Cart cart = arrange(status);
   CartExtension.BuyerActionsMock m = new CartExtension.BuyerActionsMock(cart);
   if (flags.contains('item')) m.setCartItemChanged(true);
   if (flags.contains('checkout')) m.setCheckoutStarted(true);
   if (flags.contains('recalc')) m.setRecalculationRequested(true);
   if (flags.contains('ship')) m.setEvaluateShippingRequested(true);
   if (flags.contains('group')) m.setDeliveryGroupChanged(true);
   if (flags.contains('method')) m.setDeliveryMethodSelected(true);
   if (flags.contains('tax')) m.setEvaluateTaxesRequested(true);
   Test.startTest();
   orchestrator.calculate(new CartExtension.CartCalculateOrchestratorRequest(cart, m, CartExtension.OptionalBuyerActionDetails.empty()));
   Test.stopTest();
   o.put('name', cart.getName()); o.put('status', String.valueOf(cart.getStatus()));
  } catch (Exception e) { o.put('exception', e.getTypeName()); o.put('message', e.getMessage()); }
  System.assert(false, 'OBSERVED|' + method + '|' + JSON.serialize(o));
 }
 @IsTest static void add_to_cart() { run('add_to_cart', 'Active', new Set<String>{'item'}); }
 @IsTest static void start_checkout() { run('start_checkout', 'Active', new Set<String>{'checkout'}); }
 @IsTest static void checkout_recalc() { run('checkout_recalc', 'Checkout', new Set<String>{'recalc'}); }
 @IsTest static void shipping_and_taxes() { run('shipping_and_taxes', 'Checkout', new Set<String>{'group', 'method', 'tax', 'ship'}); }
 @IsTest static void no_flags() { run('no_flags', 'Active', new Set<String>()); }

 private static List<String> callbacks = new List<String>();
 private class BaseOrchestrator extends CartExtension.CartCalculate {
  BaseOrchestrator(CartExtension.CartCalculateExecutorMock recorder) { super(recorder); }
 }
 private static CartExtension.Cart checkoutCart() {
  Account account = new Account(Name='Account'); insert account;
  WebStore store = new WebStore(Name='Store', OptionsCartCalculateEnabled=true); insert store;
  WebCart cart = new WebCart(Name='Cart', WebStoreId=store.Id, AccountId=account.Id, Status='Checkout'); insert cart;
  CartDeliveryGroup delivery = new CartDeliveryGroup(Name='Delivery', CartId=cart.Id); insert delivery;
  insert new CartItem(Name='Item', Type='Product', Quantity=1, SKU='sku', CartId=cart.Id, CartDeliveryGroupId=delivery.Id);
  return CartExtension.CartTestUtil.getCart(cart.Id);
 }
 private static List<Boolean> snapshot(CartExtension.BuyerActions a) {
  return new List<Boolean>{a.isDeliveryGroupChanged(), a.isCartItemChanged(), a.isCheckoutStarted(),
   a.isCouponChanged(), a.isDeliveryMethodSelected(), a.isEvaluateShippingRequested(),
   a.isEvaluateTaxesRequested(), a.isRecalculationRequested()};
 }
 private static void observe(String route, String action) {
  CartExtension.Cart cart = checkoutCart();
  System.assertEquals(CartExtension.CartStatusEnum.CHECKOUT, cart.getStatus());
  System.assertEquals(1, cart.getCartItems().size());
  System.assertEquals(1, cart.getCartDeliveryGroups().size());
  CartExtension.BuyerActionsMock flags = new CartExtension.BuyerActionsMock(cart);
  CartExtension.OptionalBuyerActionDetails optional = CartExtension.OptionalBuyerActionDetails.empty();
  Boolean deliveryOnly = action == 'delivery_details' || action == 'delivery_empty';
  if (deliveryOnly) flags.setDeliveryGroupChanged(true);
  if (action == 'delivery_details') {
   CartExtension.CartDeliveryGroupChange delta = new CartExtension.CartDeliveryGroupChange.Builder()
    .withChangedDeliveryGroup(CartExtension.OptionalCartDeliveryGroup.of(cart.getCartDeliveryGroups().get(0))).build();
   CartExtension.BuyerActionDetails details = new CartExtension.BuyerActionDetails.Builder()
    .withDeliveryGroupChanges(new List<CartExtension.CartDeliveryGroupChange>{delta}).build();
   optional = CartExtension.OptionalBuyerActionDetails.of(details);
  }
  if (action == 'recalculate') flags.setRecalculationRequested(true);
  if (action == 'reevaluate') {
   flags.setEvaluateShippingRequested(true);
   flags.setEvaluateTaxesRequested(true);
  }
  if (action == 'all_flags') {
   flags.setDeliveryGroupChanged(true);
   flags.setCartItemChanged(true);
   flags.setCheckoutStarted(true);
   flags.setCouponChanged(true);
   flags.setDeliveryMethodSelected(true);
   flags.setEvaluateShippingRequested(true);
   flags.setEvaluateTaxesRequested(true);
   flags.setRecalculationRequested(true);
  }
  CartExtension.CartCalculateOrchestratorRequest req = new CartExtension.CartCalculateOrchestratorRequest(cart, flags, optional);
  Map<String,Object> result = new Map<String,Object>();
  result.put('details', req.getOptionalBuyerActionDetails().isPresent());
  CartExtension.BuyerActions saved = req.getBuyerActions();
  result.put('before', snapshot(saved));
  if (deliveryOnly) {
   System.assert(req.getBuyerActions().isDeliveryGroupChanged());
   System.assertEquals(false, req.getBuyerActions().isCartItemChanged());
  }
  CartExtension.CartCalculate calculator;
  if (route == 'base') calculator = new BaseOrchestrator(executor);
  else if (route == 'delegated') calculator = new BaseOrchestrator(new CalculateRecorder());
  else calculator = orchestrator;
  Test.startTest();
  try {
   if (route == 'direct') executor.calculate(req);
   else if (route == 'plain') new CartExtension.CartCalculateExecutorMock().calculate(req);
   else calculator.calculate(req);
  } catch (Exception e) {
   result.put('exception', e.getTypeName());
  }
  result.put('after', snapshot(req.getBuyerActions()));
  result.put('callbacks', callbacks);
  result.put('savedAfter', snapshot(saved));
  result.put('mockAfter', new List<Boolean>{flags.isDeliveryGroupChanged(), flags.isCartItemChanged(),
   flags.isCheckoutStarted(), flags.isCouponChanged(), flags.isDeliveryMethodSelected(),
   flags.isEvaluateShippingRequested(), flags.isEvaluateTaxesRequested(), flags.isRecalculationRequested()});
  Test.stopTest();
  System.assert(false, 'OBSERVED|' + route + '_' + action + '|' + JSON.serialize(result));
 }
 @IsTest static void base_delivery_details() { observe('base', 'delivery_details'); }
 @IsTest static void base_delivery_empty() { observe('base', 'delivery_empty'); }
 @IsTest static void base_fresh() { observe('base', 'fresh'); }
 @IsTest static void base_reevaluate() { observe('base', 'reevaluate'); }
 @IsTest static void base_recalculate() { observe('base', 'recalculate'); }
 @IsTest static void project_delivery_details() { observe('project', 'delivery_details'); }
 @IsTest static void project_delivery_empty() { observe('project', 'delivery_empty'); }
 @IsTest static void project_fresh() { observe('project', 'fresh'); }
 @IsTest static void project_reevaluate() { observe('project', 'reevaluate'); }
 @IsTest static void project_recalculate() { observe('project', 'recalculate'); }
 @IsTest static void base_all_flags() { observe('base', 'all_flags'); }
 @IsTest static void delegated_all_flags() { observe('delegated', 'all_flags'); }
 @IsTest static void direct_all_flags() { observe('direct', 'all_flags'); }
 @IsTest static void plain_all_flags() { observe('plain', 'all_flags'); }
 private class CalculateRecorder extends CartExtension.CartCalculateExecutorMock {
  public override void calculate(CartExtension.CartCalculateOrchestratorRequest req) {
   callbacks.add('calculate');
  }
 }
}
