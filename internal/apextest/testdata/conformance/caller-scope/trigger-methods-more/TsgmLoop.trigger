trigger TsgmLoop on Pricebook2 (before insert) {
  String all = ''; Integer total = 0; void add(Integer n) { total += n; all += n; } for (Integer i = 0; i < 3; i++) { add(i); } for (Pricebook2 c : Trigger.new) { c.Description = all + '|' + total; }
}
