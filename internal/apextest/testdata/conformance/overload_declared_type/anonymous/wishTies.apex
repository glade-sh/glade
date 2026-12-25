String r;
List<SObject> s = new List<Account>{ new Account() }; List<Account> a = new List<Account>(); Object o = null;
r = WishTie.m(s) + ',' + WishTie.m(a) + ',' + WishTie.m((List<SObject>) o) + ',' + WishTieReversed.m(s) + ',' + WishTieReversed.m(a);
System.debug('got ' + r);
