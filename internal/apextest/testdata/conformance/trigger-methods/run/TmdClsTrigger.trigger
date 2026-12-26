trigger TmdClsTrigger on Account (before insert) {
  if (Trigger.new[0].Name != 'clsTrigger') return;
  class Box { String nm() { return Trigger.new[0].Name + Trigger.isInsert; } } Trigger.new[0].Description = new Box().nm();
}
