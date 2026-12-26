trigger TmdClsException on Account (before insert) {
  if (Trigger.new[0].Name != 'clsException') return;
  class OwnException extends Exception { } String m; try { throw new OwnException('own'); } catch (OwnException e) { m = e.getMessage() + e.getTypeName(); } Trigger.new[0].Description = m;
}
