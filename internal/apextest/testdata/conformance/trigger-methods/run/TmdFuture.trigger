trigger TmdFuture on Account (before insert) {
  if (Trigger.new[0].Name != 'future') return;
  @future static void later(String n) { insert new Contact(LastName = n); } later('fut'); Trigger.new[0].Description = 'called';
}
