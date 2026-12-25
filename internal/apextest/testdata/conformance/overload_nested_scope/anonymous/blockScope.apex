String r;
class Part { public String go(WishArg a) { return 'part arg'; } public String run(Object o) { return WishStaticSub.go(o); } }
r = new Part().run(new WishArg()) + ',' + new Part().run(new WishOther());
System.debug('got ' + r);
