String r;
r = new WishEquals(1).equals(new WishEquals(1)) + ',' + (new WishEquals(1) == new WishEquals(1));
System.debug('got ' + r);
