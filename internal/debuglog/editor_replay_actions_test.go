package debuglog

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorAnalysisPublishesSelectedRowReplay(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"67.0 APEX_CODE,FINEST;SYSTEM,FINEST",
		"00:00:00.001 (1)|METHOD_ENTRY|[EXTERNAL]|ns.TestProcessor.run()",
		"00:00:00.002 (2)|STATEMENT_EXECUTE|[3]",
		"00:00:00.003 (3)|SYSTEM_METHOD_ENTRY|[3]|System.debug(ANY)",
		"00:00:00.004 (4)|USER_DEBUG|[3]|DEBUG|start work",
		"00:00:00.005 (5)|SYSTEM_METHOD_EXIT|[3]|System.debug(ANY)",
		"00:00:00.006 (6)|METHOD_EXIT|[EXTERNAL]|ns.TestProcessor.run()",
		"00:00:00.007 (7)|EXCEPTION_THROWN|[11]|System.AuraHandledException: Nope",
		"Class.ns.TestProcessor.fail: line 11, column 1",
		"00:00:00.008 (8)|FATAL_ERROR|System.AuraHandledException: Nope",
		"Class.ns.TestProcessor.fail: line 11, column 1",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	want := map[int]bool{0: true, 1: true, 3: true, 6: true, 7: true}
	for _, action := range analysis.ReplayFrames {
		if !action.CanReplay {
			continue
		}
		i := action.EntryIndex
		if !want[i] {
			t.Errorf("unexpected or duplicate replay action for entry %d", i)
			continue
		}
		delete(want, i)
		if i != 0 && action.Range != analysis.Entries[i].Range {
			t.Errorf("replay range for %s = %+v, want %+v", log.Entries[i].Kind, action.Range, analysis.Entries[i].Range)
		}
	}
	for i := range want {
		t.Errorf("missing replay action for %s at entry %d", log.Entries[i].Kind, i)
	}
}
