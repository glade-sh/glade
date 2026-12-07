package gladecli

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

func TestParseDevLWCOptionsFlags(t *testing.T) {
	opts, err := parseDevLWCOptions([]string{
		"--port", "9000", "--project", "proj", "--db", "x.sqlite", "--ready-file", "ready", "--open",
		"--context", "ctx", "--context-file", "ctx.json", "--target", "lightning__RecordPage",
		"--component", "c-cmp", "--object", "Account", "--record", "001000000000000AAA",
		"--page", "Home", "--tab", "Details", "--action", "New", "--app", "Sales",
		"--form-factor", "Large", "--flow", "My_Flow", "--flow-input", " a = b=c ", "--state", "k=v",
		"--allow-public-demo", "--quiet",
	})
	if err != nil {
		t.Fatal(err)
	}
	if opts.addr != "127.0.0.1:9000" || opts.root != "proj" || opts.dbPath != "x.sqlite" || opts.readyFile != "ready" ||
		!opts.open || opts.contextName != "ctx" || opts.contextFile != "ctx.json" || !opts.publicDemo {
		t.Fatalf("opts = %+v", opts)
	}
	e := opts.explicit
	p := e.preset
	if p.Target != "lightning__RecordPage" || p.Component != "c-cmp" || p.ObjectAPIName != "Account" || p.RecordID != "001000000000000AAA" ||
		p.Page != "Home" || p.Tab != "Details" || p.Action != "New" || p.App != "Sales" || p.FormFactor != "Large" || p.Flow.APIName != "My_Flow" {
		t.Fatalf("preset = %+v", p)
	}
	if !reflect.DeepEqual(p.Flow.InputVariables, map[string]any{"a": " b=c "}) || !reflect.DeepEqual(p.State, map[string]string{"k": "v"}) {
		t.Fatalf("flow input = %v state = %v", p.Flow.InputVariables, p.State)
	}
	for name, set := range map[string]bool{"target": e.targetSet, "component": e.componentSet, "object": e.objectSet, "record": e.recordSet,
		"page": e.pageSet, "tab": e.tabSet, "action": e.actionSet, "app": e.appSet, "formFactor": e.formFactorSet,
		"state": e.stateSet, "flow": e.flowSet, "flowInput": e.flowInputSet} {
		if !set {
			t.Errorf("%s not marked as set", name)
		}
	}
}

func TestParseDevLWCOptionsDefaultsAndAddr(t *testing.T) {
	opts, err := parseDevLWCOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.addr != "127.0.0.1:8080" || opts.root != "." {
		t.Fatalf("defaults = %+v", opts)
	}
	opts, err = parseDevLWCOptions([]string{"--addr", "0.0.0.0:1", "--progress", "--progress-json", "--no-progress"})
	if err != nil || opts.addr != "0.0.0.0:1" {
		t.Fatalf("addr opts = %+v, %v", opts, err)
	}
}

func TestParseDevLWCOptionsErrors(t *testing.T) {
	valueFlags := []string{"--port", "--addr", "--project", "--db", "--ready-file", "--context", "--context-file", "--target",
		"--component", "--object", "--record", "--page", "--tab", "--action", "--app", "--form-factor", "--flow", "--flow-input", "--state"}
	for _, flag := range valueFlags {
		if _, err := parseDevLWCOptions([]string{flag}); err == nil {
			t.Errorf("%s without value must fail", flag)
		}
		if _, err := parseDevLWCOptions([]string{flag, "--open"}); err == nil {
			t.Errorf("%s followed by another flag must fail", flag)
		}
	}
	for _, flag := range []string{"--flow-input", "--state"} {
		for _, bad := range []string{"novalue", "=x", "  =x"} {
			if _, err := parseDevLWCOptions([]string{flag, bad}); err == nil || err.Error() != flag+" requires key=value" {
				t.Errorf("%s %q: err = %v", flag, bad, err)
			}
		}
	}
	for _, help := range []string{"help", "-h", "--help"} {
		if _, err := parseDevLWCOptions([]string{help}); !errors.Is(err, errDevLWCHelp) {
			t.Errorf("%s: err = %v", help, err)
		}
	}
	if _, err := parseDevLWCOptions([]string{"--bogus"}); err == nil || err.Error() != `unknown flag "--bogus"` {
		t.Errorf("unknown flag err = %v", err)
	}
}

func TestParseDebugEditorArgs(t *testing.T) {
	log, jsonOut, conf, maxC, root, err := parseDebugEditorArgs([]string{"--log", "a.log"}, io.Discard)
	if err != nil || log != "a.log" || jsonOut || conf != 0.35 || maxC != 5 || root != "" {
		t.Fatalf("defaults: %q %v %v %d %q %v", log, jsonOut, conf, maxC, root, err)
	}
	log, jsonOut, conf, maxC, root, err = parseDebugEditorArgs([]string{"--json", "--project", "p", "--min-confidence", " 0.9 ", "--max-candidates", "12", "--log", "b.log"}, io.Discard)
	if err != nil || log != "b.log" || !jsonOut || conf != 0.9 || maxC != 12 || root != "p" {
		t.Fatalf("all flags: %q %v %v %d %q %v", log, jsonOut, conf, maxC, root, err)
	}
	bad := map[string][]string{
		"--log requires a path":                       {"--log"},
		"--project requires a value":                  {"--log", "a", "--project"},
		"--min-confidence requires a value":           {"--log", "a", "--min-confidence"},
		"--min-confidence must be a number":           {"--log", "a", "--min-confidence", "x"},
		"--max-candidates requires a value":           {"--log", "a", "--max-candidates"},
		"--max-candidates must be a positive integer": {"--log", "a", "--max-candidates", "0"},
		`unknown flag "--nope"`:                       {"--log", "a", "--nope"},
		"--log is required":                           {"--json"},
	}
	for want, args := range bad {
		if _, _, _, _, _, err := parseDebugEditorArgs(args, io.Discard); err == nil || err.Error() != want {
			t.Errorf("%v: err = %v, want %q", args, err, want)
		}
	}
	if _, _, _, _, _, err := parseDebugEditorArgs([]string{"--log", "a", "--max-candidates", "x"}, io.Discard); err == nil {
		t.Error("non-numeric max-candidates must fail")
	}
}

func TestParseDebugReplayArgsErrors(t *testing.T) {
	log, _, conf, root, idx, err := parseDebugReplayArgs([]string{"--log", "a.log"}, io.Discard)
	if err != nil || log != "a.log" || conf != 0.50 || root != "." || idx != -1 {
		t.Fatalf("defaults: %q %v %q %d %v", log, conf, root, idx, err)
	}
	for _, args := range [][]string{{"--log"}, {"--log", "a", "--project"}, {"--log", "a", "--min-confidence"}, {"--log", "a", "--min-confidence", "z"}, {"--json"}, {"--log", "a", "--zzz"}} {
		if _, _, _, _, _, err := parseDebugReplayArgs(args, io.Discard); err == nil {
			t.Errorf("%v must fail", args)
		}
	}
}
