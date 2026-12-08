@IsTest private class Probe { private class Child extends Parent { private String tag() { return 'leaf'; } } @IsTest static void probe() { System.assertEquals('leaf', new Child().tag()); } }
