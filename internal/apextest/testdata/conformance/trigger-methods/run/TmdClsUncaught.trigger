trigger TmdClsUncaught on Account (before insert) {
  if (Trigger.new[0].Name != 'clsUncaught') return;
  class OwnException extends Exception { } throw new OwnException('own');
}
