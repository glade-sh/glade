public class GladeFinalSavepointCheck {
    public class Job implements Queueable, Finalizer {
        private Savepoint sp;
        public void execute(QueueableContext c) {
            sp = Database.setSavepoint();
            insert new Account(Name='Glade finalizer savepoint body');
            System.attachFinalizer(this);
        }
        public void execute(FinalizerContext c) {
            Database.rollback(sp);
            throw new IllegalArgumentException('tail failure');
        }
    }
    @future public static void submit() { System.enqueueJob(new Job()); }
}
