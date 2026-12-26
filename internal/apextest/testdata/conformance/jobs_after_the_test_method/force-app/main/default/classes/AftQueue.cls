public class AftQueue implements Queueable {
    String next;
    public AftQueue(String next) {
        this.next = next;
    }
    public void execute(QueueableContext c) {
        AftAct.act('queueable', next);
    }
}
