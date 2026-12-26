package apextest

import "testing"

func TestTypeofKeepsSharedParents(t *testing.T) {
	checkApexStatements(t, "62.0", map[string]string{}, nil, `
        Account a = new Account(Name='original');
        insert a;
        insert new List<Case>{new Case(AccountId=a.Id, Subject='first'),new Case(AccountId=a.Id, Subject='second')};
        List<Case> rows = [SELECT Account.Name, TYPEOF Owner WHEN User THEN Name END FROM Case ORDER BY Subject];
        System.assertEquals(2, rows.size());
        rows[0].Account.Name = 'changed';
        System.assertEquals('changed', rows[1].Account.Name);
        System.assertEquals('original', [SELECT Account.Name FROM Case LIMIT 1].Account.Name);
    `)
}
