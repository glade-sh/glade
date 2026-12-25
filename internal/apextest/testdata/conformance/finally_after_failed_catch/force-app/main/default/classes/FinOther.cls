public class FinOther {
    public FinOther() { }
    public FinOther(String text) { FinRun.fail(text); }
    public static Object broken { get { FinRun.fail('getter'); return null; } }
    public static void deep(Integer level) { if (level == 0) { FinRun.fail('deep'); } deep(level - 1); }
    public void told() { FinRun.fail('instance'); }
}
