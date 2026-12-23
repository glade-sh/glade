List<Account> accts = new List<Account>();
Map<String, Account> byName = new Map<String, Account>();
for (Integer i = 0; i < 400; i++) {
    Account a = new Account(Name = 'Acct ' + i);
    a.Description = HeapHolder.mid(i);
    accts.add(a);
    byName.put(a.Name, a);
    a.put('Site', HeapHolder.mid(i + 1));
    accts[i].Description = a.Description + 'z';
}
List<SObject> generic = new List<SObject>();
generic.addAll(accts);
