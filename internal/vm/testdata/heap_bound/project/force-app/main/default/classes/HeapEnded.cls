public class HeapEnded {
	static void fail() { throw new IllegalArgumentException('stop'); }
	public static void finallyAfterThrow() { try { fail(); } finally { Integer x = 1; String s = HeapHolder.big(3); } }
	public static void finallyAfterCatch() { try { try { fail(); } catch (Exception e) { Integer y = 2; fail(); } finally { String s = HeapHolder.big(4); Integer x = s.length(); } } finally { Integer z = 3; } }
	public static String catchReturns() { try { fail(); } catch (Exception e) { Integer x = 1; String s = HeapHolder.big(5); return 'bad'; } return ''; }
	public static String blockReturns() { String kept = HeapHolder.big(1); for (Integer i = 0; i < 3; i++) { if (i == 1) { Integer x = 1; String s = HeapHolder.big(6); return 'bad'; } } return ''; }
	public static String returnThroughFinally() { String kept = HeapHolder.big(2); try { Integer w = 1; return 'bad'; } finally { Integer x = 1; String s = HeapHolder.big(7); } }
	public static String returnsLast() { String kept = HeapHolder.big(2); Integer x = 1; return 'bad'; }
	static void done() { }
	public static void endsWithCatch() { String kept = HeapHolder.big(1); try { fail(); } catch (Exception e) { Integer x = 1; String s = HeapHolder.big(8); done(); } }
	public static void endsWithBlock(Integer n) { String kept = HeapHolder.big(1); if (n > 0) { Integer x = 1; String s = HeapHolder.big(8); done(); } }
	public static void endsWithSwitch(Integer n) { String kept = HeapHolder.big(1); switch on n { when 1 { Integer x = 1; String s = HeapHolder.big(8); done(); } when else { done(); } } }
	public static void endsWithLoop() { String kept = HeapHolder.big(1); for (Integer i = 0; i < 3; i++) { Integer x = 1; String s = HeapHolder.big(8); done(); } }
	public static Integer countRows() { String kept = HeapHolder.big(1); { Integer x = 1; String s = HeapHolder.big(8); return [SELECT COUNT() FROM Account]; } }
}
