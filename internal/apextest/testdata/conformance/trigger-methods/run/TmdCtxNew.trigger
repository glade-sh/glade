trigger TmdCtxNew on Account (before insert) {
  if (Trigger.new[0].Name != 'ctxNew') return;
  String rd() { return '' + Trigger.new.size() + Trigger.isInsert + Trigger.isBefore + Trigger.isExecuting + Trigger.operationType + Trigger.size + (Trigger.old == null) + (Trigger.newMap == null); } Trigger.new[0].Description = rd();
}
