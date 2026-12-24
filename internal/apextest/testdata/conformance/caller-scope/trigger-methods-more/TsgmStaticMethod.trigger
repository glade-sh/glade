trigger TsgmStaticMethod on Campaign (before insert) {
  String lone = 'L'; static String rd() { return lone; } for (Campaign c : Trigger.new) { c.Description = rd(); }
}
