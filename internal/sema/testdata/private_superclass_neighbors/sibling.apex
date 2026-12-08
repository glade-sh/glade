class Base { private String tag() { return 'base'; } }
class Child extends Base { public String tag() { return 'leaf'; } }
System.debug(new Child().tag());
