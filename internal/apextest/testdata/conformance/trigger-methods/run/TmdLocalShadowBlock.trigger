trigger TmdLocalShadowBlock on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadowBlock') return;
  String lone = 'L'; String rd() { String x = ''; if (true) { String lone = 'B'; x += lone; } x += lone; return x; } Trigger.new[0].Description = rd() + lone;
}
