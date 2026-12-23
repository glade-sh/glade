List<Account> seed = new List<Account>();
for (Integer i = 0; i < 50; i++) { seed.add(new Account(Name = 'Q' + i)); }
insert seed;
List<Account> got = [SELECT Id, Name, Description FROM Account];
Integer n = 0;
for (Integer r = 0; r < 4; r++) { for (Account a : got) { a.Description = (a.Description == null ? '' : a.Description) + HeapHolder.big(n); n++; } }
