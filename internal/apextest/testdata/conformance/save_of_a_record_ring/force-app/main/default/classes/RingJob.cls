public class RingJob implements Queueable {
    Account row;
    public RingJob(Account row) {
        this.row = row;
    }
    public void execute(QueueableContext context) {
        insert new Account(Name = row.Parent.Parent.Name == 'one' ? 'by the job' : 'other');
    }
}
