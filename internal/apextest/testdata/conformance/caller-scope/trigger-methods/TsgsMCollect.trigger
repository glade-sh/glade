trigger TsgsMCollect on Account (before insert) {
  if (Trigger.new[0].Name != 'mCollect') return;
  String lone = 'L'; String lit = 'M'; Integer cnt = 1; List<String> items = new List<String>{ 'a' }; Map<String, String> bag = new Map<String, String>{ 'k' => 'v' }; Contact first = new Contact(LastName = 'F');
  void stamp(Account row) { items.add('b'); items[0] = 'z'; bag.put('m', 'n'); row.Description = '' + items + bag.size(); }
  for (Account acc : Trigger.new) { stamp(acc); acc.Description += '|' + lone + lit + cnt + items + bag + first.LastName + first.Title; stamp(acc); acc.Description += '|' + lone + cnt; }
}
