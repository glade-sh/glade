public virtual class InitBase {
    public static String log = '';
    public class Box {
        public String v;
        public Box(String n) { v = n; log += n; }
        public String get() { log += 'g'; return v; }
    }
    public Box box = new Box('p');
    public InitBase() { log += 'c'; }
    public static String mark() { log += 'd'; return log; }
}
