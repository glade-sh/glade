trigger TsgsMLoop on Account (before insert) {
  if (Trigger.new[0].Name != 'mLoop') return;
  String lone = 'L'; String lit = 'M'; Integer cnt = 1; List<String> items = new List<String>{ 'a' }; Map<String, String> bag = new Map<String, String>{ 'k' => 'v' }; Contact first = new Contact(LastName = 'F');
  void stamp(Account row) { for (Integer i = 0; i < 2; i++) { lone += i; } for (String one : items) { lone += one; } while (cnt < 4) { cnt++; } row.Description = lone + cnt; }
  for (Account acc : Trigger.new) { stamp(acc); acc.Description += '|' + lone + lit + cnt + items + bag + first.LastName + first.Title; stamp(acc); acc.Description += '|' + lone + cnt; }
}
