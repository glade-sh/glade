trigger TsgmChain on Account (before insert) {
  String lone = 'L'; String lit = 'M'; String in2() { return lone + TsgmStat.get(); } String rd(String lit) { return in2() + lit; } for (Account c : Trigger.new) { c.Description = rd('P') + '|' + lone + lit; }
}
