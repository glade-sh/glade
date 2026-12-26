trigger TmdLocalShadowReadFirst on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadowReadFirst') return;
  String lone = 'L'; String rd() { String a = lone; String lone = 'O'; return a + lone; } Trigger.new[0].Description = rd() + lone;
}
