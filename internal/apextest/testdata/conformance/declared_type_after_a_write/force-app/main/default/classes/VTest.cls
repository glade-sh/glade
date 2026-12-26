@IsTest private class VTest {
	static void say(String at, VHold h) { Seen.line(at.trim(), VOps.kinds(h) + ' ' + VOps.calls(h) + ' ' + VOps.names(h)); }
	@IsTest static void backFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VBase again = VOps.back(b); VOps.object(again);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void backLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VBase again = VOps.back(b); VOps.object(again);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void backObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VBase again = VOps.back(b); VOps.object(again);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void baseSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void countFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.count++;
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void countLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.count++;
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void countObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.count++;
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = b; VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = b; VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = b; VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleHoldFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.owner = h; VOps.holder(h); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleHoldLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.owner = h; VOps.holder(h); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleHoldObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.owner = h; VOps.holder(h); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = s; VOps.base(s); VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = s; VOps.base(s); VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void cycleSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.friend = s; VOps.base(s); VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directAnyFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			((VBase) h.anyv).text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directAnyLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			((VBase) h.anyv).text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directAnyObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			((VBase) h.anyv).text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directEachFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			for (VBase each : h.bases) { each.text = 'd'; }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directEachLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			for (VBase each : h.bases) { each.text = 'd'; }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directEachObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			for (VBase each : h.bases) { each.text = 'd'; }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directElemFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.bases[0].text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directElemLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.bases[0].text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directElemObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.bases[0].text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directListFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.rows = new List<String>{ 'n' };
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directListLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.rows = new List<String>{ 'n' };
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directListObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.rows = new List<String>{ 'n' };
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSlotFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.base.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSlotLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.base.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSlotObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.base.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void directSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.text = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void dmlFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.save(new Account(Name = 'v')); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void dmlLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.save(new Account(Name = 'v')); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void dmlObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.save(new Account(Name = 'v')); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void faceFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.face(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void faceLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.face(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void faceObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.face(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.look(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.look(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.look(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderAddFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.addTo(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderAddLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.addTo(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void holderAddObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.addTo(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markPlainFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markPlainLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markPlainObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.markPlain();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markThisFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markThis();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markThisLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markThis();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void markThisObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.markThis();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void noneFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void noneLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void noneObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void objectSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void otherListFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.otherList(b, log);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void otherListLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.otherList(b, log);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void otherListObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.otherList(b, log);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void plusFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text += 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void plusLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text += 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void plusObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.text += 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void propFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.auto = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void propLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.auto = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void propObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.auto = 'd';
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebindFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebind(b, h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebindLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebind(b, h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebindObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebind(b, h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebind2Fresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebindTwo(b, s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebind2Local() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebindTwo(b, s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void rebind2Object() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.rebindTwo(b, s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.base(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotAnyFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(h.anyv);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotAnyLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(h.anyv);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void slotAnyObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.object(h.anyv);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void sortedFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sortThem(h.subs); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void sortedLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sortThem(h.subs); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void sortedObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sortThem(h.subs); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStatic(); VOps.base(VHold.kept);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStatic(); VOps.base(VHold.kept);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStatic(); VOps.base(VHold.kept);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticAddFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStaticAdd(); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticAddLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStaticAdd(); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void staticAddObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.viaStaticAdd(); VOps.base(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void subFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sub(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void subLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sub(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void subObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.sub(s);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisListFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.grow();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisListLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.grow();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisListObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			b.grow();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisSubFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisSubLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void thisSubObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			s.me();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void throwingFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			try { VOps.throwing(b); } catch (IllegalArgumentException e) { log.add('caught'); }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void throwingLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			try { VOps.throwing(b); } catch (IllegalArgumentException e) { log.add('caught'); }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void throwingObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			try { VOps.throwing(b); } catch (IllegalArgumentException e) { log.add('caught'); }
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void viaHoldFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.touchBase();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void viaHoldLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.touchBase();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void viaHoldObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			h.touchBase();
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.write(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.write(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.write(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeListFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeListLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeListObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(b);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeOwnFresh() {
		List<String> log = new List<String>();
		VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeOwnLocal() {
		List<String> log = new List<String>();
		VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
	@IsTest static void writeOwnObject() {
		List<String> log = new List<String>();
		Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;
		say('before ', h);
		for (Integer i = 0; i < 3; i++) {
			VOps.writeList(h.sub);
			say('after ' + i + ' ', h);
		}
		Seen.done();
	}
}
