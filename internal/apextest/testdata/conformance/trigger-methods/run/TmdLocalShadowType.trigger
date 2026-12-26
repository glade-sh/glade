trigger TmdLocalShadowType on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadowType') return;
  String lone = 'L'; Integer rd() { Integer lone = 4; lone++; return lone; } Trigger.new[0].Description = rd() + lone;
}
