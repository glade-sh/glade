trigger TmdSobjGeneric on Account (before insert) {
  if (Trigger.new[0].Name != 'sobjGeneric') return;
  String nm(SObject s) { return (String) s.get('Name'); } Trigger.new[0].Description = nm(Trigger.new[0]) + nm((SObject) Trigger.new[0]);
}
