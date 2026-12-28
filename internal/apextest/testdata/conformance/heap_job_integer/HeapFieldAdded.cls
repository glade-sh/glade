public class HeapFieldAdded implements Queueable {
    private Integer n = 5;
    public void execute(QueueableContext c) {
        Integer before = Limits.getHeapSize();
        Integer x = n + 0;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }
}
