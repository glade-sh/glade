trigger TmdWriteTop on Account (before insert) {
  if (Trigger.new[0].Name != 'writeTop') return;
  Integer n = 1; String s = 'a'; List<Integer> l = new List<Integer>(); void w() { n += 2; s = s + 'b'; l.add(n); n *= 2; } w(); w(); Trigger.new[0].Description = n + s + l;
}
