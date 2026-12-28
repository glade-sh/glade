public class HeapFieldLocal implements Queueable {
    private Integer n = 5;
    public void execute(QueueableContext c) {
        Integer before = Limits.getHeapSize();
        Integer x = n;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }
}
