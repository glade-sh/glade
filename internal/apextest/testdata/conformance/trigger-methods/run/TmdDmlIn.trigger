trigger TmdDmlIn on Account (before insert) {
  if (Trigger.new[0].Name != 'dmlIn') return;
  Id mk(String n) { Contact c = new Contact(LastName = n); insert c; return c.Id; } Trigger.new[0].Description = '' + (mk('trg') != null) + [SELECT COUNT() FROM Contact WHERE LastName = 'trg'];
}
