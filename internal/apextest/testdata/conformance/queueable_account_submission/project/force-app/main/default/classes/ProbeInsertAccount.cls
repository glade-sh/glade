public class ProbeInsertAccount implements Queueable {
    public void execute(QueueableContext ctx) {
        insert new Account(Name='Async example result');
    }
}
