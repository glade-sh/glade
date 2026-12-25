public class JobQueue implements Queueable {
    public JobState state;
    public List<String> outside;
    public JobQueue(JobState given) { state = given; outside = given.names; }
    public void execute(QueueableContext c) { state.add('j'); JobState.note('job', state.told() + ' outside ' + String.join(outside, '')); insert new Lead(Company = 'job', LastName = state.told()); }
}
