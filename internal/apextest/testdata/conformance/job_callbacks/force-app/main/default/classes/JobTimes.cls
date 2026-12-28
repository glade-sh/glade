public class JobTimes implements Schedulable, Database.Batchable<SObject> {
    public void execute(SchedulableContext c) { insert new Account(Name = 'schedule'); }
    public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{new Contact()}; }
    public void execute(Database.BatchableContext c, List<SObject> scope) { insert new Account(Name = 'batch'); }
    public void finish(Database.BatchableContext c) {}
    public static String pending() {
        Datetime before = System.now();
        Id annual = System.schedule('annual', '0 0 1 1 1 ?', new JobTimes());
        Id batch = System.scheduleBatch(new JobTimes(), 'batch', 20, 2);
        Id once = System.schedule('once', '0 0 1 1 1 ? 2040', new JobTimes());
        List<String> out = new List<String>();
        for (CronTrigger info : [SELECT State, TimesTriggered, NextFireTime, CronJobDetail.Name FROM CronTrigger WHERE Id IN :new Set<Id>{annual,batch,once} ORDER BY CronJobDetail.Name]) {
            out.add(info.CronJobDetail.Name + ': ' + info.State + ' ' + info.TimesTriggered + ' ' + (info.NextFireTime > before));
        }
        return String.join(out, '\n');
    }
}
