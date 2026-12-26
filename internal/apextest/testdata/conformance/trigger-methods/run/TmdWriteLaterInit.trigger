trigger TmdWriteLaterInit on Account (before insert) {
  if (Trigger.new[0].Name != 'writeLaterInit') return;
  void wr() { lone = 'W'; } wr(); String lone = 'L'; Trigger.new[0].Description = '' + lone;
}
