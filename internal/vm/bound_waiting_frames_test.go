package vm

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A bound frame that waits for a call has its locals in slots. suspendedScopes
// writes them out first, so whatever looks into the waiting frames asks for
// them there and not in scopeStack.
func TestWaitingFramesAreReadThroughSuspendedScopes(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	// Its length, and a frame that is pushed or popped.
	harmless := regexp.MustCompile(`len\(vm\.scopeStack\)|^\s*vm\.scopeStack = (append\(vm\.scopeStack, |vm\.scopeStack\[:)|^\s*vm\.scopeStack\[(scope|last|lastScope)\] = nil$`)
	found := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if !strings.Contains(line, "vm.scopeStack") {
				continue
			}
			found++
			if rest := harmless.ReplaceAllString(line, ""); strings.Contains(rest, "vm.scopeStack") && line != "	return vm.scopeStack" {
				t.Errorf("%s:%d reads the frames: %s", file, i+1, strings.TrimSpace(line))
			}
		}
	}
	if found < 5 {
		t.Errorf("%d lines with vm.scopeStack, so this test looks in the wrong place", found)
	}
}

// Frames are used again. The names that a block of System.runAs left in one
// say nothing about the next.
func TestBoundFrameStartsWithoutNamesLeftInAnother(t *testing.T) {
	vm := &VM{}
	f := vm.boundFrame(&bunit{}, &Method{}, nil)
	f.left = append(f.left, "left")
	vm.releaseBoundFrame(f)
	if again := vm.boundFrame(&bunit{}, &Method{}, nil); again != f || len(again.left) != 0 {
		t.Errorf("the frame starts with %q", again.left)
	}
}
