trigger TmdPropSet on Account (before insert) {
  if (Trigger.new[0].Name != 'propSet') return;
  String log = ''; String p { get; set { log += 'set' + value; p = value + '!'; } } p = 'a'; p += 'b'; Trigger.new[0].Description = log + '|' + p;
}
