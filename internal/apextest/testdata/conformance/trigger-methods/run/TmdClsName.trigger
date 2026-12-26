trigger TmdClsName on Account (before insert) {
  if (Trigger.new[0].Name != 'clsName') return;
  class Box { } Trigger.new[0].Description = Box.class.getName() + '|' + String.valueOf(new Box()) + '|' + (Type.forName('Box') == null) + (Type.forName('TmdClsName.Box') == null);
}
