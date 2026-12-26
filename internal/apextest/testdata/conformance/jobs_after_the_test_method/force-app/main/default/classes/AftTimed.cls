public class AftTimed implements Schedulable {
    String next;
    public AftTimed(String next) {
        this.next = next;
    }
    public void execute(SchedulableContext c) {
        AftAct.act('schedulable', next);
    }
}
