public class LoadedDefaultJob implements Queueable {
    final String expected;

    public LoadedDefaultJob(String expected) {
        this.expected = expected;
    }

    public void execute(QueueableContext context) {
        String outcome = LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1);
        if (outcome != expected) {
            throw new IllegalArgumentException('queueable outcome ' + outcome);
        }
    }
}
