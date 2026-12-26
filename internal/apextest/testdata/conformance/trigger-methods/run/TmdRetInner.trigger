trigger TmdRetInner on Account (before insert) {
  if (Trigger.new[0].Name != 'retInner') return;
  TmdUse.Part mk() { TmdUse.Part i = new TmdUse.Part(); i.tag = 't'; return i; } Trigger.new[0].Description = mk().tag;
}
