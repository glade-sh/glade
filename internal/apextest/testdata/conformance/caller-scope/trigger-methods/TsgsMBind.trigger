trigger TsgsMBind on Account (before insert) {
  if (Trigger.new[0].Name != 'mBind') return;
  String lone = 'L'; String lit = 'M'; Integer cnt = 1; List<String> items = new List<String>{ 'a' }; Map<String, String> bag = new Map<String, String>{ 'k' => 'v' }; Contact first = new Contact(LastName = 'F');
  void stamp(Account row) { String own = UserInfo.getUserId(); lone = own; row.Description = 'q' + [SELECT COUNT() FROM User WHERE Id = :lone] + [SELECT COUNT() FROM User WHERE Id = :lit]; lone = 'q'; }
  for (Account acc : Trigger.new) { stamp(acc); acc.Description += '|' + lone + lit + cnt + items + bag + first.LastName + first.Title; stamp(acc); acc.Description += '|' + lone + cnt; }
}
