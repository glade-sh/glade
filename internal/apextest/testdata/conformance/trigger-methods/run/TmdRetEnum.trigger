trigger TmdRetEnum on Account (before insert) {
  if (Trigger.new[0].Name != 'retEnum') return;
  TmdUse.Kind mk() { return TmdUse.Kind.B; } Trigger.new[0].Description = '' + mk() + mk().ordinal();
}
