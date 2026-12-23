List<Account> seed = new List<Account>();
for (Integer i = 0; i < 50; i++) { seed.add(new Account(Name = 'Q' + i)); }
insert seed;
Map<Id, Account> byId = new Map<Id, Account>([SELECT Id, Name, Description FROM Account]);
Integer n = 0;
for (Integer r = 0; r < 4; r++) { for (Id k : byId.keySet()) { Account a = byId.get(k); a.Description = HeapHolder.big(n); n++; a.Name = a.Name + HeapHolder.mid(n); } }
for (Integer r = 0; r < 4; r++) { for (Account a : byId.values()) { a.Description += HeapHolder.big(n); n++; } }
