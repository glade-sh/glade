public class LarchQueue implements Queueable {
    private String label;
    public LarchQueue(String label) { this.label = label; }
    public void execute(QueueableContext ctx) {
        insert new Account(Name=label, Description=String.valueOf(Limits.getLimitCallouts()));
    }
    @future public static void noop() {}
}
