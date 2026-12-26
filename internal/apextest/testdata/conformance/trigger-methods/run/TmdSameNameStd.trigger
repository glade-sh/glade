trigger TmdSameNameStd on Account (before insert) {
  if (Trigger.new[0].Name != 'sameNameStd') return;
  String valueOf(Integer n) { return 'mine'; } Trigger.new[0].Description = valueOf(1) + String.valueOf(1);
}
