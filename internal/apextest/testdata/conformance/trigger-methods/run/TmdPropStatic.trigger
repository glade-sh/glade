trigger TmdPropStatic on Account (before insert) {
  if (Trigger.new[0].Name != 'propStatic') return;
  static Integer p { get { if (p == null) p = 0; return p; } set; } p++; p += 2; Trigger.new[0].Description = '' + p;
}
