trigger TmdClsSort on Account (before insert) {
  if (Trigger.new[0].Name != 'clsSort') return;
  class Box implements Comparable { Integer n; Box(Integer n) { this.n = n; } public Integer compareTo(Object o) { return n - ((Box) o).n; } } List<Box> l = new List<Box>{ new Box(3), new Box(1) }; l.sort(); Trigger.new[0].Description = '' + l[0].n + l[1].n;
}
