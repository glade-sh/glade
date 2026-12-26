trigger TmdClsHides on Account (before insert) {
  if (Trigger.new[0].Name != 'clsHides') return;
  class TmdUse { String who() { return 'mine'; } } Trigger.new[0].Description = new TmdUse().who();
}
