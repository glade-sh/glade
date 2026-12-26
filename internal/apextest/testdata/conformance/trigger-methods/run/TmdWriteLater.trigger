trigger TmdWriteLater on Account (before insert) {
  if (Trigger.new[0].Name != 'writeLater') return;
  void wr() { lone = 'W'; } wr(); String lone; Trigger.new[0].Description = '' + lone;
}
