trigger TmdClsSharedTwo on Account (before insert) {
  if (Trigger.new[0].Name != 'clsSharedTwo') return;
  class Box { String who() { return 'two'; } } Trigger.new[0].Description = new Box().who();
}
