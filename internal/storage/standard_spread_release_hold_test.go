package storage

import (
	"sync"
	"testing"
	"time"
)

// A held builder sees no periodic release however many templates it builds,
// builds the same org, and lazy growth releases again once the hold ends.
func TestHoldPeriodicStandardCatalogReleaseSkipsPeriodicRelease(t *testing.T) {
	resetSpreadMemos(t)
	end := HoldPeriodicStandardCatalogRelease()
	t.Cleanup(end)
	held := sourceSpreadLazyOrg([]string{"Communities"})
	releases := StandardCatalogReleaseCount()
	installed := 0
	for _, name := range KnownStandardObjectNames() {
		if _, ok := installSpreadObject(&held, name); ok {
			installed++
		}
	}
	if installed <= 2*spreadTemplateReleaseEvery {
		t.Fatalf("only %d installs; the periodic release is not exercised", installed)
	}
	if got := StandardCatalogReleaseCount(); got != releases {
		t.Fatalf("%d periodic releases during a held build, want none", got-releases)
	}
	// An explicit release is not held.
	ReleaseStandardCatalogCaches()
	if got := StandardCatalogReleaseCount(); got != releases+1 {
		t.Fatalf("explicit release during a hold counted %d releases, want 1", got-releases)
	}
	end()
	end() // ending twice must not release another builder's hold
	periodicCatalogRelease.mu.Lock()
	holds := periodicCatalogRelease.holds
	periodicCatalogRelease.mu.Unlock()
	if holds != 0 {
		t.Fatalf("holds after end = %d, want 0", holds)
	}
	if got := StandardCatalogReleaseCount(); got != releases+1 {
		t.Fatalf("ending the hold after an explicit release counted %d releases, want 1", got-releases)
	}
	MaterializeStandardObjectSpread(&held)
	compareCompleteOrgs(t, sourceSpreadEagerOrg([]string{"Communities"}), held)

	// Without a hold the periodic release is back.
	spreadTemplates.Clear()
	spreadTemplateGroups.Clear()
	spreadTemplateLiveFields.Store(0)
	lazy := sourceSpreadLazyOrg([]string{"Communities"})
	releases = StandardCatalogReleaseCount()
	for _, name := range KnownStandardObjectNames() {
		installSpreadObject(&lazy, name)
	}
	if StandardCatalogReleaseCount() == releases {
		t.Fatal("no periodic release after the hold ended")
	}
}

func TestOverlappingCatalogHoldsDrainSkippedRelease(t *testing.T) {
	resetSpreadMemos(t)
	endFirst := HoldPeriodicStandardCatalogRelease()
	t.Cleanup(endFirst)
	endLast := HoldPeriodicStandardCatalogRelease()
	t.Cleanup(endLast)
	endFirst()
	endFirst() // Ending one hold twice leaves the other hold in place.
	ReleaseStandardCatalogCaches()
	before := StandardCatalogReleaseCount()

	// A separate lazy org builds templates after the first builder releases.
	lazy := NewOrgState()
	lazy.OrgID = DefaultOrgID
	lazy.EnableStandardSpreadSource()
	for _, name := range KnownStandardObjectNames() {
		installSpreadObject(&lazy, name)
	}
	retained := StandardCatalogDecodedObjectCount()
	if retained <= spreadTemplateReleaseEvery {
		t.Fatalf("only %d decoded objects during hold; the bound is not exercised", retained)
	}
	if got := StandardCatalogReleaseCount(); got != before {
		t.Fatalf("%d periodic releases during the last hold, want none", got-before)
	}
	endLast()
	if got := StandardCatalogDecodedObjectCount(); got > spreadTemplateReleaseEvery {
		t.Fatalf("after final hold retained %d decoded objects, want at most %d", got, spreadTemplateReleaseEvery)
	}
	if got := StandardCatalogReleaseCount() - before; got != 1 {
		t.Fatalf("%d deferred releases after final hold, want 1", got)
	}
	t.Logf("decoded objects before and after final hold: %d and %d", retained, StandardCatalogDecodedObjectCount())
}

func TestCatalogHoldWaitsForInFlightPeriodicRelease(t *testing.T) {
	resetSpreadMemos(t)
	const object = "ApptBookingUrlConfig"
	if _, ok := standardObjectCatalogEntryForName(object); !ok || StandardCatalogDecodedObjectCount() != 1 {
		t.Fatalf("expected one decoded catalog entry for %s", object)
	}
	raw, found, err := standardDescribeCatalogV2RawProductionCache.rawEntryForName(object)
	if err != nil || !found {
		t.Fatalf("find raw %s entry: found = %t, err = %v", object, found, err)
	}

	// Pause the periodic release between clearing the decoded and raw caches.
	raw.mu.Lock()
	releaseDone := make(chan struct{})
	go func() {
		releaseCatalogPeriodically()
		close(releaseDone)
	}()
	unlock := sync.OnceFunc(raw.mu.Unlock)
	defer func() {
		unlock()
		<-releaseDone
	}()
	for deadline := time.Now().Add(5 * time.Second); StandardCatalogDecodedObjectCount() != 0; {
		if time.Now().After(deadline) {
			t.Fatal("periodic release did not reach the raw cache")
		}
		time.Sleep(time.Millisecond)
	}

	before := StandardCatalogReleaseCount()
	holdStarted := make(chan struct{})
	holdAcquired := make(chan uint64, 1)
	go func() {
		close(holdStarted)
		end := HoldPeriodicStandardCatalogRelease()
		releases := StandardCatalogReleaseCount()
		end()
		holdAcquired <- releases
	}()
	<-holdStarted
	select {
	case <-holdAcquired:
		t.Fatal("hold acquired while a periodic release was still clearing the caches")
	case <-time.After(100 * time.Millisecond):
	}
	unlock()
	if got := <-holdAcquired; got != before+1 {
		t.Fatalf("hold acquired after %d periodic releases, want 1", got-before)
	}
}
