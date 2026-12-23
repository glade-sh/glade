package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Parameters of Aura, LWC and Visualforce remoting keep transient members, and
// their setters and exception classes read as in v0.4.3. The native rows for
// JSON.deserialize and JSONParser say nothing about these routes.
func TestJSONTransientUIParameters(t *testing.T) {
	const dto = `public class Dto {
    @AuraEnabled public String a;
    @AuraEnabled public transient String b;
    @AuraEnabled public String c { get; set { c = 'v' + value; } }
    @AuraEnabled public String d { get { return d; } set { Dto x = (Dto) JSON.deserialize('{"b":"2","c":"1"}', Dto.class); d = x.b + x.c; } }
}`
	const failure = `public class MyException extends Exception { public Integer code; }`
	const holder = `public class Holder { @AuraEnabled public MyException e; }`
	const controller = `public class Ctl {
    @AuraEnabled @RemoteAction public static String go(Dto d) { return d.a + '|' + d.b + '|' + d.c + '|' + d.d; }
    @AuraEnabled @RemoteAction public static String fail(Holder h) { return String.valueOf(h.e.code); }
    @AuraEnabled public static String text() {
        Dto d = (Dto) JSON.deserialize('{"a":"1","b":"2","c":"3"}', Dto.class);
        Dto p = (Dto) JSON.createParser('{"a":"1","b":"2","c":"3"}').readValueAs(Dto.class);
        return d.a + '|' + d.b + '|' + d.c + '|' + p.a + '|' + p.b + '|' + p.c;
    }
}`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for name, source := range map[string]string{"Dto": dto, "MyException": failure, "Holder": holder, "Ctl": controller} {
				class := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeFile(t, class, source)
				writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			machine, err := NewProjectRuntimeForRequest(index)
			if err != nil {
				t.Fatal(err)
			}
			machine.SetOrg(&org)
			for _, c := range []struct{ method, param, raw, want string }{
				{"go", "d", `{"a":"1","b":"2","c":"3","d":"x"}`, "1|2|vv3|nullv1"},
				{"fail", "h", `{"e":{"code":4}}`, "4"},
				{"text", "", "", "1|null|v3|1|null|v3"},
			} {
				var params map[string]any
				if c.param != "" {
					var value any
					if err := json.Unmarshal([]byte(c.raw), &value); err != nil {
						t.Fatal(err)
					}
					params = map[string]any{c.param: value}
				}
				for route, invoke := range map[string]func(string, string, map[string]any) (vm.UIInvocationResult, error){
					"lwc": machine.InvokeLWCMethod, "aura": machine.InvokeAuraAction,
				} {
					got, err := invoke("Ctl", c.method, params)
					if err != nil || !got.Success || got.ReturnValue != c.want {
						t.Errorf("%s %s = %#v %v %+v, want %s", route, c.method, got.ReturnValue, err, got.Error, c.want)
					}
				}
			}
			value, handled, err := machine.DecodeRemotingArgument("Ctl", "Dto", json.RawMessage(`{"a":"1","b":"2","c":"3"}`))
			if err != nil || !handled || value.Fields["a"].Text != "1" || value.Fields["b"].Text != "2" || value.Fields["c"].Text != "vv3" {
				t.Errorf("remoting Dto = %#v %v %v", value.Fields, handled, err)
			}
			value, handled, err = machine.DecodeRemotingArgument("Ctl", "Holder", json.RawMessage(`{"e":{"code":4}}`))
			if err != nil || !handled || value.Fields["e"].Fields["code"].Int != 4 {
				t.Errorf("remoting Holder = %#v %v %v", value.Fields, handled, err)
			}
		})
	}
}
