@IsTest private class VOrderTest {
	static String run() { VKept.one = new VChild(); VKept.anyv = VKept.one; String out = VAsk.ask(); VWriter.touch(VKept.one); return out + ' then ' + VAsk.ask(); }
	@IsTest static void a1() { Seen.line('answer', run()); Seen.done(); }
	@IsTest static void a2() { Seen.line('answer', run()); Seen.done(); }
	@IsTest static void a3() { Seen.line('answer', run()); Seen.done(); }
	@IsTest static void b1() { run(); Seen.line('answer', VAsk.askOnly()); Seen.done(); }
	@IsTest static void b2() { run(); Seen.line('answer', VAsk.askOnly()); Seen.done(); }
}
