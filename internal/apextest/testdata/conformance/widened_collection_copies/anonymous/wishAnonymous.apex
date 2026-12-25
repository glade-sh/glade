String r;
Id one = '001000000000001AAA'; Id two = '001000000000002AAA';
Map<Id, Account> a = new Map<Id, Account>{ one => new Account(Name = 'a') }; Object o = a; Map<Id, SObject> c = ((Map<Id, SObject>) o).clone();
try { c.put(two, new Contact()); r = 'size ' + c.size(); } catch (Exception e) { r = e.getTypeName() + ': ' + e.getMessage(); }
r += ' ' + (((Object) c) instanceof Map<Id, Account>);
System.debug('got ' + r);
