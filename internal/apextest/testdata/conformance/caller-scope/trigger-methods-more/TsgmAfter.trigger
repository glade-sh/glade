trigger TsgmAfter on Lead (before insert) {
  String rd() { return 'x' + lone; } String lone = 'L'; for (Lead c : Trigger.new) { c.Description = rd(); }
}
