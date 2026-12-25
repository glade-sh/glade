public class OneSingle {
    public static Integer made = 0;
    public static Integer asked = 0;
    public static OneSingle one { get { asked++; if (one == null) { one = new OneSingle(); } return one; } private set; }
    public static OneSingle none { get { asked++; return null; } }
    public SinglePart part;
    public OneSingle() {
        made++;
        if (made == 1) { throw new IllegalArgumentException('first'); }
        if (made == 2) { Integer zero = 0; made = made / zero; }
    }
    public String told() { return 'told ' + made; }
    public class SinglePart { public String told() { return 'part'; } }
}
