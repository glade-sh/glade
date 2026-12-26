public class VHold {
	public VSub sub; public VBase base; public Object anyv; public VFace face;
	public VSub prop { get; set; }
	public List<VSub> subs = new List<VSub>(); public List<VBase> bases = new List<VBase>(); public List<Object> anys = new List<Object>();
	public Map<String, VSub> subMap = new Map<String, VSub>(); public Map<String, Object> anyMap = new Map<String, Object>();
	public static VSub kept; public static Object keptAny; public static VBase keptBase; public static List<VSub> keptList = new List<VSub>(); public static VHold last;
	public VHold(Boolean fresh, VSub s, VBase b) {
		if (fresh) { sub = new VSub(); anyv = sub; } else { sub = s; anyv = b; }
		base = sub; face = sub; prop = sub; subs.add(sub); bases.add(b); anys.add(sub); subMap.put('k', sub); anyMap.put('k', sub);
		kept = sub; keptAny = sub; keptBase = sub; keptList = new List<VSub>{ sub }; last = this;
	}
	public void touchBase() { base.text = 't'; }
	public Integer look(VBase b) { return subs.size(); }
	public void addTo(VBase b) { bases.add(b); }
}
