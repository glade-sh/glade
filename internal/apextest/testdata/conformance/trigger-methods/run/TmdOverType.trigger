trigger TmdOverType on Account (before insert) {
  if (Trigger.new[0].Name != 'overType') return;
  String f(Integer a) { return 'int'; } String f(String a) { return 'str'; } String f(Object a) { return 'obj'; } Trigger.new[0].Description = f(1) + f('a') + f(1.5) + f(null == null);
}
