trigger TmdCastCall on Account (before insert) {
  if (Trigger.new[0].Name != 'castCall') return;
  Object o() { return 'str'; } Trigger.new[0].Description = ((String) o()).toUpperCase();
}
