public class ParJob implements Queueable {
    List<SObject> records;
    public ParJob(List<SObject> records) {
        this.records = records;
    }
    public void execute(QueueableContext c) {
        ParSeen.rows.add('in the job: ' + ParRead.all(records[0]));
    }
}
