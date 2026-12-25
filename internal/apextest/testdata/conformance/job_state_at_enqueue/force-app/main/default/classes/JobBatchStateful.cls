public class JobBatchStateful implements Database.Batchable<SObject>, Database.Stateful {
    public JobState state;
    public Integer runs = 0;
    public JobBatchStateful(JobState given) { state = given; }
    public Database.QueryLocator start(Database.BatchableContext c) { runs++; state.add('s'); JobState.note('start ' + runs, state.told()); return Database.getQueryLocator('SELECT Id FROM Account'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { runs++; state.add('e'); JobState.note('execute ' + runs, state.told()); }
    public void finish(Database.BatchableContext c) { runs++; state.add('f'); JobState.note('finish ' + runs, state.told()); }
}
