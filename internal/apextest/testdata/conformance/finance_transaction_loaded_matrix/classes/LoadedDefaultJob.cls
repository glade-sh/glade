public class LoadedDefaultJob implements Queueable {
    final String objectName;
    final String expected;

    public LoadedDefaultJob(String objectName, String expected) {
        this.objectName = objectName;
        this.expected = expected;
    }

    public void execute(QueueableContext context) {
        String outcome = LoadedDefaultWithoutWriter.insertLoaded(objectName, 1);
        if (outcome != expected) {
            throw new IllegalArgumentException('queueable outcome ' + outcome);
        }
    }
}
