String r;
class A { public String told(String what) { return 'base text'; } }
class B extends A { public String told(Object what) { return 'sub object'; } public String viaThis() { return this.told('x'); } }
r = new B().viaThis() + ',' + new B().told('x');
System.debug('got ' + r);
