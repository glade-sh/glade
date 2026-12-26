trigger TmdLocalShadowCatch on Account (before insert) {
  if (Trigger.new[0].Name != 'localShadowCatch') return;
  String e = 'top'; String rd() { try { Integer z = 1 / 0; } catch (Exception e) { return e.getTypeName(); } return 'no'; } Trigger.new[0].Description = rd() + e;
}
