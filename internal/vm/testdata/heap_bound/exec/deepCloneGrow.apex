List<Account> base = new List<Account>();
for (Integer i = 0; i < 5; i++) { base.add(new Account(Name = 'A', Description = HeapHolder.big(i))); }
List<List<Account>> keep = new List<List<Account>>();
for (Integer i = 0; i < 60; i++) { List<Account> c = base.deepClone(); c[0].Description = HeapHolder.big(100 + i); keep.add(c); }
