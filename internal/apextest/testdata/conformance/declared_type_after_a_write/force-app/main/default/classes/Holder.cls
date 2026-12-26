public class Holder {
	public static Object keptAny;
	public Object anyField;
	public Object anyProperty { get; set; }
	public HeldSub typed;
	public HeldSub typedProperty { get; private set; }
	public List<Object> anys = new List<Object>();
	public List<HeldSub> subs = new List<HeldSub>();
	public Map<String, Object> named = new Map<String, Object>();
	public Holder(HeldSub given) {
		keptAny = given; anyField = given; anyProperty = given; typed = given; typedProperty = given;
		anys.add(given); subs.add(given); named.put('a', given);
	}
	public Holder() {
		keptAny = new HeldSub(); anyField = keptAny; anyProperty = keptAny; typed = (HeldSub) keptAny; typedProperty = typed;
		anys.add(keptAny); subs.add(typed); named.put('a', keptAny);
	}
	static String over(Object given) { return 'O'; }
	static String over(HeldBase given) { return 'B'; }
	static String over(HeldSub given) { return 'S'; }
	public String told() {
		return over(anyField) + over(anyProperty) + over(typed) + over(typedProperty) + over(anys[0]) + over(subs[0]) + over(named.get('a')) + ' ' + over(keptAny);
	}
}
