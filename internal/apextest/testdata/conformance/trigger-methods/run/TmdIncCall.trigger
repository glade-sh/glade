trigger TmdIncCall on Account (before insert) {
  if (Trigger.new[0].Name != 'incCall') return;
  Integer n = 0; Integer next() { return n++; } List<Integer> l = new List<Integer>{ next(), next(), ++n }; Trigger.new[0].Description = '' + l + n;
}
