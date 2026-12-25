String r;
Account a = new Account(); Contact b = new Contact();
Boolean yes = true;
r = 'yes=' + WishView.chosen(yes ? a : b) + ';no=' + WishView.chosen(yes ? b : a);
System.debug('got ' + r);
