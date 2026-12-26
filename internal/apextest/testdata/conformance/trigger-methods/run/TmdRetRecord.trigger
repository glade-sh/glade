trigger TmdRetRecord on Account (before insert) {
  if (Trigger.new[0].Name != 'retRecord') return;
  Account first() { return Trigger.new[0]; } first().Description = 'r'; first().Description += first().Name;
}
