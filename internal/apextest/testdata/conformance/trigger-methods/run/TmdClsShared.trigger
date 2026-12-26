trigger TmdClsShared on Account (before insert) {
  if (Trigger.new[0].Name != 'clsShared') return;
  class Box { String who() { return 'one'; } } Trigger.new[0].Description = new Box().who();
}
