package storage

import (
	"fmt"
	"hash/maphash"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

var verifyRecordsTokens bool

// SetRecordsTokenVerification makes a table compare its rows with those it had
// when it was last asked for the same token, and note a row that changed without
// a write that moves the token. The package tests turn it on and fail at their
// end when something was noted. It looks at tables of up to 256 rows, the larger
// of them at every second, fourth, eighth and so on question.
func SetRecordsTokenVerification(on bool) (restore func()) {
	previous := verifyRecordsTokens
	verifyRecordsTokens = on
	return func() { verifyRecordsTokens = previous }
}

const (
	verifiedRows    = 256
	alwaysCheckRows = 32
)

// seenTables holds a *seenRecords for each *recordsClock that was asked for a
// token while the check is on. It lives beside the clocks, because an org has
// thousands of them and every test clones the org.
var seenTables sync.Map

// seenRecords is what a table held when it was asked for its token.
type seenRecords struct {
	mu      sync.Mutex
	version uint64
	asked   uint64
	rows    uint64
}

func (o ObjectState) verifyRecords(clock *recordsClock) {
	if len(o.Records) > verifiedRows {
		return
	}
	kept, _ := seenTables.LoadOrStore(clock, &seenRecords{})
	s := kept.(*seenRecords)
	s.mu.Lock()
	defer s.mu.Unlock()
	version := clock.version.Load()
	if s.asked == 0 || s.version != version {
		s.version, s.asked, s.rows = version, 1, o.recordsSum()
		return
	}
	s.asked++
	if len(o.Records) > alwaysCheckRows && s.asked&(s.asked-1) != 0 {
		return
	}
	if rows := o.recordsSum(); rows != s.rows {
		s.rows = rows
		noteRecordsTokenFault(o.Definition.APIName)
	}
}

// recordsTokenFaults holds what the check has noted. It does not stop a test: a
// panic hides every fault behind the first one, and a test that expects an error
// can take it for that error.
var recordsTokenFaults struct {
	mu    sync.Mutex
	noted []string
}

// noteRecordsTokenFault notes the table, who asked for the token, and the test
// if the question came from its goroutine.
func noteRecordsTokenFault(object string) {
	var callers [64]uintptr
	frames := runtime.CallersFrames(callers[:runtime.Callers(4, callers[:])])
	var asked []string
	test := ""
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		name := frame.Function[strings.LastIndexByte(frame.Function, '/')+1:]
		if len(asked) < 3 && name != "" {
			asked = append(asked, fmt.Sprintf("%s (%s:%d)", name, filepath.Base(frame.File), frame.Line))
		}
		if at := strings.LastIndex(name, ".Test"); at >= 0 && strings.HasSuffix(frame.File, "_test.go") {
			test = " in " + name[at+1:]
		}
	}
	fault := "a row of " + object + " changed and the token of its table did not move" + test + ", asked by " + strings.Join(asked, ", ")
	recordsTokenFaults.mu.Lock()
	defer recordsTokenFaults.mu.Unlock()
	if !slices.Contains(recordsTokenFaults.noted, fault) {
		recordsTokenFaults.noted = append(recordsTokenFaults.noted, fault)
	}
}

// TakeRecordsTokenFaults returns what the check has noted and forgets it. A test
// package asks once its tests are done.
func TakeRecordsTokenFaults() []string {
	recordsTokenFaults.mu.Lock()
	defer recordsTokenFaults.mu.Unlock()
	noted := recordsTokenFaults.noted
	recordsTokenFaults.noted = nil
	return noted
}

// RecordsTokenFaultsIn runs a function whose faults are the subject of a test and
// returns them. Those noted before stay for the end of the package.
func RecordsTokenFaultsIn(run func()) (noted []string) {
	before := TakeRecordsTokenFaults()
	defer func() {
		// Also when run ends the test.
		recordsTokenFaults.mu.Lock()
		defer recordsTokenFaults.mu.Unlock()
		noted, recordsTokenFaults.noted = recordsTokenFaults.noted, before
	}()
	run()
	return nil
}

var recordsSumSeed = maphash.MakeSeed()

// recordsSum does not depend on the order of the rows and their fields.
func (o ObjectState) recordsSum() uint64 {
	total := uint64(len(o.Records))
	for id, record := range o.Records {
		row := sumText(1, string(id)) + sumText(2, string(record.ID))
		if record.System.IsDeleted {
			row += 3
		}
		for name, value := range record.Fields {
			row += sumValue(sumText(4, name), value)
		}
		for name, null := range record.ExplicitNulls {
			if null {
				row += sumText(5, name)
			}
		}
		total += row * (row | 1)
	}
	return total
}

func sumText(mark uint64, text string) uint64 {
	return (maphash.String(recordsSumSeed, text) + mark) * 0x9E3779B97F4A7C15
}

func sumValue(sum uint64, value Value) uint64 {
	for i, text := range [...]string{string(value.Kind), value.String, value.Decimal, string(value.ID)} {
		sum = sum*31 + sumText(uint64(i), text)
	}
	sum = sum*31 + uint64(value.Integer)
	if value.Boolean {
		sum++
	}
	for _, item := range value.List {
		sum = sumValue(sum*31, item)
	}
	return sum
}
