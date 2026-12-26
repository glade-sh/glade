package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A local variable with the name of a static or a field hides it only inside its
// block: a catch, finally, try, if, switch or loop body, a bare block, the
// variable of a loop, a parameter, the variable of a catch.
//
// NATIVE local variables of a block testdata/conformance/local_name_of_a_catch_body/org.tsv
func TestLocalNameOfACatchBodyRows(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "local_name_of_a_catch_body") })
}

// inBothTiers runs check with bound bodies and with the interpreter alone.
func inBothTiers(t *testing.T, check func(t *testing.T)) {
	for _, bound := range []bool{true, false} {
		t.Run(map[bool]string{true: "bound", false: "interpreter"}[bound], func(t *testing.T) {
			// Parallel API subtests run after check returns.
			t.Cleanup(vm.SetBoundTier(bound))
			check(t)
		})
	}
}

// The bodies of catch and finally again, in tests and in anonymous Apex.
func TestLocalOfCatchBodyEndsWithTheBody(t *testing.T) {
	const class = `public class Scope {
	public static String tag = 'static';
	public static Integer count = 100;
	public static String trail = '';
	public String own = 'field';
	public static void add(String text) { trail += text + ';'; }
	public static void fail() { throw new IllegalArgumentException('a'); }
	public static void read() { try { fail(); } catch (Exception e) { String tag = 'local'; add(tag); } finally { add(tag); } add(tag); }
	public static void afterFailure() { try { try { fail(); } catch (Exception e) { String tag = 'local'; fail(); } finally { add(tag); } } catch (Exception e) { add(tag); } add(tag); }
	public static void afterThrow() { try { try { fail(); } catch (Exception e) { String tag = 'local'; throw e; } finally { add(tag); } } catch (Exception e) { add(tag); } }
	public static void write() { try { fail(); } catch (Exception e) { Integer count = 5; count++; } finally { count++; } add('' + count); }
	public static void inFinally() { try { fail(); } catch (Exception e) { add(tag); } finally { String tag = 'local'; add(tag); } add(tag); }
	public static void inLoop() { for (Integer i = 0; i < 2; i++) { add(tag); try { fail(); } catch (Exception e) { String tag = 'local' + i; continue; } } add(tag); }
	public static void declaredAgain() { try { fail(); } catch (Exception e) { String word = 'local'; } String word = 'second'; add(word); }
	public void field() { try { fail(); } catch (Exception e) { String own = 'local'; } finally { add(own); own = 'finally'; } add(this.own); }
}`
	forms := []struct{ call, want string }{
		{"Scope.read()", "local;static;static;"},
		{"Scope.afterFailure()", "static;static;static;"},
		{"Scope.afterThrow()", "static;static;"},
		{"Scope.write()", "101;"},
		{"Scope.inFinally()", "static;local;static;"},
		{"Scope.inLoop()", "static;static;static;"},
		{"Scope.declaredAgain()", "second;"},
		{"new Scope().field()", "field;finally;"},
	}
	test := "@IsTest private class ScopeTest {\n"
	for i, form := range forms {
		test += "\t@IsTest static void form" + string(rune('A'+i)) + "() { " + form.call + "; System.debug(Scope.trail); }\n"
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for name, source := range map[string]string{"Scope": class, "ScopeTest": test + "}\n"} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			said := map[string]string{}
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(forms) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			runner := requestRunner(t, index, api)
			for i, form := range forms {
				if got := said["form"+string(rune('A'+i))]; got != form.want {
					t.Errorf("%s: got %s, want %s", form.call, got, form.want)
				}
				program, err := vm.CompileAnonymousWithOptions(form.call+"; System.debug(Scope.trail);", vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if got := strings.Join(result.Debug, "\n"); err != nil || got != form.want {
					t.Errorf("anonymous %s: got %s, %v, want %s", form.call, got, err, form.want)
				}
			}
		})
	}
}
