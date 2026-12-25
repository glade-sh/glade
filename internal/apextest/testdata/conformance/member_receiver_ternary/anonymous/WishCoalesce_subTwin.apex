String r;
WishViewSub a = new WishViewSub(); WishViewTwin b = new WishViewTwin();
r = 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
System.debug('got ' + r);
