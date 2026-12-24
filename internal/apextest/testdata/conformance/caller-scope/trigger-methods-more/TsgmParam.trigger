trigger TsgmParam on Event (before insert) {
  String lone = 'L'; String lit = 'M'; String rd(String lone) { lone += 'p'; return lone + lit; } for (Event c : Trigger.new) { c.Description = rd('P') + '|' + lone; }
}
