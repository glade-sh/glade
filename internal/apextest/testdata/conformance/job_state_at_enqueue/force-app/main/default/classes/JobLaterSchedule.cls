public class JobLaterSchedule implements Schedulable {
    public void execute(SchedulableContext c) { JobLater.call(); }
}
