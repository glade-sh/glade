public virtual class Turn {
    public String label;
    public Integer n = 1;
    public Turn next;
    public List<Integer> numbers = new List<Integer>{ 1, 2, 3 };
    public static Turn kept;
    public static Turn property { get; set; }
    public static List<Turn> many;
    public static String trail = '';
    public Turn(String label) {
        this.label = label;
    }
    public virtual String told(Object ignored) {
        return label;
    }
    public String told2(Object ignored, Object ignoredToo) {
        return label;
    }
    public String nextTold() {
        return next.told(swapNext());
    }
    public String thisNextTold() {
        return this.next.told(this.next = new Turn('new'));
    }
    public static Turn swap() {
        kept = new Turn('new');
        return kept;
    }
    public static Turn swapProperty() {
        property = new Turn('new');
        return property;
    }
    public static Turn swapMany() {
        many[0] = new Turn('new');
        return many[0];
    }
    public static Turn swapList() {
        many = new List<Turn>{ new Turn('new') };
        return many[0];
    }
    public Turn swapNext() {
        next = new Turn('new');
        return next;
    }
    public static Turn make() {
        trail += 'make;';
        return new Turn('made');
    }
    public static Turn none() {
        trail += 'none;';
        return null;
    }
    public static String text() {
        trail += 'text;';
        return 'x';
    }
    public static Integer index() {
        trail += 'index;';
        return 0;
    }
    public static Integer value() {
        trail += 'value;';
        return 5;
    }
    public static Integer boom() {
        trail += 'boom;';
        throw new TurnException('boom');
    }
    public static String pair(Object a, Object b) {
        return a + ' ' + b;
    }
    public static String labels(Turn a, Turn b) {
        return a.label + ' ' + b.label;
    }
    public class TurnException extends Exception {
    }
}
