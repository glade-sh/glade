package apextest

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/testreport"
)

// A class that starts while other classes keep every worker busy starts with one
// method worker. When the others finish during its first method, the rest of its
// methods have to start beside that method, not after it.
func TestRunningClassTakesWorkersOfFinishedClasses(t *testing.T) {
	previous := runtime.GOMAXPROCS(2)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	writeFile(t, filepath.Join(dir, "ShortTest.cls"), `@IsTest private class ShortTest {
  @IsTest static void a() { System.assert(true); }
}`)
	writeFile(t, filepath.Join(dir, "LongTest.cls"), `@IsTest private class LongTest {
  @IsTest static void a() { System.assert(true); }
  @IsTest static void b() { System.assert(true); }
}`)
	var mu sync.Mutex
	longStarted := 0
	oneLong, bothLong := make(chan struct{}), make(chan struct{})
	wait := func(c chan struct{}, what string) {
		select {
		case <-c:
		case <-time.After(20 * time.Second):
			t.Error("timed out waiting for " + what)
		}
	}
	report := Run(loadTestIndex(t, root), Options{Parallelism: 2, ParallelMethods: true, Progress: func(p TestProgress) {
		if p.Event != "test_start" {
			return
		}
		if p.ClassName == "ShortTest" {
			// The long class is inside its first method when this class ends.
			wait(oneLong, "the first method of LongTest")
			return
		}
		mu.Lock()
		longStarted++
		switch longStarted {
		case 1:
			close(oneLong)
		case 2:
			close(bothLong)
		}
		mu.Unlock()
		wait(bothLong, "the second method of LongTest")
	}})
	passed := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Status == testreport.StatusPass {
				passed++
			}
		}
	}
	if passed != 3 {
		t.Fatalf("%d of 3 tests passed", passed)
	}
}

// A class held up in its setup starts its methods after another class has
// taken the free workers. No more methods may run at a time than the run allows.
func TestLateClassDoesNotExceedTheWorkerLimit(t *testing.T) {
	const parallelism = 4
	previous := runtime.GOMAXPROCS(parallelism)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	for _, class := range []string{"LateTest", "ReadyTest"} {
		body := "@IsTest private class " + class + " {\n"
		for i := range 5 {
			body += fmt.Sprintf("  @IsTest static void m%d() { System.assert(true); }\n", i)
		}
		writeFile(t, filepath.Join(dir, class+".cls"), body+"}")
	}
	var mu sync.Mutex
	running, most, ready, late := 0, 0, 0, 0
	borrowed, lateDone := make(chan struct{}), make(chan struct{})
	wait := func(c chan struct{}, what string) {
		select {
		case <-c:
		case <-time.After(20 * time.Second):
			t.Error("timed out waiting for " + what)
		}
	}
	Run(loadTestIndex(t, root), Options{Parallelism: parallelism, ParallelMethods: true, Progress: func(p TestProgress) {
		isLate := p.ClassName == "LateTest"
		switch p.Event {
		case "setup_start":
			if isLate {
				wait(borrowed, "ReadyTest to take the free workers")
			}
		case "test_start":
			mu.Lock()
			running++
			most = max(most, running)
			if !isLate {
				ready++
				if ready == parallelism-1 {
					close(borrowed)
				}
			}
			mu.Unlock()
			if isLate {
				time.Sleep(20 * time.Millisecond) // Let a surplus worker start beside this one.
			} else {
				wait(lateDone, "the methods of LateTest")
			}
		case "test_done":
			mu.Lock()
			running--
			if isLate {
				late++
				if late == 5 {
					close(lateDone)
				}
			}
			mu.Unlock()
		}
	}})
	if most != parallelism {
		t.Errorf("%d methods ran at a time, want %d", most, parallelism)
	}
}
