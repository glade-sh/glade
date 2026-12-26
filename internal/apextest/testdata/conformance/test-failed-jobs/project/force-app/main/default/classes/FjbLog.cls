public class FjbLog {
  public static Map<String, String> plans = new Map<String, String>();
  public static List<String> seen = new List<String>();
  public static Id lastCron;
  public static void begin() { insert new List<Account>{ new Account(Name = 't0'), new Account(Name = 't1') }; }
  public static void plan(String name, String script) { plans.put(name, script); }
  public static void go(String name, String script) { plans.put(name, script); launch(name); }
  public static void stop() { insert new Account(Name = 't2'); stopOnly(); }
  public static void stopOnly() {
    try { Test.stopTest(); seen.add('stopped'); } catch (Exception e) { seen.add('caught ' + e.getTypeName() + ' ' + e.getMessage().left(120)); }
  }
  public static void deliver() { try { Test.getEventBus().deliver(); seen.add('delivered'); } catch (Exception e) { seen.add('deliver ' + e.getTypeName()); } }
  public static void tell() { throw new FjbSeenException(state()); }
  public static void late() { go('q9', 'tell'); }
  public static String state() { return String.join(seen, '/') + ' | ' + names() + ' | ' + jobs() + ' | mails ' + Limits.getEmailInvocations(); }
  public static void launch(String name) {
    String kind = name.substring(0, 1);
    if (kind == 'q') { System.enqueueJob(new FjbQueue(name)); }
    if (kind == 'f') { FjbFuture.go(name); }
    if (kind == 'b') { Database.executeBatch(new FjbBatch(name, 1)); }
    if (kind == 'm') { Database.executeBatch(new FjbBatch(name, 2), 1); }
    if (kind == 'z') { Database.executeBatch(new FjbBatch(name, 0)); }
    if (kind == 'l') { Database.executeBatch(new FjbLocator(name)); }
    if (kind == 'r') { Database.executeBatch(new FjbRaise(name)); }
    if (kind == 'v') { Database.executeBatch(new FjbStateful(name)); }
    if (kind == 'o') { Database.executeBatch(new FjbBatch(name, 1), 1); }
    if (kind == 'p') { Database.executeBatch(new FjbRaise(name), 1); }
    if (kind == 'w') { Database.executeBatch(new FjbWide(name)); }
    if (kind == 'y') { Database.executeBatch(new FjbNobody(name)); }
    if (kind == 'd') { System.enqueueJob(new FjbQueue(name), 5); }
    if (kind == 's') { lastCron = System.schedule('fjb ' + name, '0 0 0 1 1 ? 2050', new FjbSched(name)); }
    if (kind == 't') { System.scheduleBatch(new FjbBatch(name, 1), 'fjb ' + name, 5); }
  }
  public static void act(String name) {
    if (!plans.containsKey(name)) { return; }
    for (String step : plans.get(name).split(',')) { one(name, step); }
  }
  static void one(String name, String step) {
    if (step == 'note') { seen.add(name); }
    if (step == 'tell') { tell(); }
    if (step == 'raise') { throw new FjbSeenException(name + ' ran'); }
    if (step == 'null') { String s; s.length(); }
    if (step == 'baddml') { insert new Contact(); }
    if (step == 'badsoql') { Account a = [SELECT Id FROM Account WHERE Name = 'nobody']; }
    if (step == 'tried') { try { insert new Contact(); } catch (Exception e) { seen.add(name + ' tried'); } }
    if (step == 'save') { insert new Account(Name = name); }
    if (step == 'edit') { Account a = [SELECT Id, Site FROM Account WHERE Name = 't0' LIMIT 1]; a.Site = (a.Site == null ? '' : a.Site) + name; update a; }
    if (step == 'drop') { delete [SELECT Id FROM Account WHERE Name = 't1']; }
    if (step == 'trig') { insert new Account(Name = 'trg' + name); }
    if (step == 'some') { Database.insert(new List<Account>{ new Account(Name = 'some' + name), new Account() }, false); }
    if (step == 'point') { insert new Account(Name = 'kept' + name); Savepoint p = Database.setSavepoint(); insert new Account(Name = 'lost' + name); Database.rollback(p); }
    if (step == 'mail') { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setToAddresses(new List<String>{'late@example.com'}); m.setSubject('late'); m.setPlainTextBody('late'); Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}); }
    if (step == 'later') { EventBus.publish(new FjbLater__e(Note__c = name)); }
    if (step == 'now') { EventBus.publish(new FjbNow__e(Note__c = name)); }
    if (step == 'read') { seen.add(name + ' ' + names()); }
    if (step == 'workers') { seen.add(workers()); }
    if (step == 'illegal') { throw new IllegalArgumentException(name + ' ran'); }
    if (step == 'jobs') { seen.add(name + ' ' + jobs()); }
    if (step.startsWith('go ')) { launch(step.substring(3)); }
    if (step.startsWith('fin ')) { System.attachFinalizer(new FjbFinal(step.substring(4))); }
  }
  public static String names() {
    List<String> out = new List<String>();
    for (Account a : [SELECT Name, Site FROM Account]) { out.add(a.Name + (a.Site == null ? '' : '=' + a.Site)); }
    for (Contact a : [SELECT LastName FROM Contact]) { out.add(a.LastName); }
    out.sort();
    return String.join(out, '+');
  }
  public static String workers() {
    List<String> out = new List<String>(); Map<Id, Account> all = new Map<Id, Account>([SELECT Id, Name FROM Account]);
    for (AsyncApexJob j : [SELECT LastProcessed, LastProcessedOffset, TotalJobItems, ParentJobId FROM AsyncApexJob WHERE JobType = 'BatchApexWorker']) {
      out.add(j.LastProcessed + '' == j.ParentJobId + '' ? 'parent' : all.containsKey(j.LastProcessed) ? all.get(j.LastProcessed).Name : ('' + j.LastProcessed).left(3) + ('' + j.LastProcessed).length());
    }
    return 'workers ' + String.join(out, '+');
  }
  public static void abort(String t) { for (AsyncApexJob j : [SELECT Id FROM AsyncApexJob WHERE JobType = :t]) { try { System.abortJob(j.Id); } catch (Exception e) { seen.add(e.getTypeName() + ' ' + e.getMessage().left(60)); } } }
  static String yes(Object o) { return o == null ? 'n' : 'y'; }
  public static String jobs() {
    List<String> out = new List<String>();
    for (AsyncApexJob j : [SELECT JobType, Status, ApexClass.Name, MethodName, JobItemsProcessed, TotalJobItems, NumberOfErrors, ExtendedStatus, CompletedDate, ParentJobId, LastProcessed, LastProcessedOffset FROM AsyncApexJob]) {
      out.add(j.ApexClass.Name + '.' + j.JobType + '.' + j.Status + ' ' + j.JobItemsProcessed + ' ' + j.TotalJobItems + ' ' + j.NumberOfErrors + ' ' + j.MethodName + ' ' + yes(j.CompletedDate) + yes(j.ParentJobId) + yes(j.LastProcessed) + ' ' + j.LastProcessedOffset + ' ' + j.ExtendedStatus);
    }
    List<String> crons = new List<String>();
    for (CronTrigger c : [SELECT State, TimesTriggered, NextFireTime, PreviousFireTime, StartTime, EndTime, CronJobDetail.Name, CronJobDetail.JobType FROM CronTrigger WHERE CronJobDetail.Name LIKE 'fjb%']) { crons.add(c.CronJobDetail.Name + '.' + c.CronJobDetail.JobType + '.' + c.State + ' ' + c.TimesTriggered + ' ' + yes(c.NextFireTime) + yes(c.PreviousFireTime) + yes(c.StartTime) + yes(c.EndTime)); }
    return String.join(out, '+') + ' ; ' + String.join(crons, '+');
  }
}
