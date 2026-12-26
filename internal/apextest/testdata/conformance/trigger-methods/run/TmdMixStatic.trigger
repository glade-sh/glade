trigger TmdMixStatic on Account (before insert) {
  if (Trigger.new[0].Name != 'mixStatic') return;
  static String s() { return p() + 's'; } String p() { return 'p'; } Trigger.new[0].Description = s() + p();
}
