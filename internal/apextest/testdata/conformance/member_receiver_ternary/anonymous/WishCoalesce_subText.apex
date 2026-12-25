String r;
WishViewSub a = new WishViewSub(); String b = 'x';
r = 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
System.debug('got ' + r);
