trigger TmdClsMap on Account (before insert) {
  if (Trigger.new[0].Name != 'clsMap') return;
  class Box { String s; Box(String s) { this.s = s; } public Boolean equals(Object o) { return ((Box) o).s == s; } public Integer hashCode() { return 1; } } Map<Box, Integer> m = new Map<Box, Integer>(); m.put(new Box('a'), 1); m.put(new Box('a'), 2); Trigger.new[0].Description = '' + m.size();
}
