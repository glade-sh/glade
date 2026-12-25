String r;
WishViewSub a = new WishViewSub(); String b = 'x';
Boolean yes = true;
r = 'yes=' + WishView.chosen(yes ? a : b) + ';no=' + WishView.chosen(yes ? b : a);
System.debug('got ' + r);
