public without sharing class RvwState {
    public static String dump(Id u, Id a) {
        List<String> c = new List<String>();
        for (CronTrigger t : [SELECT State, TimesTriggered, CreatedById, CronJobDetail.JobType FROM CronTrigger]) c.add(t.State + '/fired=' + t.TimesTriggered + '/by=' + name(t.CreatedById, u, a) + '/type=' + t.CronJobDetail.JobType);
        List<String> j = new List<String>();
        for (AsyncApexJob x : [SELECT JobType, Status, NumberOfErrors, CreatedById FROM AsyncApexJob]) j.add(x.JobType + '/' + x.Status + '/err=' + x.NumberOfErrors + '/by=' + name(x.CreatedById, u, a));
        c.sort(); j.sort();
        return RvwLog.dump() + ' cron[' + String.join(c, '; ') + '] jobs[' + String.join(j, '; ') + ']';
    }
    static String name(Id x, Id u, Id a) { return x == u ? 'U' : (x == a ? 'CREATOR' : 'OTHER'); }
}
