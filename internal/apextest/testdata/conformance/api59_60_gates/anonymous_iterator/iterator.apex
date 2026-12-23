class ProbeBase {}
class ProbeChild extends ProbeBase {}
List<ProbeChild> values = new List<ProbeChild>();
Boolean result = values instanceof Iterable<ProbeBase>;
System.assert(false, 'ITER_OBS|instanceof=' + result);
