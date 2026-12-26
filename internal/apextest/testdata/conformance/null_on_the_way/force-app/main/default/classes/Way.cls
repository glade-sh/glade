public virtual class Way {
    public String label;
    public Integer n = 1;
    public Way next;
    public List<Integer> numbers = new List<Integer>{ 1, 2, 3 };
    public Set<String> words = new Set<String>();
    public Map<String, Integer> byName = new Map<String, Integer>();
    public Date day = Date.newInstance(2026, 1, 1);
    public Account record;
    public String prop { get; set; }
    public Way noneOwn { get { trail += 'ownGetter;'; return null; } }
    public String setterText { get; set { trail += 'setter;'; setterText = value; } }
    public static Way kept;
    public static Way property { get; set; }
    public static Way noneGetter { get { trail += 'getter;'; return null; } }
    public static String trail = '';
    public Way(String label) {
        this.label = label;
    }
    public virtual String told(Object ignored) {
        return label;
    }
    public String told2(Object ignored, Object ignoredToo) {
        return label;
    }
    public void quiet(Object ignored) {
    }
    public Way self() {
        return this;
    }
    public Way swapNext() {
        trail += 'swap;';
        next = new Way('new');
        return next;
    }
    public String bareCall() {
        return next.next.told(Way.text());
    }
    public String thisCall() {
        return this.next.next.told(Way.text());
    }
    public void bareSet() {
        next.label = Way.text();
    }
    public void thisSet() {
        this.next.label = Way.text();
    }
    public static Way make() {
        trail += 'make;';
        return new Way('made');
    }
    public static Way none() {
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
    public static String boomText() {
        trail += 'boom;';
        throw new WayException('boom');
    }
    public static Integer boom() {
        trail += 'boom;';
        throw new WayException('boom');
    }
    public static String pair(Object a, Object b) {
        return a + ' ' + b;
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage();
    }
    public class WayException extends Exception {
    }
}
