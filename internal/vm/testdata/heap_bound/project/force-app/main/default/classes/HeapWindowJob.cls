public class HeapWindowJob implements Queueable {
    // Every job and subscriber leaves a text and its own reading here.
    public static List<String> notes = new List<String>();
    private Integer left;
    private Boolean fails;
    public HeapWindowJob(Integer left, Boolean fails) { this.left = left; this.fails = fails; }
    public static void note(String text) { notes.add(text + ':' + Limits.getHeapSize()); }
    public void execute(QueueableContext context) {
        note('job ' + left);
        if (fails) { throw new HeapErrException('left ' + left); }
    }
    @future public static void later(String text) { note(text); }
}
