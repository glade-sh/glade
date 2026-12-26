public class VOps {
	public static List<String> marks = new List<String>();
	public static void base(VBase p) {}
	public static void object(Object p) {}
	public static void face(VFace p) {}
	public static void sub(VSub p) {}
	public static void write(VBase p) { p.text = p.text + 'w'; }
	public static void writeList(VBase p) { p.rows.add('w'); }
	public static void otherList(VBase p, List<String> log) { log.add('o'); }
	public static void rebind(VBase p, VBase q) { p = q; }
	public static void rebindTwo(VBase p, VBase q) { VBase t = p; p = q; q = t; p.text = 'r'; }
	public static VBase back(VBase p) { return p; }
	public static void holder(VHold h) {}
	public static void throwing(VBase p) { p.rows.add('t'); throw new IllegalArgumentException('t'); }
	public static void viaStatic() { VHold.kept.text = 'static'; }
	public static void viaStaticAdd() { VHold.kept.rows.add('s'); marks.add('m'); }
	public static void sortThem(List<VSub> all) { all.sort(); }
	public static void save(Account a) { insert a; }
	public static String over(VSub p) { return 'S'; }
	public static String over(VBase p) { return 'B'; }
	public static String over(VFace p) { return 'F'; }
	public static String over(Object p) { return 'O'; }
	public static String kinds(VHold h) {
		return over(h.sub) + over(h.base) + over(h.anyv) + over(h.face) + over(h.prop) + over(h.subs[0]) + over(h.bases[0]) + over(h.anys[0]) + over(h.subs.get(0)) + over(h.subMap.get('k')) + over(h.anyMap.get('k'))
			+ over(VHold.kept) + 'any ' + over(VHold.keptAny) + over(VHold.keptBase) + over(VHold.keptList[0]) + over(VHold.last.sub) + over(VHold.last.anyv);
	}
	public static String calls(VHold h) {
		String out = h.sub.f('x') + ',' + h.base.f('x') + ',' + h.prop.f('x') + ',' + h.subs[0].f('x') + ',' + h.bases[0].f('x') + ',' + h.subMap.get('k').f('x') + ',' + VHold.kept.f('x') + ',' + VHold.keptBase.f('x') + ',' + VHold.keptList[0].f('x') + ',' + VHold.last.sub.f('x') + ',' + h.face.me() + h.sub.me();
		return out + h.sub.open(h.sub) + h.sub.openSub(h.sub) + (h.anyv instanceof VSub) + (h.anyv instanceof Comparable) + (h.sub == h.base) + h.sub.equals(h.anyv);
	}
	public static String names(VHold h) {
		String out = new VMade(h.sub).how + new VMade(h.anyv).how + new VMade(h.base).how + new VMade(h.sub, 1).how + new VMade(h.anyv, 1).how;
		for (Object o : new List<Object>{ h.sub, h.anyv, h.base, VHold.kept, VHold.keptAny }) { out += over(o); try { Account a = (Account) o; } catch (TypeException e) { out += e.getMessage(); } }
		for (VSub s : h.subs) { out += over(s) + s.f('y'); }
		for (VBase s : h.bases) { out += over(s) + s.f('y'); }
		return out + (h.anyv == null ? '' : String.valueOf(h.anyv).substring(0, 5)) + JSON.serialize(h.sub.text) + ((VSub) h.anyv).f('c') + ((VBase) h.anyv).f('c');
	}
}
