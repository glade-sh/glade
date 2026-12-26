public class ShrQueue implements Queueable {
    List<Contact> rows;
    Account parent;
    public ShrQueue(List<Contact> rows, Account parent) {
        this.rows = rows;
        this.parent = parent;
    }
    public void execute(QueueableContext c) {
        ShrRun.log.add('field and row one parent ' + (parent === rows[0].Account) + '; ' + ShrRun.two(rows[0], rows[1]));
    }
}
