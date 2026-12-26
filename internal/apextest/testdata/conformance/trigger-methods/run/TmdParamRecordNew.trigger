trigger TmdParamRecordNew on Account (before insert) {
  if (Trigger.new[0].Name != 'paramRecordNew') return;
  void set(Account a) { a.Description = 'in'; a = new Account(Description = 'other'); a.Description = 'lost'; } set(Trigger.new[0]);
}
