trigger TmdReadLater on Account (before insert) {
  if (Trigger.new[0].Name != 'readLater') return;
  String rd() { return 'x' + lone; } String first = rd(); String lone = 'L'; Trigger.new[0].Description = first + rd();
}
