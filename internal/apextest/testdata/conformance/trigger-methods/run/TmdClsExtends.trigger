trigger TmdClsExtends on Account (before insert) {
  if (Trigger.new[0].Name != 'clsExtends') return;
  class Kid extends TmdUse { Kid() { super(5); } } Trigger.new[0].Description = '' + new Kid().twice();
}
