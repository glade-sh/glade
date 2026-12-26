trigger TmdAnnot on Account (before insert) {
  if (Trigger.new[0].Name != 'annot') return;
  @SuppressWarnings('PMD') String f() { return 'ann'; } Trigger.new[0].Description = f();
}
