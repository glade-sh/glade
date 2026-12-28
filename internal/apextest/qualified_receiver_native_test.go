package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE inherited_receiver/org.tsv:2-33 saved 50.0, 62.0, 67.0, 68.0
// The receiver returns the opposite of System.Test.isRunningTest(), so
// comparing the two answers works inside and outside a test.
func TestInheritedPlatformReceiverNative(t *testing.T) {
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			checkSavedClasses(t, "inherited_receiver", "Rc", 32, 4)
		})
	}
}

// NATIVE qualified_receiver/org.tsv:2-41 saved 50.0, 62.0, 67.0, 68.0
func TestQualifiedVariableReceiverNative(t *testing.T) {
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			checkSavedClasses(t, "qualified_receiver", "Rc", 40, 4)
		})
	}
}

// Keep the inherited receiver for a chained call from instance code.
// A plain field read and a call from static code still use the class.
func TestInheritedChainedCallReceiver(t *testing.T) {
	classes := map[string]string{
		"Settings": `public class Settings {
			public static Map<String,String> data = new Map<String,String>{'k'=>'class'};
		}`,
		"Box": `public class Box {
			public Map<String,String> data = new Map<String,String>{'k'=>'instance'};
		}`,
		"Parent": `public virtual class Parent { public static Box settings = new Box(); }`,
		"Reader": `public class Reader extends Parent {
			public String fromInstance() { return Settings.data.get('k'); }
			public static String fromClass() { return Settings.data.get('k'); }
			public String beforeArgument() { return Settings.data.get(replaceMap()); }
			private String replaceMap() {
				Parent.settings.data = new Map<String,String>{'k'=>'replacement'};
				return 'k';
			}
			public void changeValue() { Settings.data.put('k', 'changed'); }
			public String fromField() {
				Map<String,String> items = Settings.data;
				return items.get('k');
			}
		}`,
		"ReaderTest": `@IsTest private class ReaderTest {
			@IsTest static void checkReceiver() {
				Reader r = new Reader();
				System.assertEquals('class', Reader.fromClass());
				System.assertEquals('class', r.fromField());
				System.assertEquals('instance', r.fromInstance());
			}
			@IsTest static void checkOrder() {
				Reader r = new Reader();
				System.assertEquals('instance', r.beforeArgument());
				System.assertEquals('replacement', r.fromInstance());
			}
			@IsTest static void checkWrite() {
				Reader r = new Reader();
				r.changeValue();
				System.assertEquals('changed', Parent.settings.data.get('k'));
				System.assertEquals('class', Reader.fromClass());
			}
		}`,
	}
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			index := flowRefsIndex(t, "68.0", classes, nil)
			report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
					}
				}
			}
			if got := report.Summary(); got.Total != 3 || got.Passed != 3 {
				t.Fatalf("receiver run: %+v", got)
			}
		})
	}
}
