package vm

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// generatedDescribeTest is a test of a run and its twin, which shares nothing
// and builds every describe itself. Both do the same.
type generatedDescribeTest struct {
	shared, alone *VM
	blocks        [][2]func()
	users         [][2]Value
	saved         [2]storage.OrgState
	hasSaved      bool
	log           []string
	described     int
	rights        map[[3]bool]int
	refs          [2]map[string][]uint64 // see keeps
}

func newGeneratedDescribeTest(start func() *VM) *generatedDescribeTest {
	return &generatedDescribeTest{shared: start(), alone: withoutShare(start()), rights: map[[3]bool]int{}}
}

func (g *generatedDescribeTest) both(what string, do func(*VM)) {
	g.log = append(g.log, what)
	do(g.shared)
	do(g.alone)
}

func generatedDescribe(machine *VM, object, field string) Value {
	describe, _, _, _, err := machine.callSObjectFieldDescribe(machine.sObjectFieldToken(object, field), nil, &Result{}, false)
	if err != nil {
		return String(err.Error())
	}
	return describe
}

// keeps reports for every value a describe holds, and for every entry of its
// lists, whether it is the one the last describe of the field held. Apex sees
// that by ===, and the heap by what it counts twice.
func (g *generatedDescribeTest) keeps(machine int, field string, describe Value) []bool {
	var refs []uint64
	for _, name := range slices.Sorted(maps.Keys(describe.Fields)) {
		refs = append(refs, describe.Fields[name].Ref)
		for _, item := range describe.Fields[name].Coll.GetList() {
			refs = append(refs, item.Ref)
		}
	}
	before := g.refs[machine][field]
	if g.refs[machine] == nil {
		g.refs[machine] = make(map[string][]uint64)
	}
	g.refs[machine][field] = refs
	kept := make([]bool, len(refs))
	for i, ref := range refs {
		kept[i] = i < len(before) && before[i] == ref
	}
	return kept
}

var (
	generatedProfiles = []string{"00e000000000001AAA", "00e000000000002AAA"}
	generatedSets     = []string{"0PS000000000001AAA", "0PS000000000002AAA"}
	generatedUsers    = []string{keptUser, keptOther}
	generatedFields   = []string{"Status__c", "Owner__c", "Name", "Id", "CreatedDate", "OwnerId"}
	generatedObjects  = []string{"Widget__c", "Account"}
)

// generatedRow is the Id of the one row a set or profile can have for an object
// or a field. With two of them chance would decide which one counts.
func generatedRow(prefix, parent, name string) string {
	if prefix == "01k" && parent == generatedProfiles[0] && name == "Status__c" {
		return "01k000000000001AAA" // describeRunTemplate has it from the start.
	}
	return fmt.Sprintf("%s%s%s%010dAAA", prefix, parent[2:3], parent[14:15], slices.Index(append(slices.Clone(generatedFields), generatedObjects...), name))
}

// step describes a field or changes something that decides what a describe says:
// grants, permission sets and groups, the user, the runAs block, a collection of
// a describe, or the org as a whole. It returns what differs from the twin.
func (g *generatedDescribeTest) step(r *rand.Rand) string {
	pick := func(from ...[]string) string {
		var all []string
		for _, some := range from {
			all = append(all, some...)
		}
		return all[r.IntN(len(all))]
	}
	flag := func() storage.Value { return storage.BooleanValue(r.IntN(2) == 0) }
	switch step := r.IntN(21); {
	case step < 9:
		object, field := "Widget__c", pick(generatedFields)
		if r.IntN(6) == 0 {
			object, field = "Account", "Id"
		}
		got, want := generatedDescribe(g.shared, object, field), generatedDescribe(g.alone, object, field)
		g.described++
		g.rights[describeRights(want)]++
		if kept, alone := g.keeps(0, object+"."+field, got), g.keeps(1, object+"."+field, want); !slices.Equal(kept, alone) {
			return fmt.Sprintf("%s.%s keeps the values of the describe before: %v, the twin %v, after\n%s", object, field, kept, alone, strings.Join(g.log, "\n"))
		}
		if !sameDescribeValue(got, want) {
			return fmt.Sprintf("%s.%s has the rights %v, the twin %v, text %q and %q, after\n%s", object, field, describeRights(got), describeRights(want), got.Text, want.Text, strings.Join(g.log, "\n"))
		}
	case step < 11:
		parent, name, read, edit := pick(generatedProfiles, generatedSets), pick(generatedFields), flag(), flag()
		row := generatedRow("01k", parent, name)
		g.both(fmt.Sprintf("field grant %s on %s to %s: %v %v", row, name, parent, read.Boolean, edit.Boolean), func(machine *VM) {
			describeTestPut(machine, "FieldPermissions", row, map[string]storage.Value{"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue("Widget__c"), "Field": storage.StringValue("Widget__c." + name), "PermissionsRead": read, "PermissionsEdit": edit})
		})
	case step < 13:
		parent, object, read, create, edit := pick(generatedProfiles, generatedSets), pick(generatedObjects), flag(), flag(), flag()
		row := generatedRow("110", parent, object)
		g.both(fmt.Sprintf("object grant %s on %s to %s: %v %v %v", row, object, parent, read.Boolean, create.Boolean, edit.Boolean), func(machine *VM) {
			describeTestPut(machine, "ObjectPermissions", row, map[string]storage.Value{"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue(object), "PermissionsRead": read, "PermissionsCreate": create, "PermissionsEdit": edit})
		})
	case step == 13:
		user, set, row := pick(generatedUsers), pick(generatedSets), fmt.Sprintf("0Pa00000000010%dAAA", r.IntN(3))
		g.both("assign "+set+" to "+user, func(machine *VM) {
			describeTestPut(machine, "PermissionSetAssignment", row, keptAssignment(user, set, ""))
		})
	case step == 14:
		user, group := pick(generatedUsers), "0PG000000000001AAA"
		g.both("assign a group to "+user, func(machine *VM) {
			describeTestPut(machine, "PermissionSetGroup", group, map[string]storage.Value{"DeveloperName": storage.StringValue("Group")})
			describeTestPut(machine, "PermissionSetGroupComponent", "0PL000000000001AAA", map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(storage.ID(group)), "PermissionSetId": storage.IDValue(storage.ID(generatedSets[1]))})
			describeTestPut(machine, "PermissionSetAssignment", "0Pa000000000201AAA", map[string]storage.Value{"AssigneeId": storage.IDValue(storage.ID(user)), "PermissionSetGroupId": storage.IDValue(storage.ID(group))})
		})
	case step == 15:
		user, profile, marketing := pick(generatedUsers), pick(generatedProfiles), flag()
		inRow, inObject := r.IntN(2) == 0, r.IntN(2) == 0
		g.both(fmt.Sprintf("user %s gets profile %s, flag %v, row %v, object %v", user, profile, marketing.Boolean, inRow, inObject), func(machine *VM) {
			if inRow {
				describeTestPut(machine, "User", user, map[string]storage.Value{"Username": storage.StringValue(user), "ProfileId": storage.IDValue(storage.ID(profile)), "LocaleSidKey": storage.StringValue("en_US"), "UserPermissionsMarketingUser": marketing})
			}
			if current := machine.testContext.CurrentUser; inObject && stringField(current, "Id") == user {
				current.Fields["ProfileId"], current.Fields["UserPermissionsMarketingUser"] = String(profile), Bool(marketing.Boolean)
			}
		})
	case step == 16 && len(g.blocks) < 3:
		user, profile := pick(generatedUsers), pick(generatedProfiles)
		g.log = append(g.log, "runAs "+user+" "+profile)
		var ends [2]func()
		var before [2]Value
		for k, machine := range []*VM{g.shared, g.alone} {
			before[k] = machine.testContext.CurrentUser
			ends[k] = machine.beginRunAsDescribeFrame()
			machine.testContext.RunAsDepth++
			next := Object("User")
			next.Fields["Id"], next.Fields["ProfileId"] = String(user), String(profile)
			machine.testContext.CurrentUser = next
		}
		g.blocks, g.users = append(g.blocks, ends), append(g.users, before)
	case step == 17 && len(g.blocks) > 0:
		g.log = append(g.log, "end of runAs")
		last := len(g.blocks) - 1
		for k, machine := range []*VM{g.shared, g.alone} {
			machine.testContext.RunAsDepth--
			g.blocks[last][k]()
			machine.testContext.CurrentUser = g.users[last][k]
		}
		g.blocks, g.users = g.blocks[:last], g.users[:last]
	case step == 18:
		g.both("later describes read the grants", func(machine *VM) { machine.expirePermissionDescribes() })
	case step == 19 && !g.hasSaved:
		g.log = append(g.log, "savepoint")
		g.saved, g.hasSaved = [2]storage.OrgState{g.shared.Org.CloneRollbackSnapshot(), g.alone.Org.CloneRollbackSnapshot()}, true
	case step == 19:
		g.log = append(g.log, "rollback")
		g.shared.Org.Replace(g.saved[0])
		g.alone.Org.Replace(g.saved[1])
		g.hasSaved = false
		withoutShare(g.alone)
	case step == 20:
		field, collection := "Status__c", "picklistValues"
		if r.IntN(2) == 0 {
			field, collection = "Owner__c", "referenceTo"
		}
		g.both("change "+collection+" of "+field, func(machine *VM) {
			if list := generatedDescribe(machine, "Widget__c", field).Fields[collection].Coll.GetList(); len(list) > 0 {
				list[0] = Null
			}
		})
	}
	return ""
}

func generatedDescribesReach(t *testing.T, tests []*generatedDescribeTest, built uint64) {
	t.Helper()
	described, rights := 0, map[[3]bool]int{}
	for _, g := range tests {
		described += g.described
		for right, n := range g.rights {
			rights[right] += n
		}
	}
	// The twins alone would build as much as the tests that share.
	t.Logf("%d describes by each, %d built, rights %v", described, built, rights)
	if len(rights) < 4 {
		t.Errorf("only %d kinds of rights", len(rights))
	}
}

// Tests of a run take turns, and between any two describes a test changes
// something. Every describe equals the one its twin builds, and holds the entries
// of the describe before it only where the twin's does.
func TestGeneratedChangesDoNotReachOtherTests(t *testing.T) {
	defer SetKeptDescribeVerification(false)()
	defer withoutPermissionSourceChecks()()
	before := fieldDescribeBuilds.Load()
	var all []*generatedDescribeTest
	for seed := range uint64(60) {
		r := rand.New(rand.NewPCG(seed, 52))
		start := describeRunTemplate(t)
		tests := make([]*generatedDescribeTest, 4)
		for i := range tests {
			tests[i] = newGeneratedDescribeTest(start)
		}
		for range 200 {
			i := r.IntN(len(tests))
			if differs := tests[i].step(r); differs != "" {
				t.Fatalf("seed %d, test %d: %s", seed, i, differs)
			}
		}
		all = append(all, tests...)
	}
	generatedDescribesReach(t, all, fieldDescribeBuilds.Load()-before)
}

// The same with eight tests that run at the same time.
func TestGeneratedChangesOfTestsAtTheSameTime(t *testing.T) {
	defer SetKeptDescribeVerification(false)()
	defer withoutPermissionSourceChecks()()
	before := fieldDescribeBuilds.Load()
	var all []*generatedDescribeTest
	for seed := range uint64(12) {
		start := describeRunTemplate(t)
		tests := make([]*generatedDescribeTest, 8)
		for i := range tests {
			tests[i] = newGeneratedDescribeTest(start)
		}
		var group sync.WaitGroup
		for i, g := range tests {
			group.Add(1)
			go func() {
				defer group.Done()
				r := rand.New(rand.NewPCG(seed, uint64(i)))
				for range 200 {
					if differs := g.step(r); differs != "" {
						t.Errorf("seed %d, test %d: %s", seed, i, differs)
						return
					}
				}
			}()
		}
		group.Wait()
		all = append(all, tests...)
	}
	generatedDescribesReach(t, all, fieldDescribeBuilds.Load()-before)
}
