package apextest

import "testing"

// NATIVE QueryValue, QueryNested, QueryStatic ../sema/testdata/receiver_calls/org.tsv saved 50,62,67,68
func TestInstanceQueryArgument(t *testing.T) {
	checkApexStatements(t, "68.0", map[string]string{
		"Options": `public with sharing class Options {
            public String pick(Contact row) { return row.LastName; }
            public static String pick(List<Contact> rows) { return 'many'; }
            public static String relay(Options other) {
                return other.pick([SELECT LastName FROM Contact LIMIT 1]);
            }
        }`,
	}, nil, `
        insert new Contact(LastName = 'Lake');
        List<Options> choices = new List<Options>{new Options()};
        System.assertEquals('Lake', Options.relay(choices[0]));
        System.assertEquals('Lake', choices[0].pick([SELECT LastName FROM Contact]));
        System.assertEquals('many', Options.pick([SELECT LastName FROM Contact]));
    `)
}

// NATIVE Account ../sema/testdata/receiver_calls/org.tsv saved 50,62,67,68
func TestInstanceFieldCustomAddError(t *testing.T) {
	checkApexStatements(t, "68.0", map[string]string{
		"Account": `public class Account {
            public Helper sink;
            public class Helper {
                public String value;
                public void addError(String s) { value = s; }
            }
            public void record(String s) { this.sink?.addError(s); }
        }`,
	}, nil, `
        Account a = new Account();
        a.record('ignored');
        a.sink = new Account.Helper();
        a.sink?.addError('first');
        System.assertEquals('first', a.sink.value);
        a.record('second');
        System.assertEquals('second', a.sink.value);
    `)
}
