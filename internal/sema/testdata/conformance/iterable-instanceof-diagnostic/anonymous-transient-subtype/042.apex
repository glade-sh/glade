class ProbeBase {}
class ProbeChild extends ProbeBase {}
List<ProbeChild> values = new List<ProbeChild>();
Boolean result = values instanceof Iterable<ProbeBase>;
