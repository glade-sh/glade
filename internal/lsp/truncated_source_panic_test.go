package lsp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/typesys"
)

const truncationSeedApex = `@isTest
public with sharing class Seed extends Base implements Database.Batchable<SObject>, Comparable {
    public static final Integer MAX = 10;
    private Map<String, List<Account>> byName = new Map<String, List<Account>>();
    public String name { get; set { name = value; } }
    public Seed() { this(1); }
    public Seed(Integer n) { super(); }
    @AuraEnabled(cacheable=true)
    public static List<Account> run(String q, Id ownerId) {
        List<Account> out = [SELECT Id, Name, (SELECT Id FROM Contacts) FROM Account WHERE OwnerId = :ownerId AND Name LIKE :q ORDER BY Name LIMIT 10];
        for (Account a : out) { a.Name = a.Name?.toUpperCase() ?? 'x'; }
        try { update out; } catch (DmlException e) { System.debug(e.getMessage()); } finally { }
        switch on out.size() { when 0 { return null; } when else { } }
        Object o = out; if (o instanceof List<Account>) { return (List<Account>)o; }
        List<List<SObject>> found = [FIND 'x*' IN ALL FIELDS RETURNING Account(Id), Contact(Id WHERE LastName = 'y')];
        return new List<Account>{ new Account(Name = 'n') };
    }
    public Integer compareTo(Object other) { return 0; }
    class Inner { Integer x; Inner() { x = 1; } }
    enum Color { RED, GREEN }
    interface Doer { void go(); }
}
trigger SeedTrigger on Account (before insert, after update) { for (Account a : Trigger.new) { a.Name = 'x'; } }
`

// TestTruncatedSourceNeverPanics cuts a realistic class at every byte offset
// and runs the editor requests that an unfinished edit would trigger.
func TestTruncatedSourceNeverPanics(t *testing.T) {
	h := NewHandler(typesys.Index{})
	uri := "file:///project/force-app/main/default/classes/Seed.cls"
	step := 1
	for cut := 0; cut <= len(truncationSeedApex); cut += step {
		text := truncationSeedApex[:cut]
		line := strings.Count(text, "\n")
		col := len(text) - (strings.LastIndex(text, "\n") + 1)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic %v at cut %d (%.60q)", r, cut, text[max(0, cut-60):])
				}
			}()
			tb, _ := json.Marshal(text)
			frames := []string{
				fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":%q,"languageId":"apex","version":%d,"text":%s}}}`, uri, cut+1, tb),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"textDocument/documentSymbol","params":{"textDocument":{"uri":%q}}}`, uri),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"textDocument/completion","params":{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d}}}`, uri, line, col),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"textDocument/hover","params":{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d}}}`, uri, line, max(0, col-1)),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"textDocument/definition","params":{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d}}}`, uri, line, max(0, col-1)),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"textDocument/semanticTokens/full","params":{"textDocument":{"uri":%q}}}`, uri),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":6,"method":"textDocument/prepareRename","params":{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d},"newName":"Z"}}`, uri, line, max(0, col-1)),
				fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":"textDocument/references","params":{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d},"context":{"includeDeclaration":true}}}`, uri, line, max(0, col-1)),
			}
			for _, f := range frames {
				_, _ = h.HandleJSON([]byte(f))
			}
		}()
	}
}

// TestSOSLParseMalformedNeverPanics covers the SOSL parsers directly.
func TestSOSLParseMalformedNeverPanics(t *testing.T) {
	full := `FIND {x*} IN ALL FIELDS RETURNING Account(Id, Name WHERE Name LIKE 'a%' ORDER BY Name LIMIT 5 OFFSET 1), Contact(Id) WITH DIVISION = 'g' WITH SNIPPET (target_length=120) WITH HIGHLIGHT WITH NETWORK = 'n' WITH PRICEBOOKID = '01s000000000000AAA' WITH SPELL_CORRECTION = true USING Listview=Account LIMIT 10 UPDATE TRACKING, VIEWSTAT`
	inputs := []string{"", "\x00", "FIND", "FIND {", "FIND {}", "FIND {x}} ", "FIND :", "FIND :a.b[0].c()", "FIND {x} RETURNING (", "FIND {x} RETURNING Account(Id,", "FIND {x} RETURNING Account(Id WHERE (", "FIND {x} IN", "FIND {x} IN NOPE FIELDS", "FIND {x} LIMIT -1", "FIND {x} LIMIT 99999999999999999999", "FIND {'unterminated"}
	for cut := 0; cut <= len(full); cut++ {
		inputs = append(inputs, full[:cut])
	}
	for _, in := range inputs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic %v on %.120q", r, in)
				}
			}()
			_, _ = sosl.Parse(in)
			_, _ = sosl.ParseInline(in)
			_, _ = sosl.ParseExpandedBinds(in)
		}()
	}
}
