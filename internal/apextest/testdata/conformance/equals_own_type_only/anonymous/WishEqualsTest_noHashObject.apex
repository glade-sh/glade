String r;
Object o = new WishEqualsNoHash(1);
r = '' + new WishEqualsNoHash(1).equals(o);
System.debug('got ' + r);
