public class GateJobsV implements Queueable {
    public void execute(QueueableContext context) {
        insert new Account(Name='Callback cap unmarked ' + Limits.getLimitCallouts());
    }
    @future public static void deferWork() {}
    public class Marked implements Queueable, Database.AllowsCallouts {
        public void execute(QueueableContext context) {
            insert new Account(Name='Callback cap marked ' + Limits.getLimitCallouts());
        }
    }
}
