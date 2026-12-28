public class HeapFieldEmpty implements Queueable {
    private Integer n = 5;
    public void execute(QueueableContext c) {
        Integer before = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }
}
