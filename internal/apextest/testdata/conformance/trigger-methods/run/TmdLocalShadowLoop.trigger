trigger TmdLocalShadowLoop on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadowLoop') return;
  String lone = 'L'; Integer i = 7; String rd() { String x = ''; for (Integer i = 0; i < 2; i++) { x += i; } for (String lone : new List<String>{ 'p', 'q' }) { x += lone; } return x + i + lone; } Trigger.new[0].Description = rd() + i + lone;
}
