class ProbeBase {}
class ProbeChild extends ProbeBase {}
List<ProbeChild> values = new List<ProbeChild>();
Boolean result = true && values instanceof Iterable<ProbeBase>;
