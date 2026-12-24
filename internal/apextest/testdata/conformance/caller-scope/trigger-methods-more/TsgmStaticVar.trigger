trigger TsgmStaticVar on Opportunity (before insert) {
  static String lone = 'L'; static String rd() { return lone; } for (Opportunity c : Trigger.new) { c.Description = rd(); }
}
