package vm_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestEventBusPublishScope(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, api := range []string{"62.0", "67.0"} {
		for _, c := range eventBusPublishScopeCases() {
			t.Run(api+"/"+c.name, func(t *testing.T) {
				index := eventBusPublishScopeIndex(t, api, c)
				analysis := sema.Analyze(index)
				if c.rejected != "" {
					if len(analysis.Diagnostics) != 2 {
						t.Fatalf("got %v, want a rejected read and write", analysis.Diagnostics)
					}
					for _, d := range analysis.Diagnostics {
						if d.NativeMessage != c.rejected {
							t.Errorf("got %q, native %q", d.NativeMessage, c.rejected)
						}
					}
					return
				}
				if analysis.HasErrors() {
					t.Fatal(analysis.Diagnostics)
				}
				run := apextest.Run(index, apextest.Options{SelectedClasses: []string{"EventBusScopeTest"}, NoDiskCache: true, Parallelism: 1})
				if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
					for _, suite := range run.Suites {
						for _, test := range suite.Cases {
							t.Logf("%s: %+v", test.Status, test.Problem)
						}
					}
					t.Fatalf("run summary: %+v", got)
				}
			})
		}
	}
}

type eventBusPublishScopeCase struct {
	name    string
	other   string
	trigger string
	body    string
	extra   map[string]string
	// rejected is the native compile error of every use in other.
	rejected string
}

const eventBusTriggerContextCheck = `EventBus.TriggerContext ctx = EventBus.TriggerContext.currentContext();
        System.assertNotEquals(null, ctx);`

const eventBusPlatformPublishCheck = `Database.SaveResult result = EventBus.publish(new Evt__e());
        System.assertEquals(true, result.isSuccess());`

// Both receivers return Database.SaveResult for this overload. Only the
// custom publisher returns null, so the VM must dispatch the same type name
// differently for bare and System-qualified calls in the same method.
const eventBusLexicalPublishChecks = `Database.SaveResult custom = EventBus.publish(new TypedEvt__e());
        System.assertEquals(null, custom);
        Database.SaveResult result = System.EventBus.publish(new Evt__e());
        System.assertEquals(true, result.isSuccess());`

const eventBusLoggerSource = `public virtual class Logger {
    public class EventBus extends LogPublisher {}
    public class Reader {
        public String publish() { return EventBus.publish(new Evt__e()); }
    }
    public static void check() {
        String selected = EventBus.publish(new Evt__e());
        System.assertEquals('logger', selected);
        ` + eventBusLexicalPublishChecks + `
        ` + eventBusTriggerContextCheck + `
    }
}`

// inner_type_scope/org.tsv records unrelated, lexical, inherited and explicit
// System receivers. An inner class can inherit a static method from a top-level
// class. Its distinct result here makes selection observable in both layers.
func eventBusPublishScopeCases() []eventBusPublishScopeCase {
	return []eventBusPublishScopeCase{
		{name: "unrelated", other: `public class Other {
    public static void check() {` + eventBusPlatformPublishCheck + "\n" + eventBusTriggerContextCheck + `}
}`, body: "Other.check();"},
		{name: "trigger", trigger: `trigger OtherTrigger on Account (before insert) {
    ` + eventBusPlatformPublishCheck + "\n" + eventBusTriggerContextCheck + `
    for (Account row : Trigger.new) { row.Description = 'published'; }
}`, body: `Account row = new Account(Name='trigger');
    insert row;
    System.assertEquals('published', [SELECT Description FROM Account WHERE Id = :row.Id].Description);`},
		{name: "inherited", other: `public class Other extends Logger {
    public static void checkChild() {
        String selected = EventBus.publish(new Evt__e());
        System.assertEquals('logger', selected);
        ` + eventBusLexicalPublishChecks + `
        ` + eventBusTriggerContextCheck + `
    }
}`, body: "Other.checkChild();"},
		{name: "own", other: `public class Other {
    public class EventBus extends LocalPublisher {}
    public static void check() {
        String selected = EventBus.publish(new Evt__e());
        System.assertEquals('local', selected);
        ` + eventBusLexicalPublishChecks + `
        ` + eventBusTriggerContextCheck + `
    }
}`, body: "Other.check();"},
		{name: "logger", body: "Logger.check();"},
		{name: "sibling_inner", body: `System.assertEquals('logger', new Logger.Reader().publish());`},
		// A nested EventBus does not reach the static field its superclass
		// declares, to read or to write.
		// NATIVE internal/apextest/testdata/conformance/static_member_subclass_qualifier/org.tsv eventbus_competing_read, eventbus_competing_write saved 50.0,62.0,67.0,68.0
		// NATIVE internal/vm/testdata/conformance/inherited_static_field/org.tsv istest 50.0,57.0,62.0,66.0-68.0
		{name: "static_field", other: `public class Other {
    public class EventBus extends OuterField {}
    public class Caller extends FieldStore {
        public String read() { return EventBus.publish; }
        public void write() { EventBus.publish = 'written'; }
    }
}`, extra: map[string]string{
			"FieldStore.cls": `public virtual class FieldStore { public class EventBus extends InnerField {} }`,
			"InnerField.cls": `public virtual class InnerField { public static String publish = 'inner'; }`,
			"OuterField.cls": `public virtual class OuterField { public static String publish = 'outer'; }`,
		}, rejected: "Variable does not exist: publish"},
		// The enclosing class sees EventBus only beside its nested superclass.
		// The caller's inherited publisher wins in both layers.
		{name: "superclass_sibling", other: `public class Other extends Holder.Base {
    public class Caller extends Store {
        public String read() { return EventBus.publish(new Evt__e()); }
    }
}`, extra: map[string]string{
			"Holder.cls": `public class Holder {
    public virtual class Base {}
    public class EventBus extends SavePublisher {}
}`,
			"SavePublisher.cls": `public virtual class SavePublisher {
    public static Database.SaveResult publish(Evt__e message) { return null; }
}`,
			"Store.cls": `public virtual class Store { public class EventBus extends LogPublisher {} }`,
		}, body: `System.assertEquals('logger', new Other.Caller().read());`},
	}
}

func eventBusPublishScopeIndex(t *testing.T, api string, c eventBusPublishScopeCase) typesys.Index {
	t.Helper()
	p := project.Project{Root: t.TempDir(), SourceAPIVersion: api}
	files := map[string]string{
		"Logger.cls": eventBusLoggerSource,
		"LogPublisher.cls": `public virtual class LogPublisher {
    public static String publish(Evt__e message) { return 'logger'; }
    public static Database.SaveResult publish(TypedEvt__e message) { return null; }
}`,
		"EventBusScopeTest.cls": "@IsTest private class EventBusScopeTest { @IsTest static void run() {" + c.body + "} }",
	}
	if c.other != "" {
		files["Other.cls"] = c.other
	}
	if c.name == "own" {
		files["LocalPublisher.cls"] = `public virtual class LocalPublisher {
    public static String publish(Evt__e message) { return 'local'; }
    public static Database.SaveResult publish(TypedEvt__e message) { return null; }
}`
	}
	for name, source := range c.extra {
		files[name] = source
	}
	if c.trigger != "" {
		files["OtherTrigger.trigger"] = c.trigger
	}
	for name, source := range files {
		path := filepath.Join(p.Root, name)
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		p.ApexFiles = append(p.ApexFiles, path)
	}
	index := typesys.Build(p, schema.Schema{Objects: []schema.Object{
		{Name: "Evt__e", PublishBehavior: "PublishImmediately"},
		{Name: "TypedEvt__e", PublishBehavior: "PublishImmediately"},
	}})
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	return index
}
