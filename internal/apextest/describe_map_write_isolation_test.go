package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise private-holder and per-call lifetime controls through real project
// discovery, compilation, test invocation and worker schema caches at both APIs.
// Native read controls are in ../vm/testdata/describe_read_workload/org.tsv;
// local writes remain the explicit carry in that fixture's ORG-RUN.txt.
// Each API and namespace route is its own top-level test: together they ran
// 380-590 s in one CI shard, more than the shard median, so the scheduler
// could not balance them as one test.
func TestDescribeMapWriteIsolationProjectRoutes(t *testing.T) {
	describeMapWriteIsolation(t, "62.0", "")
}

func TestDescribeMapWriteIsolationProjectRoutesNamespaced62(t *testing.T) {
	describeMapWriteIsolation(t, "62.0", "zzns")
}

func TestDescribeMapWriteIsolationProjectRoutes67(t *testing.T) {
	describeMapWriteIsolation(t, "67.0", "")
}

func TestDescribeMapWriteIsolationProjectRoutesNamespaced67(t *testing.T) {
	describeMapWriteIsolation(t, "67.0", "zzns")
}

func describeMapWriteIsolation(t *testing.T, api, namespace string) {
	t.Run(api+"/"+namespace, func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q,"namespace":%q}`, api, namespace))
		var methods strings.Builder
		id := 0
		for _, route := range []string{"getAppDescribe('app')", "getModuleDescribe('module')"} {
			for _, mutation := range []string{"remove('Account')", "clear()", "removeAll(new Set<String>{'Account'})", "retainAll(new Set<String>{'Contact'})"} {
				fmt.Fprintf(&methods, `@IsTest static void path%d() {
Map<String,Schema.SObjectType> holder = Schema.%s;
Map<String,Schema.SObjectType> sibling = Schema.%s;
Integer sizeBefore = sibling.size();
Set<String> keys = holder.keySet(); keys.%s;
System.assert(!holder.containsKey('Account'));
System.assertEquals(sizeBefore, sibling.size(), 'sibling changed through keySet');
System.assert(sibling.containsKey('Account'));
}`, id, route, route, mutation)
				id++
			}
		}
		for _, route := range []string{"getAppDescribe('app')", "getModuleDescribe('module')"} {
			for _, mutation := range []string{"remove('Account')", "clear()", "removeAll(new Set<String>{'Account'})", "retainAll(new Set<String>{'Contact'})"} {
				fmt.Fprintf(&methods, `@IsTest static void path%d() {
Schema.getGlobalDescribe(); Set<String> keys = Schema.%s.keySet(); keys.%s;
System.assert(!keys.contains('Account')); System.assert(Schema.%s.containsKey('Account'));
}`, id, route, mutation, route)
				id++
			}
		}

		if namespace != "" {
			for _, route := range []string{"getAppDescribe('app')", "getModuleDescribe('module')"} {
				fmt.Fprintf(&methods, `@IsTest static void path%d() {
Schema.getGlobalDescribe(); Schema.%s.put('private',Account.SObjectType);
System.assert(Schema.getGlobalDescribe().containsKey('private'));
}`, id, route)
				id++
			}

			// put, putAll and remove are read-only on the global describe
			// (review_round11 gw_chained_put, gw_chained_remove, gw_putall).
			for _, mutation := range []string{"keySet().remove('account')", "clear()"} {
				fmt.Fprintf(&methods, `@IsTest static void path%d() {
Integer sizeBefore = Schema.getGlobalDescribe().size();
Schema.getGlobalDescribe().%s;
System.assert(!Schema.getGlobalDescribe().containsKey('private'));
System.assertEquals(sizeBefore, Schema.getGlobalDescribe().size());
System.assertEquals(Account.SObjectType, Schema.getGlobalDescribe().get('account'));
}`, id, mutation)
				id++
			}
		}
		classes := filepath.Join(root, "force-app/main/default/classes")
		writeFile(t, filepath.Join(classes, "DescribeMapIsolationTest.cls"), "@IsTest private class DescribeMapIsolationTest {"+methods.String()+"}")
		writeFile(t, filepath.Join(classes, "DescribeMapIsolationTest.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		index := loadTestIndex(t, root)
		for _, parallelMethods := range []bool{false, true} {
			run := Run(index, Options{Parallelism: 1, ParallelMethods: parallelMethods, NoDiskCache: true, LocalDescribeAliases: true})
			if summary := run.Summary(); summary.Total != id || summary.Passed != id {
				t.Fatalf("parallelMethods=%v summary=%+v suites=%+v", parallelMethods, summary, run.Suites)
			}
		}
	})
}
