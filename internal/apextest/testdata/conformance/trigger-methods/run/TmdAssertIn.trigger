trigger TmdAssertIn on Account (before insert) {
  if (Trigger.new[0].Name != 'assertIn') return;
  void chk(Boolean b) { System.assert(b, 'from trigger'); } chk(false);
}
