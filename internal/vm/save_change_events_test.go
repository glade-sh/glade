package vm

import (
	"strings"
	"testing"
)

// NATIVE refusal_observer_state/org.tsv:34-81. An early delivery stays
// delivered. The next one includes the accepted edit and no rejected peer.
func TestSaveAttemptChangeEvents(t *testing.T) {
	for _, atomic := range []bool{false, true} {
		name, save, want := "partial", `
			Database.SaveResult[] saved=Database.update(rows,false);
			System.assert(saved[0].isSuccess() && !saved[1].isSuccess());`, "a b attempt2 attempt1 kept later"
		if atomic {
			name, save, want = "atomic", `
			try {update rows;System.assert(false);}catch(DmlException e){System.assertEquals(1,e.getDmlIndex(0));}`, "a b attempt2 later"
		}
		t.Run(name, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, "journal", true)
			for _, trigger := range []Trigger{
				{Name: "Veto", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: f.compile(`
					if(Trigger.new[0].Name!='later') System.debug('attempt'+Trigger.size);
					for(Account a:Trigger.new) if(a.Name=='refuse') a.addError('refused');`)},
				{Name: "Observe", Object: "AccountChangeEvent", Timing: triggerTimingAfter, Operation: "insert", Program: f.compile(`
					for(AccountChangeEvent e:Trigger.new) System.debug(e.Name);`)},
			} {
				if err := f.machine.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			r := f.run(`
				Test.enableChangeDataCapture();
				Account a=new Account(Name='a'),b=new Account(Name='b');
				Account[] rows=new Account[]{a,b}; insert rows;
				Test.getEventBus().deliver();
				a.Name='kept';b.Name='refuse';` + save + `
				Test.getEventBus().deliver();
				System.assertEquals('b',[SELECT Name FROM Account WHERE Id=:b.Id].Name);
				b.Name='later'; update b; Test.getEventBus().deliver();
				Test.getEventBus().deliver();`)
			if got := strings.Join(r.Debug, " "); got != want {
				t.Fatalf("change events %q, want %q", got, want)
			}
		})
	}
}
