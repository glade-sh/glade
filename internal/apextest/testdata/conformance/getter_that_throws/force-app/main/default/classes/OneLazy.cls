public class OneLazy {
    public static Integer made = 0;
    public static OneLazy one { get { OneSource.asked++; if (one == null) { one = new OneLazy(); } return one; } private set; }
    public String name = 'name';
    public OneLazy() { made++; if (made == 1) { throw new IllegalArgumentException('made 1'); } }
    public String told() { return 'told'; }
    public static void reset() { made = 0; one = null; }
}
