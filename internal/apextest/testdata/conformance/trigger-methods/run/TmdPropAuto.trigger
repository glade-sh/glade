trigger TmdPropAuto on Account (before insert) {
  if (Trigger.new[0].Name != 'propAuto') return;
  String p { get; set; } String o = '' + p; p = 'x'; Trigger.new[0].Description = o + p;
}
