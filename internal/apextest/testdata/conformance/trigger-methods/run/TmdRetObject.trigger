trigger TmdRetObject on Account (before insert) {
  if (Trigger.new[0].Name != 'retObject') return;
  Object n() { return 5; } Object v = n(); Trigger.new[0].Description = 'x' + v + (v instanceof Integer) + (v instanceof String);
}
