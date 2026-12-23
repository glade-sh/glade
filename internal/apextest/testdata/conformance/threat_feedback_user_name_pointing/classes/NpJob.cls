public class NpJob implements Queueable {
    public void execute(QueueableContext c) {
        insert new Account(Name = 'NpQueue ' + NpState.read());
    }
}
