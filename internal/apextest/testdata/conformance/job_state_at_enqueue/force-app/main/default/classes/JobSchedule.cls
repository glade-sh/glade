public class JobSchedule implements Schedulable {
    public JobState state;
    public JobSchedule(JobState given) { state = given; }
    public void execute(SchedulableContext c) { state.add('j'); JobState.note('job', state.told()); }
}
