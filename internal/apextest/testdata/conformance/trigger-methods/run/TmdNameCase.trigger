trigger TmdNameCase on Account (before insert) {
  if (Trigger.new[0].Name != 'nameCase') return;
  String Hello() { return 'h'; } Trigger.new[0].Description = hELLO();
}
