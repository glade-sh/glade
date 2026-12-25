public class JobReal implements Database.Batchable<SObject>, Schedulable {
    public List<String> names;
    public List<String> again;
    public JobReal(List<String> given) { names = given; again = given; }
    public static void save(String place, List<String> one, List<String> two) { insert new Lead(Company = place, LastName = String.join(one, '') + ' ' + String.join(two, '') + ' same ' + (one === two)); }
    public void execute(SchedulableContext c) { names.add('j'); save('schedule', names, again); }
    @future public static void later(List<String> one, List<String> two) { one.add('j'); save('future', one, two); }
    public Database.QueryLocator start(Database.BatchableContext c) { names.add('s'); save('batch start', names, again); return Database.getQueryLocator('SELECT Id FROM Account LIMIT 1'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { names.add('e'); save('batch execute', names, again); }
    public void finish(Database.BatchableContext c) { names.add('f'); save('batch finish', names, again); }
}
