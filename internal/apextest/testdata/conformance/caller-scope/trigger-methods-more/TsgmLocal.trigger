trigger TsgmLocal on Product2 (before insert) {
  String lone = 'L'; String rd() { String lone = 'O'; lone += 'o'; return lone; } for (Product2 c : Trigger.new) { c.Description = rd() + '|' + lone; }
}
