public class ElmJobs implements Queueable, Database.Batchable<Integer> {
    private String phase;
    public ElmJobs(String phase) { this.phase = phase; }
    public class CallbackException extends Exception {}
    public class Completion implements Finalizer {
        public void execute(FinalizerContext ctx) {
            throw new CallbackException('G6|finalizer');
        }
    }
    public void execute(QueueableContext ctx) {
        if (phase == 'parent') {
            System.debug('G6|parent');
            System.enqueueJob(new ElmJobs('child'));
        } else if (phase == 'attach') {
            System.debug('G6|attach');
            System.attachFinalizer(new Completion());
        } else if (phase == 'child') {
            throw new CallbackException('G6|child');
        } else {
            throw new CallbackException('G6|queueable');
        }
    }
    @future public static void futureJob() {
        throw new CallbackException('G6|future');
    }

    public Iterable<Integer> start(Database.BatchableContext ctx) {
        System.debug('G6|batch-start');
        return new List<Integer>{1,2};
    }
    public void execute(Database.BatchableContext ctx,List<Integer> scope) {
        System.debug('G6|batch-execute');
    }
    public void finish(Database.BatchableContext ctx) {
        System.debug('G6|batch-finish');
    }
}
