//go:build cgo

package apexast

import (
	"strings"
	"testing"
)

// FuzzParseSource feeds arbitrary bytes through the native tree-sitter parse
// path, the incremental re-parse path, the AST path and the declaration walk.
// Malformed input must yield diagnostics, never a panic or a native memory
// fault. The weekly parser-fuzz workflow runs it under AddressSanitizer.
func FuzzParseSource(f *testing.F) {
	seeds := []string{
		"",
		"public class Account1 { public Integer count; public void run() { count++; } }",
		"trigger AccountTrigger on Account (before insert, after update) { for (Account a : Trigger.new) { a.Name = 'x'; } }",
		"public with sharing class Q { List<Account> a = [SELECT Id, Name FROM Account WHERE Name = :n LIMIT 10]; }",
		"public class S { void f() { List<List<SObject>> r = [FIND 'acme' IN ALL FIELDS RETURNING Account(Id)]; } }",
		"public class U { String s = 'unterminated; }",
		"public class U { String s = '\\",
		"/* unterminated comment public class C {}",
		"public class D { void f() { " + strings.Repeat("if (true) { ", 200) + strings.Repeat("}", 200) + " } }",
		"public class E { Object o = " + strings.Repeat("(", 500) + "1" + strings.Repeat(")", 500) + "; }",
		"public class G<T> { Map<String, List<Set<Integer>>> m; }",
		"public class N { Integer x = 1; \x00\xff\xfe }",
		"@IsTest private class T { @IsTest static void t() { System.assertEquals(1, 1); } }",
		"public enum Color { RED, GREEN } public interface I { void m(); }",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, source string) {
		p := NewParser()
		defer p.Close()

		file := p.ParseSource("fuzz.cls", source)
		_ = file.HasErrors()
		for _, d := range file.Diagnostics {
			_ = FormatDiagnostic(d)
		}
		WalkFile(file, VisitorFunc(func(Declaration) bool { return true }))

		_ = p.ParseSourceAST("fuzz.cls", source)

		// Re-parse the same input incrementally against its own tree, and a
		// truncated variant against that tree, to cover edit handling.
		_, tree := p.ParseSourceIncremental("fuzz.cls", source, nil)
		defer tree.Close()
		_, tree2 := p.ParseSourceIncremental("fuzz.cls", source[:len(source)/2], tree)
		tree2.Close()
	})
}
