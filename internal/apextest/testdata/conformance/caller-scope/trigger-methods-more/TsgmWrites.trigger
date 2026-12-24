trigger TsgmWrites on Task (before insert) {
  String lone = 'L'; Integer cnt = 1; List<String> items = new List<String>(); void wr() { lone = 'W'; cnt++; cnt += 5; items.add('A'); } wr(); for (Task c : Trigger.new) { c.Description = lone + cnt + items; wr(); c.Description += lone + cnt + items; }
}
