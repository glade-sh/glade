trigger TmdRetCustom on Account (before insert) {
  if (Trigger.new[0].Name != 'retCustom') return;
  TmdUse mk(Integer n) { return new TmdUse(n); } Trigger.new[0].Description = '' + mk(4).twice() + mk(3).n;
}
