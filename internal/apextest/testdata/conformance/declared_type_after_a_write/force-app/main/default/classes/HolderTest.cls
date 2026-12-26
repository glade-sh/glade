@IsTest private class HolderTest {
	private static String run(Boolean fresh, Boolean own, Boolean handedOver) {
		Holder h = fresh ? new Holder() : new Holder(new HeldSub());
		HeldSub s = h.typed;
		String out = h.told();
		if (own) { s.touch(); s.touchThis(); }
		HeldBase b = h.subs[0];
		if (handedOver) { System.runAs(new User(Id = UserInfo.getUserId())) { b.n = 2; b.s = 'x'; } } else { b.n = 2; b.s = 'x'; }
		out += ' ' + h.told();
		s.touch();
		return out + ' ' + h.told();
	}
	@IsTest static void ownThenBound() { Seen.line('answer', run(false, true, false) + '; ' + run(true, true, false)); Seen.done(); }
	@IsTest static void ownThenHandedOver() { Seen.line('answer', run(false, true, true) + '; ' + run(true, true, true)); Seen.done(); }
	@IsTest static void bound() { Seen.line('answer', run(false, false, false) + '; ' + run(true, false, false)); Seen.done(); }
	@IsTest static void handedOver() { Seen.line('answer', run(false, false, true) + '; ' + run(true, false, true)); Seen.done(); }
}
