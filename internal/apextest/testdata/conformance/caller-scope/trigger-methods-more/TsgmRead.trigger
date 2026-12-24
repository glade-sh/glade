trigger TsgmRead on Contact (before insert) {
  String lone = 'L'; Integer cnt = 1; String rd() { return lone + cnt + LONE; } for (Contact c : Trigger.new) { c.Description = rd() + '|' + lone; }
}
