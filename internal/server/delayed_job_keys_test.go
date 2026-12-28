package server

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

const heldKeysClass = `public class HeldKeys implements Queueable {
	public class Tag {
		public Integer n;
		public Tag(Integer n) { this.n = n; }
		public Integer hashCode() { return n; }
		public Boolean equals(Object o) { return o instanceof Tag && ((Tag) o).n == n; }
	}
	public class Plain { public String label; }
	Map<Account,Integer> records = new Map<Account,Integer>();
	Map<Tag,Integer> tags = new Map<Tag,Integer>();
	Map<List<Tag>,Integer> lists = new Map<List<Tag>,Integer>();
	Map<Plain,Integer> plain = new Map<Plain,Integer>();
	Set<Account> members = new Set<Account>();
	Set<Tag> tagSet = new Set<Tag>();
	Account a = new Account(Name='A');
	Account b = new Account(Name='B');
	Tag one = new Tag(1);
	Tag two = new Tag(2);
	Plain p = new Plain();
	Plain q = new Plain();
	public HeldKeys() {
		records.put(a, 1); records.put(b, 2);
		tags.put(one, 1); tags.put(two, 2);
		lists.put(new List<Tag>{one}, 1); lists.put(new List<Tag>{two}, 2);
		plain.put(p, 1); plain.put(q, 2);
		members.add(a); members.add(b);
		tagSet.add(one); tagSet.add(two);
		b.Name = 'A';
		two.n = 1;
	}
	@RemoteAction public static Id submit(Integer minutes) {
		return minutes == 0 ? System.enqueueJob(new HeldKeys()) : System.enqueueJob(new HeldKeys(), minutes);
	}
	String lookups() {
		return records.get(b) + ',' + tags.get(two) + ',' + lists.get(new List<Tag>{two}) + ',' + plain.get(q) + ',' + members.contains(b) + ',' + tagSet.contains(two);
	}
	public void execute(QueueableContext c) {
		String seen = records.size() + '' + tags.size() + lists.size() + plain.size() + members.size() + tagSet.size();
		seen += ' ' + records.values() + tags.values() + lists.values() + plain.values();
		seen += ' ' + lookups();
		b.Name = 'B';
		two.n = 2;
		seen += ' ' + lookups();
		records.put(b, 5); tags.put(two, 5); lists.put(new List<Tag>{two}, 5); members.add(b); tagSet.add(two);
		seen += ' ' + records.size() + tags.size() + lists.size() + members.size() + tagSet.size();
		Map<Account,Integer> copied = records.clone();
		seen += ' ' + copied.get(b) + records.remove(b) + records.size();
		for (Account key : records.keySet()) { key.Description = 'w'; }
		for (Tag key : tags.keySet()) { key.n += 10; }
		seen += ' ' + a.Description + one.n + two.n;
		insert new Account(Name='seen', Description=seen);
	}
}`

// A key that changed after it was put in stays an entry of its own, also when
// the job waits in the database. The delayed job sees what the immediate one does.
func TestDelayedJobKeepsChangedKeys(t *testing.T) {
	host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(apexSource("HeldKeys", "class", heldKeysClass), map[string]string{
		"pages/Remote.page":          `<apex:page controller="HeldKeys"></apex:page>`,
		"pages/Remote.page-meta.xml": `<ApexPage><apiVersion>62.0</apiVersion><label>Remote</label></ApexPage>`,
	}))
	immediate := runHeldKeys(t, host, 0)
	// The end shows that a key of a map and the field are one object.
	if !strings.HasPrefix(immediate, "222222 (1, 2)(1, 2)(1, 2)(1, 2) ") || !strings.HasSuffix(immediate, " w1112") {
		t.Errorf("immediate job saw %q", immediate)
	}
	if delayed := runHeldKeys(t, host, 1); delayed != immediate {
		t.Errorf("delayed job saw %q, the immediate one %q", delayed, immediate)
	}
}

func runHeldKeys(t *testing.T, host asyncDrainHost, minutes int) string {
	t.Helper()
	configureVisualforceTestPrincipal(t, host.handler)
	runDelayedRemote(t, host, fmt.Sprintf(`[{"action":"HeldKeys","method":"submit","data":[%d],"type":"rpc","tid":1}]`, minutes), minutes)
	seen := ""
	accounts := host.handler.Org.Objects["Account"]
	for id, row := range accounts.Records {
		if row.Fields["Name"].String == "seen" {
			seen = row.Fields["Description"].String
			delete(accounts.Records, id)
		}
	}
	if seen == "" {
		t.Fatalf("no result after %d minutes", minutes)
	}
	return seen
}

func runDelayedRemote(t *testing.T, host asyncDrainHost, call string, minutes int) *RestartingServer {
	t.Helper()
	s := host.handler
	storage.EnsureDeterministicPlatformData(s.Org)
	storage.EnsureStandardObject(s.Org, "AsyncApexJob")
	db, err := storage.OpenSQLite(t.TempDir() + "/jobs.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.SetProjectBinding(storage.ProjectBinding{ProjectRoot: s.Source.Project.Root}); err != nil {
		t.Fatal(err)
	}
	if err := db.Save(*s.Org); err != nil {
		t.Fatal(err)
	}
	s.Store = db
	now := time.Now().UTC()
	s.Org.SetLocalJobClock(func() time.Time { return now })
	if responses := postVisualforceRemotingWithViewState(t, s, call); len(responses) != 1 || !responses[0].Status {
		t.Fatalf("submission: %#v", responses)
	}
	if minutes == 0 {
		return nil
	}
	h, err := NewRestartingServer(func() (*Server, error) { return s, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	if ran, err := h.RunDueJob(now.Add(time.Duration(minutes+1) * time.Minute)); err != nil || !ran {
		t.Fatalf("due job ran=%t, err=%v", ran, err)
	}
	return h
}

// A job that submits itself again is stored more than once. The places of its
// keys stay the same each time, as in the same chain without a delay.
func TestResubmittedJobKeepsChangedKeys(t *testing.T) {
	host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(apexSource("Resubmit", "class", `public class Resubmit implements Queueable {
		public class Tag {
			public Integer n;
			public Tag(Integer n) { this.n = n; }
			public Integer hashCode() { return n; }
			public Boolean equals(Object o) { return o instanceof Tag && ((Tag) o).n == n; }
		}
		Integer left;
		Integer delay;
		Account a = new Account(Name='A');
		Tag tag = new Tag(1);
		Set<Account> members = new Set<Account>();
		Map<Account,String> records = new Map<Account,String>();
		Map<List<Tag>,String> lists = new Map<List<Tag>,String>();
		public Resubmit() { this(0, 0); }
		public Resubmit(Integer left, Integer delay) {
			this.left = left; this.delay = delay;
			members.add(a); records.put(a, 'r'); lists.put(new List<Tag>{tag}, 'l');
			a.Name = 'B'; tag.n = 2;
		}
		@RemoteAction public static Id submit(Integer left, Integer delay) { return System.enqueueJob(new Resubmit(left, delay), delay); }
		String seen() { return members.contains(a) + ' ' + records.get(a) + ' ' + lists.get(new List<Tag>{tag}); }
		public void execute(QueueableContext c) {
			if (left > 0) { left--; System.enqueueJob(this, delay); return; }
			String changed = seen();
			a.Name = 'A'; tag.n = 1;
			insert new Account(Name='delay ' + delay, Description=changed + ' | ' + seen());
		}
	}`), map[string]string{
		"pages/Remote.page":          `<apex:page controller="Resubmit"></apex:page>`,
		"pages/Remote.page-meta.xml": `<ApexPage><apiVersion>62.0</apiVersion><label>Remote</label></ApexPage>`,
	}))
	configureVisualforceTestPrincipal(t, host.handler)
	runDelayedRemote(t, host, `[{"action":"Resubmit","method":"submit","data":[2,0],"type":"rpc","tid":1}]`, 0)
	h := runDelayedRemote(t, host, `[{"action":"Resubmit","method":"submit","data":[2,1],"type":"rpc","tid":2}]`, 1)
	for hour := range 2 {
		if ran, err := h.RunDueJob(time.Now().Add(time.Duration(hour+1) * time.Hour)); err != nil || !ran {
			t.Fatalf("resubmitted job ran=%t, err=%v", ran, err)
		}
	}
	const seen = "false null l | true r l"
	if got := liveDiskAccounts(host.handler.Org); !equalRows(got, "delay 0:"+seen, "delay 1:"+seen) {
		t.Fatalf("jobs saw %v", got)
	}
}
