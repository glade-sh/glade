package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestRuntimeCacheEvictsLeastRecentlyUsedGeneration(t *testing.T) {
	InvalidateRuntimeCaches()
	t.Cleanup(InvalidateRuntimeCaches)
	key := func(i int) runtimeCacheKey { return runtimeCacheKey(fmt.Sprintf("bound-%02d", i)) }
	store := func(k runtimeCacheKey) []runtimeCacheKey {
		runtimeCacheMu.Lock()
		evicted := storeRuntimeCacheEntryLocked(k, runtimeCacheEntry{})
		runtimeCacheMu.Unlock()
		dropEvictedRuntimeCacheCompanions(evicted)
		return evicted
	}
	for i := 0; i < maxRuntimeCacheEntries; i++ {
		if evicted := store(key(i)); len(evicted) != 0 {
			t.Fatalf("store %d evicted %v below the cap", i, evicted)
		}
		semaDiagnosticsCache[key(i)] = nil
		setupCache[string(key(i))+"|setup|x"] = setupCompileCacheEntry{}
		testCache[string(key(i))+"|tests|x"] = testCompileCacheEntry{}
	}
	// A hit on the oldest generation keeps it; the next oldest goes instead.
	touchRuntimeCacheKey(key(0))
	evicted := store(key(maxRuntimeCacheEntries))
	if len(evicted) != 1 || evicted[0] != key(1) {
		t.Fatalf("evicted %v, want [%s]", evicted, key(1))
	}
	if len(runtimeCache) != maxRuntimeCacheEntries {
		t.Fatalf("runtime cache entries = %d, want %d", len(runtimeCache), maxRuntimeCacheEntries)
	}
	if _, ok := runtimeCache[key(0)]; !ok {
		t.Fatal("recently used generation was evicted")
	}
	if _, ok := semaDiagnosticsCache[key(1)]; ok {
		t.Fatal("evicted generation kept its semantic diagnostics")
	}
	if _, ok := setupCache[string(key(1))+"|setup|x"]; ok {
		t.Fatal("evicted generation kept its setup compile cache")
	}
	if _, ok := testCache[string(key(1))+"|tests|x"]; ok {
		t.Fatal("evicted generation kept its test compile cache")
	}
	if _, ok := testCache[string(key(2))+"|tests|x"]; !ok {
		t.Fatal("retained generation lost its test compile cache")
	}
	// Re-storing a cached key never evicts it or grows the cache.
	if evicted := store(key(maxRuntimeCacheEntries)); len(evicted) != 0 {
		t.Fatalf("re-store evicted %v", evicted)
	}
	if len(runtimeCacheUse) != len(runtimeCache) {
		t.Fatalf("use stamps = %d, entries = %d", len(runtimeCacheUse), len(runtimeCache))
	}
}

func TestRegistryDependentRuntimeBoundsTestCompileCaches(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	InvalidateRuntimeCaches()
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"64.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "pages/Child.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, filepath.Join(base, "pages/Parent.page"), `<apex:page><apex:include pageName="Child"/></apex:page>`)
	writeFile(t, filepath.Join(base, "pages/Good.page"), `<apex:page/>`)
	class := filepath.Join(base, "classes/PageCacheTest.cls")
	const generationBudget = maxRuntimeCacheEntries
	const editBudget = generationBudget + 2
	analyses := 0
	hooks := semanticGateHooks{afterAnalysis: func() { analyses++ }}
	for generation := range editBudget {
		writeFile(t, class, fmt.Sprintf(`
            @isTest private class PageCacheTest {
                @testSetup static void setup() { System.assertEquals(1, 1); }
                @isTest static void checkPage() {
                    System.assertEquals('/apex/good', Page.Good.getUrl());
                    System.assertEquals(%[1]d, %[1]d);
                }
            }`, generation))
		run := runCasesContextWithSemanticGateHooks(t.Context(), loadTestIndex(t, root), Options{}, nil, hooks)
		if run.Summary().Passed != 1 {
			t.Fatalf("generation %d: %s", generation, testreportRunDetails(run))
		}

		if analyses > generation+1 {
			t.Fatalf("after %d generations, semantic gate ran %d analyses, budget one per edit", generation+1, analyses)
		}

		semaDiagnosticsCacheMu.RLock()
		diagnostics := len(semaDiagnosticsCache)
		semaDiagnosticsCacheMu.RUnlock()
		if diagnostics > generationBudget {
			t.Fatalf("after %d generations, diagnostics cache holds %d entries, budget %d", generation+1, diagnostics, generationBudget)
		}

		setupCacheMu.RLock()
		setups := len(setupCache)
		setupCacheMu.RUnlock()
		testCacheMu.RLock()
		tests := len(testCache)
		testCacheMu.RUnlock()
		if setups > generationBudget || tests > generationBudget {
			t.Fatalf("after %d generations, setup/test caches hold %d/%d entries, want at most %d each", generation+1, setups, tests, generationBudget)
		}
	}
}
