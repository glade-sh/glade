package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// sharedCollectionFaults holds what the check of shared collections has noted.
// It does not stop a test: a panic hides every fault behind the first one, and a
// test that expects an error can take it for that error.
var sharedCollectionFaults struct {
	mu    sync.Mutex
	noted []string
}

// noteSharedCollectionFault notes what is wrong, where the change was made, and
// the test if it runs on this goroutine. With GLADE_SHARED=verify, for whole
// suites, it says so on stderr as well.
func noteSharedCollectionFault(what string) {
	var callers [96]uintptr
	frames := runtime.CallersFrames(callers[:runtime.Callers(3, callers[:])])
	var changed []string
	test := ""
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		name := frame.Function[strings.LastIndexByte(frame.Function, '/')+1:]
		if len(changed) < 4 && name != "" {
			changed = append(changed, fmt.Sprintf("%s (%s:%d)", name, filepath.Base(frame.File), frame.Line))
		}
		if at := strings.LastIndex(name, ".Test"); at >= 0 && strings.HasSuffix(frame.File, "_test.go") {
			test = " in " + name[at+1:]
		}
	}
	fault := "shared collection: " + what + test + ", by " + strings.Join(changed, ", ")
	sharedCollectionFaults.mu.Lock()
	defer sharedCollectionFaults.mu.Unlock()
	if slices.Contains(sharedCollectionFaults.noted, fault) {
		return
	}
	sharedCollectionFaults.noted = append(sharedCollectionFaults.noted, fault)
	if os.Getenv("GLADE_SHARED") == "verify" {
		fmt.Fprintln(os.Stderr, fault)
	}
}

// noteFaultOnce notes the first fault about one place. What it says of the values
// has their numbers in it, which are others each time.
func noteFaultOnce(place, said string) {
	sharedCollectionFaults.mu.Lock()
	defer sharedCollectionFaults.mu.Unlock()
	if !slices.ContainsFunc(sharedCollectionFaults.noted, func(noted string) bool { return strings.HasPrefix(noted, place+" was ") }) {
		sharedCollectionFaults.noted = append(sharedCollectionFaults.noted, place+said)
	}
}

// TakeSharedCollectionFaults returns what the check has noted and forgets it. A
// test package asks once its tests are done, and fails if there is something.
func TakeSharedCollectionFaults() []string {
	sharedCollectionFaults.mu.Lock()
	defer sharedCollectionFaults.mu.Unlock()
	noted := sharedCollectionFaults.noted
	sharedCollectionFaults.noted = nil
	return noted
}

// SharedCollectionFaultsIn runs a function whose faults are the subject of a test
// and returns them. Those noted before stay for the end of the package.
func SharedCollectionFaultsIn(run func()) []string {
	before := TakeSharedCollectionFaults()
	run()
	sharedCollectionFaults.mu.Lock()
	defer sharedCollectionFaults.mu.Unlock()
	noted := sharedCollectionFaults.noted
	sharedCollectionFaults.noted = before
	return noted
}
