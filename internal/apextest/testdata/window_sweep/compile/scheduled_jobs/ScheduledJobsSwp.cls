public class ScheduledJobsSwp {
    public void run() {
        System.pauseJobById('id');
        System.pauseJobByName('name');
        System.resumeJobById('id');
        System.resumeJobByName('name');
    }
}
