public class ProbeSubmissionController {
    public String submittedName { get; set; }
    public Id submit() {
        return System.enqueueJob(new SubmissionJob(submittedName));
    }
    private class SubmissionJob implements Queueable {
        private String accountName;
        SubmissionJob(String submittedName) {
            accountName = submittedName;
        }
        public void execute(QueueableContext ctx) {
            insert new Account(Name=accountName);
        }
    }
}
