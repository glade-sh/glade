String r;
Account a = new Account(); Contact b = new Contact();
r = 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
System.debug('got ' + r);
