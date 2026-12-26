trigger TmdPropLazy on Account (before insert) {
  if (Trigger.new[0].Name != 'propLazy') return;
  Integer n = 0; Integer p { get { if (p == null) { n++; p = 5; } return p; } set; } Trigger.new[0].Description = '' + p + p + n;
}
