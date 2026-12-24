trigger TsgmEarly on Case (before insert) {
  String rd() { return 'x' + lone; } String first = rd(); String lone = 'L'; for (Case c : Trigger.new) { c.Description = first + '|' + rd(); }
}
