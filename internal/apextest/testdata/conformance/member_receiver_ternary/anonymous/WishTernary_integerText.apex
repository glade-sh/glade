String r;
Integer a = 1; String b = 'x';
Boolean yes = true;
r = 'yes=' + WishView.chosen(yes ? a : b) + ';no=' + WishView.chosen(yes ? b : a);
System.debug('got ' + r);
