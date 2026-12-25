public class HolBatch implements Database.Batchable<SObject>, Database.Stateful {
    public List<Integer> first;
    public Object second;
    public HolBatch(List<Integer> given) { first = given; second = given; }
    public Database.QueryLocator start(Database.BatchableContext c) { first.add(7); HolJob.trail += 'start ' + first + second + ' '; return Database.getQueryLocator('SELECT Id FROM Account'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { first.add(8); HolJob.trail += 'execute ' + first + second + ' '; }
    public void finish(Database.BatchableContext c) { first.add(9); HolJob.trail += 'finish ' + first + second; }
}
