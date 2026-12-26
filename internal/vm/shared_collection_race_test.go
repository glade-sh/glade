package vm

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The check of a changed collection walks the caches of its test, and some of them
// are shared by the tests of a run. Another test puts a describe into one at the
// same time. The race detector runs over this one.
func TestTheCheckOfCachesReadsAShareUnderItsLock(t *testing.T) {
	defer SetSharedCollectionVerification(true)()
	defer SetKeptDescribeVerification(false)()
	start := describeRunTemplate(t)
	asks, changes := start(), start()
	describe := func(machine *VM, field string) {
		if _, _, _, _, err := machine.callSObjectFieldDescribe(machine.sObjectFieldToken("Widget__c", field), nil, &Result{}, false); err != nil {
			t.Error(err)
		}
	}
	describe(changes, "Status__c")
	var done atomic.Bool
	var group sync.WaitGroup
	faults := SharedCollectionFaultsIn(func() {
		group.Add(2)
		go func() {
			defer group.Done()
			defer done.Store(true)
			for api := 50; api <= 67; api++ {
				asks.currentMethod.APIVersion, asks.typeContextNow = strconv.Itoa(api)+".0", nil
				asks.dropKeptDescribes()
				for _, field := range []string{"Status__c", "Owner__c", "Id", "CreatedById", "Name"} {
					describe(asks, field)
				}
			}
		}()
		go func() {
			defer group.Done()
			for pass := 0; pass < 50 || !done.Load(); pass++ {
				list := List(String("a"))
				changes.adoptCollection(&list)
				changes.verifyNotCached(&list)
			}
		}()
		group.Wait()
	})
	if len(faults) != 0 {
		t.Errorf("noted %q", faults)
	}
}

// It still finds a collection that a share holds, also when another test has the
// lock for a moment.
func TestTheCheckOfCachesFindsWhatAShareHolds(t *testing.T) {
	machine := New(nil)
	list := List(String("a"))
	machine.adoptCollection(&list)
	share := newDescribeShareCache("stamped")
	share.globalMaps = map[string]Value{"kept": list}
	machine.describeShare = share
	for _, busy := range []bool{false, true} {
		faults := SharedCollectionFaultsIn(func() {
			if busy {
				share.mu.Lock()
				go func() {
					time.Sleep(time.Millisecond)
					share.mu.Unlock()
				}()
			}
			machine.verifyNotCached(&list)
		})
		if len(faults) != 1 {
			t.Errorf("busy %t: noted %q", busy, faults)
		}
	}
}
