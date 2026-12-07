@IsTest private class Probe { public virtual class Parent { private String tag() { return 'base'; } } public class Child extends Parent { public String tag() { return 'leaf'; } } }
