List<Contact> cs = new List<Contact>();
for (Integer i = 0; i < 200; i++) { Contact c = new Contact(LastName = 'L' + i); c.Account = new Account(Name = 'P', Description = HeapHolder.big(i)); cs.add(c); }
