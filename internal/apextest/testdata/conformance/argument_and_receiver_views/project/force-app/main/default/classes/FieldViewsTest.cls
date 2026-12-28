@IsTest
private class FieldViewsTest {
    public virtual class OuterException extends Exception {
        public String marker = 'parent';
        public final String message;
        public OuterException(Integer n) { message = 'first'; }
        public String read() { return marker + ',' + message; }
    }
    public class InnerException extends OuterException {
        public String marker = 'child';
        public final String message;
        public InnerException(Integer n) { super(n); message = 'last'; setMessage('built'); }
    }
    @IsTest static void views() {
        InnerException c = new InnerException(1);
        OuterException p = c;
        System.assert(false, 'got ' + c.read() + ':' + p.marker + ',' + p.message + ':' + c.marker + ',' + c.message + ':' + ((OuterException)c).message + ':' + c.getMessage());
    }
    @IsTest static void writes() {
        InnerException c = new InnerException(1);
        OuterException p = c;
        p.marker = 'changed';
        System.assert(false, 'got ' + c.read() + ':' + p.marker + ',' + c.marker + ':' + ((OuterException)c).marker);
    }
    public virtual class Base { public String label = 'base'; public String text() { return label; } }
    public class Derived extends Base { public String label = 'derived'; }
    @IsTest static void ordinary() {
        Derived child = new Derived();
        Base parent = child;
        System.assert(false, 'got ' + child.text() + ':' + parent.label + ':' + child.label + ':' + ((Base)child).label);
    }
}
