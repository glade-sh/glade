trigger TmdSameNameSize on Account (before insert) {
  if (Trigger.new[0].Name != 'sameNameSize') return;
  Integer size() { return 9; } Trigger.new[0].Description = '' + size() + Trigger.new.size();
}
