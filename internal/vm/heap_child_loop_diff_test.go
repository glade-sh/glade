package vm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// strictHeapChildLoopSetup inserts parents with queried child lists and binds
// accts to them, with Limits.getHeapSize samples taken from inside the loops.
const strictHeapChildLoopSetup = `List<Account> seed = new List<Account>();
for (Integer i = 0; i < 12; i++) { seed.add(new Account(Name = 'a' + i)); }
insert seed;
List<Contact> kids = new List<Contact>();
for (Account p : seed) {
  for (Integer j = 0; j < 3; j++) { kids.add(new Contact(LastName = 'c' + j, AccountId = p.Id)); }
}
insert kids;
seed = null;
kids = null;
List<Account> accts = [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName) FROM Account ORDER BY Name];
`

// strictHeapChildLoopScripts iterate child relationship lists of record
// locals, the shape an enhanced for prices from the cache, mixed with every
// way the body can stop that proof holding.
var strictHeapChildLoopScripts = map[string]string{
	"nested loops": `Integer n = 0;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    n++;
    if (c.LastName == 'c1') { n += 2; System.debug('s ' + n + ' ' + Limits.getHeapSize()); }
  }
  System.debug('o ' + n + ' ' + Limits.getHeapSize());
}`,
	"record local source": `Account a = accts[3];
Integer n = 0;
for (Integer r = 0; r < 4; r++) {
  for (Contact c : a.Contacts) { n++; System.debug('s ' + n + ' ' + Limits.getHeapSize()); }
  if (r == 1) { a = accts[5]; }
}`,
	"keep elements": `List<Contact> keep = new List<Contact>();
Map<String, Contact> byName = new Map<String, Contact>();
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    keep.add(c);
    byName.put(a.Name + c.LastName, c);
    System.debug('s ' + keep.size() + ' ' + Limits.getHeapSize());
  }
}
keep = null;
System.debug('dropped ' + Limits.getHeapSize());`,
	"rebind root inside": `Integer n = 0;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    n++;
    if (c.LastName == 'c1') { a = new Account(Name = 'fresh' + n); }
    System.debug('s ' + n + ' ' + Limits.getHeapSize());
  }
}
Account b = accts[0];
for (Contact c : b.Contacts) {
  b = new Account(Name = 'gone');
  System.debug('b ' + Limits.getHeapSize());
}`,
	"alias mutations": `List<Contact> held = accts[2].Contacts;
Account alias = accts[2];
Integer n = 0;
for (Account a : accts) {
  Account same = a;
  for (Contact c : a.Contacts) {
    same.Name = 'renamed' + n;
    c.LastName = c.LastName + 'x';
    alias = a;
    held.add(new Contact(LastName = 'h' + n));
    n++;
    System.debug('s ' + n + ' ' + held.size() + ' ' + Limits.getHeapSize());
  }
}`,
	"element writes": `Integer n = 0;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    c.Email = 'x' + n + '@example.com';
    c.Description = 'description text that grows ' + n;
    n++;
    System.debug('s ' + n + ' ' + Limits.getHeapSize());
  }
}`,
	"replace child list": `Integer n = 0;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    n++;
    if (c.LastName == 'c0') {
      a = (Account) JSON.deserialize('{"attributes":{"type":"Account"},"Name":"j' + n + '"}', Account.class);
    }
    System.debug('s ' + n + ' ' + Limits.getHeapSize());
  }
}`,
	"overridden names": `List<Contact> Contacts = new List<Contact>{ new Contact(LastName = 'local') };
Map<String, Object> holder = new Map<String, Object>{ 'Contacts' => Contacts };
Integer n = 0;
for (Account account : accts) {
  for (Contact contact : account.Contacts) {
    for (Contact c : Contacts) { n++; }
    Contacts.add(contact);
    System.debug('s ' + n + ' ' + Contacts.size() + ' ' + Limits.getHeapSize());
  }
  for (Contact contact : account.contacts) { n++; System.debug('l ' + n + ' ' + Limits.getHeapSize()); }
}`,
	"break continue and throw": `Integer n = 0;
for (Account a : accts) {
  try {
    for (Contact c : a.Contacts) {
      n++;
      if (c.LastName == 'c0') { continue; }
      if (n > 20 && c.LastName == 'c1') { break; }
      if (n == 9) { throw new DmlException('stop ' + n); }
      System.debug('s ' + n + ' ' + Limits.getHeapSize());
    }
  } catch (DmlException e) {
    System.debug('caught ' + e.getMessage() + ' ' + Limits.getHeapSize());
  }
}`,
	"getSObjects and empty": `Integer n = 0;
Account none = new Account(Name = 'none');
for (Contact c : none.Contacts) { n++; }
for (Account a : accts) {
  for (SObject c : a.getSObjects('Contacts')) { n++; System.debug('s ' + n + ' ' + Limits.getHeapSize()); }
}`,
	"loop var outlives": `List<Contact> grow = new List<Contact>();
Contact last;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    grow.add(new Contact(LastName = 'g' + grow.size()));
    last = c;
    System.debug('s ' + grow.size() + ' ' + Limits.getHeapSize());
  }
}
accts = null;
System.debug('end ' + last.LastName + ' ' + Limits.getHeapSize());`,
}

func strictHeapChildLoopOrg(t testing.TB) *storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	return &org
}

// countingCancelContext reports cancellation from the n-th Err call on. The
// VM polls Err at the same points whichever way it prices the heap, so both
// runs stop at the same statement.
type countingCancelContext struct {
	calls, after int
}

func (c *countingCancelContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c *countingCancelContext) Done() <-chan struct{}       { return nil }
func (c *countingCancelContext) Value(any) any               { return nil }
func (c *countingCancelContext) Err() error {
	c.calls++
	if c.calls > c.after {
		return context.Canceled
	}
	return nil
}

type strictHeapChildLoopRun struct {
	outcome  strictHeapDiffOutcome
	walked   int
	priced   int
	errCalls int
}

func runStrictHeapChildLoop(t *testing.T, source string, caps LimitCaps, plansOff bool, cancelAfter int) strictHeapChildLoopRun {
	t.Helper()
	defer SetHeapStatementPlansOffForTest(plansOff)()
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = !plansOff
	defer func() { heapVerifyAgainstFullWalk = previous }()
	program, err := CompileAnonymous(strictHeapChildLoopSetup + source)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(strictHeapChildLoopOrg(t))
	machine.SetLimitMode(LimitModeStrict)
	machine.SetLimitCaps(caps)
	// Verify every check, not just the first heapVerifyFullBudget.
	machine.heapVerified = -1 << 40
	var ctx *countingCancelContext
	if cancelAfter > 0 {
		ctx = &countingCancelContext{after: cancelAfter}
		machine.SetContext(ctx)
	}
	result, runErr := machine.Execute(program)
	run := strictHeapChildLoopRun{
		outcome: strictHeapDiffOutcome{
			debug:      result.Debug,
			limits:     result.Limits,
			violations: result.LimitViolations,
			heap:       machine.limits.HeapSize,
		},
		walked: machine.heapCheck.walked,
		priced: machine.heapCheck.priced,
	}
	if ctx != nil {
		run.errCalls = ctx.calls
	}
	if runErr != nil {
		run.outcome.err = runErr.Error()
		var rt *RuntimeError
		if errors.As(runErr, &rt) {
			run.outcome.errType = rt.Type
			run.outcome.stack = rt.Stack
		}
	}
	return run
}

// Every strict outcome of a run that prices enhanced for loops over child
// relationship lists equals the run that walks the heap on each statement:
// debug lines with every Limits.getHeapSize sample, the LimitException type,
// message and stack, recorded violations, limits and the final heap. The
// priced run also compares each priced check with currentHeapSizeFullWalk.
// Each script runs uncapped, under the async profile, under caps that stop it
// at many statements (including one byte below its final heap), and cancelled
// at points spread over the run.
func TestStrictHeapChildRelationshipLoopMatchesFullWalk(t *testing.T) {
	for name, source := range strictHeapChildLoopScripts {
		t.Run(name, func(t *testing.T) {
			sync, _ := LimitCapsForProfile("default")
			async, _ := LimitCapsForProfile("strict-async")
			base := runStrictHeapChildLoop(t, source, sync, true, 0)
			if base.outcome.err != "" {
				t.Fatalf("uncapped run err = %q", base.outcome.err)
			}
			end := base.outcome.heap
			type variant struct {
				label  string
				caps   LimitCaps
				cancel int
			}
			variants := []variant{{"default", sync, 0}, {"strict-async", async, 0}}
			for _, cap := range []int{end / 3, end / 2, end * 2 / 3, end * 3 / 4, end * 4 / 5, end * 6 / 7, end * 9 / 10, end * 19 / 20, end - 200, end - 1} {
				capped := sync
				capped.HeapSize = cap
				variants = append(variants, variant{fmt.Sprintf("cap %d", cap), capped, 0})
			}
			polls := runStrictHeapChildLoop(t, source, sync, true, 1<<30).errCalls
			for _, at := range []int{polls / 3, polls / 2, polls * 2 / 3, polls * 5 / 6, polls - 1} {
				variants = append(variants, variant{fmt.Sprintf("cancel %d/%d", at, polls), sync, at})
			}
			stopped, cancelled := 0, 0
			for _, v := range variants {
				want := runStrictHeapChildLoop(t, source, v.caps, true, v.cancel)
				got := runStrictHeapChildLoop(t, source, v.caps, false, v.cancel)
				if !reflect.DeepEqual(got.outcome, want.outcome) {
					t.Fatalf("%s: priced outcome differs from full walk:\n got  %+v\n want %+v", v.label, got.outcome, want.outcome)
				}
				if got.errCalls != want.errCalls {
					t.Fatalf("%s: cancellation polls %d, full walk %d", v.label, got.errCalls, want.errCalls)
				}
				SkipHeapChecksForTest(func() { got = runStrictHeapChildLoop(t, source, v.caps, false, v.cancel) })
				if !reflect.DeepEqual(got.outcome, want.outcome) || got.errCalls != want.errCalls {
					t.Fatalf("%s: outcome with skipped checks differs from full walk:\n got  %+v\n want %+v", v.label, got.outcome, want.outcome)
				}
				switch {
				case strings.Contains(want.outcome.err, "Too many heapSize: "):
					if want.outcome.errType != "System.LimitException" || len(want.outcome.stack) == 0 || want.outcome.stack[0].Line == 0 {
						t.Fatalf("%s: heap exception without a located stack: %+v", v.label, want.outcome)
					}
					stopped++
				case v.cancel > 0 && strings.Contains(want.outcome.err, context.Canceled.Error()):
					cancelled++
				case want.outcome.err != "":
					t.Fatalf("%s: unexpected err %q", v.label, want.outcome.err)
				}
			}
			if stopped < 6 {
				t.Fatalf("only %d capped runs threw the heap LimitException", stopped)
			}
			if cancelled < 4 {
				t.Fatalf("only %d runs were cancelled", cancelled)
			}
		})
	}
}

// The nested child loop is priced: past the setup, iterating child lists adds
// no full walks, where the iterable read used to force one per element.
func TestStrictHeapChildRelationshipLoopPricesElements(t *testing.T) {
	sync, _ := LimitCapsForProfile("default")
	setupOnly := runStrictHeapChildLoop(t, "", sync, false, 0)
	looped := runStrictHeapChildLoop(t, `Integer n = 0;
for (Account a : accts) {
  for (Contact c : a.Contacts) {
    n++;
    if (c.LastName == 'c1') { n += 2; }
  }
}
System.debug(n);`, sync, false, 0)
	if looped.outcome.err != "" || len(looped.outcome.debug) != 1 || looped.outcome.debug[0] != "60" {
		t.Fatalf("run = %+v", looped.outcome)
	}
	if extra := looped.walked - setupOnly.walked; extra > 1 {
		t.Fatalf("nested child loop walked the heap %d more times than setup (%d priced)", extra, looped.priced)
	}
}

// BenchmarkStrictHeapChildRelationshipLoop iterates the child lists of 60
// queried parents, eight children each, the shape of a formula-field scan.
func BenchmarkStrictHeapChildRelationshipLoop(b *testing.B) {
	heapVerifyAgainstFullWalk = false
	org := strictHeapChildLoopOrg(b)
	setup, err := CompileAnonymous(`List<Account> seed = new List<Account>();
for (Integer i = 0; i < 60; i++) { seed.add(new Account(Name = 'a' + i, Description = 'parent description ' + i)); }
insert seed;
List<Contact> kids = new List<Contact>();
for (Account p : seed) {
  for (Integer j = 0; j < 8; j++) { kids.add(new Contact(LastName = 'c' + j, Email = 'c' + j + '@example.com', AccountId = p.Id)); }
}
insert kids;`)
	if err != nil {
		b.Fatal(err)
	}
	seeder := New(nil)
	seeder.SetOrg(org)
	if _, err := seeder.Execute(setup); err != nil {
		b.Fatal(err)
	}
	program, err := CompileAnonymous(`List<Account> accts = [SELECT Id, Name, Description, (SELECT Id, LastName, Email FROM Contacts) FROM Account];
Integer n = 0;
for (Integer pass = 0; pass < 5; pass++) {
  for (Account a : accts) {
    for (Contact c : a.Contacts) {
      n++;
      if (c.LastName == 'c1') { n += 2; }
    }
  }
}
System.debug(n);`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine := New(nil)
		machine.SetOrg(org)
		machine.SetLimitMode(LimitModeStrict)
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}
