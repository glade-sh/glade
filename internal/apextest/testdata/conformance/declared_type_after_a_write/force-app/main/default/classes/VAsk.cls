public class VAsk {
	static String over(VChild c) { return 'child'; }
	static String over(VParent p) { return 'parent'; }
	static String only(VChild c) { return 'only child'; }
	static String wide(Object o) { return 'object'; }
	static String wide(VParent o) { return 'parent'; }
	static String wide(VChild o) { return 'child'; }
	public static String ask() { return over(VKept.one) + ' ' + wide(VKept.anyv); }
	public static String askOnly() { return only(VKept.one); }
}
