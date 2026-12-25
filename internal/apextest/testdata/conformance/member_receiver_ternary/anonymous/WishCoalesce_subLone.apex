String r;
WishViewSub a = new WishViewSub(); WishViewLone b = new WishViewLone();
r = 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
System.debug('got ' + r);
