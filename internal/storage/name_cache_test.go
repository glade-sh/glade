package storage

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func init() { verifyNameCaches, verifyRecordsTokens = true, true }

// Every stored answer stays readable while the published map is replaced, the
// limit holds, and clearing keeps the answers known from the start.
func TestNameCacheKeepsAnswersThroughPublications(t *testing.T) {
	var cache nameCache[string, int]
	cache.setSeed(map[string]int{"seeded": -1})
	const limit = 1500
	for i := range limit {
		key := strconv.Itoa(i)
		if got, ok := cache.load(key); ok {
			t.Fatalf("%q = %d before it was stored", key, got)
		}
		if !cache.store(key, i, limit) {
			t.Fatalf("%q was refused below the limit", key)
		}
		for j := 0; j <= i; j += 89 {
			if got, ok := cache.load(strconv.Itoa(j)); !ok || got != j {
				t.Fatalf("%d = %d %v after %d stores", j, got, ok, i+1)
			}
		}
	}
	if published := cache.read.Load(); published == nil || len(*published) < limit/2 {
		t.Fatal("repeated lookups did not publish the kept answers")
	}
	if cache.store("over", 1, limit) || !cache.store("0", 0, limit) {
		t.Fatal("the limit refuses new keys only")
	}
	cache.clear()
	if _, ok := cache.load("0"); ok || cache.count != 0 {
		t.Fatalf("cleared cache holds %d answers", cache.count)
	}
	if got, ok := cache.load("seeded"); !ok || got != -1 {
		t.Fatalf("seed after clearing = %d %v", got, ok)
	}
}

func TestNameCacheServesParallelWorkers(t *testing.T) {
	var cache nameCache[string, string]
	var workers sync.WaitGroup
	for worker := range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range 4000 {
				key := strconv.Itoa((i*worker + i) % 600)
				if got, ok := cache.load(key); ok {
					if got != key+"!" {
						t.Errorf("%q = %q", key, got)
						return
					}
				} else if !cache.store(key, key+"!", 500) && i%100 == 0 {
					cache.clear()
				}
			}
		}()
	}
	workers.Wait()
}

func BenchmarkResolveKnownStandardObjectName(b *testing.B) {
	spellings := []string{"Account", "Contact", "Opportunity", "account", "Probe__c", "AccountService", "TestDataFactory", "kit__Probe__c", "String", "List<Probe__c>"}
	for _, name := range KnownStandardObjectNames()[:200] {
		spellings = append(spellings, strings.ToLower(name), name+"Helper")
	}
	verifyNameCaches = false
	defer func() { verifyNameCaches = true }()
	b.RunParallel(func(worker *testing.PB) {
		for i := 0; worker.Next(); i++ {
			ResolveKnownStandardObjectName(spellings[i%len(spellings)])
		}
	})
}
