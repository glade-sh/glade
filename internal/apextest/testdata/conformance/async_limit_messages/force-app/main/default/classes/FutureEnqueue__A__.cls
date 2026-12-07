public class FutureEnqueue__A__ implements Queueable {
    String key;
    public FutureEnqueue__A__(String key) { this.key = key; }
    public void execute(QueueableContext ctx) { insert new Account(Name = key); }
    @future public static void submit(String key, Integer count) {
        String obs = Limits.getLimitQueueableJobs() + '|' + Limits.getQueueableJobs();
        System.debug('FUTURE-ENQUEUE|start|' + obs);
        System.enqueueJob(new FutureEnqueue__A__(key + '-1'));
        obs += '|' + Limits.getQueueableJobs();
        System.debug('FUTURE-ENQUEUE|first|' + obs);
        if (count == 2) {
            try {
                System.enqueueJob(new FutureEnqueue__A__(key + '-2'));
            } catch (Exception e) {
                obs += '|' + e.getTypeName() + '|' + e.getMessage();
            }
            obs += '|' + Limits.getQueueableJobs();
        }
        System.debug('FUTURE-ENQUEUE|done|' + obs);
        insert new Account(Name = key, Description = obs);
    }
}
