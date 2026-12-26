trigger TmdLocalShadow on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadow') return;
  String lone = 'L'; String rd() { String lone = 'O'; lone += 'o'; return lone; } Trigger.new[0].Description = rd() + lone;
}
