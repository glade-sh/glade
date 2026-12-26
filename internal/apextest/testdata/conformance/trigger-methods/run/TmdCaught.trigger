trigger TmdCaught on Account (before insert) {
  if (Trigger.new[0].Name != 'caught') return;
  Integer boom(Integer n) { return 1 / n; } String m; try { boom(0); } catch (MathException e) { m = e.getMessage() + '|' + e.getLineNumber() + '|' + e.getStackTraceString(); } Trigger.new[0].Description = m;
}
