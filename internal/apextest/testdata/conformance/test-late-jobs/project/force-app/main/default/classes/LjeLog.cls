public class LjeLog {
  public static Map<String, String> plans = new Map<String, String>();
  public static List<String> seen = new List<String>();
  public static Integer want;
  public static String phase = 'body';
  public static Id owner;
  public static Id lastCron;
  public static void plan(String name, String script) { plans.put(name, script); }
  public static void go(String name, String script) { plans.put(name, script); launch(name); }
  public static void launch(String name) {
    String kind = name.substring(0, 1);
    if (kind == 'q') { System.enqueueJob(new LjeQueue(name)); }
    if (kind == 'd') { System.enqueueJob(new LjeQueue(name), 5); }
    if (kind == 'c') { System.enqueueJob(new LjeCallQueue(name)); }
    if (kind == 'f') { LjeFuture.go(name); }
    if (kind == 'g') { LjeFuture.call(name); }
    if (kind == 'b') { Database.executeBatch(new LjeBatch(name, 1)); }
    if (kind == 'm') { Database.executeBatch(new LjeBatch(name, 2), 1); }
    if (kind == 'z') { Database.executeBatch(new LjeBatch(name, 0)); }
    if (kind == 'l') { Database.executeBatch(new LjeLocator(name)); }
    if (kind == 'k') { Database.executeBatch(new LjeCallBatch(name)); }
    if (kind == 's') { lastCron = System.schedule('lje ' + name, '0 0 0 1 1 ? 2050', new LjeSched(name)); }
    if (kind == 'n') { lastCron = System.schedule('lje ' + name, '0 0 0 1 1 ? 2050', new LjeOuter.Nested(name)); }
    if (kind == 't') { System.scheduleBatch(new LjeBatch(name, 1), 'lje ' + name, 5); }
    if (kind == 'u') { System.scheduleBatch(new LjeBatch(name, 2), 'lje ' + name, 5, 1); }
    if (kind == 'r') { Database.executeBatch(new LjeRaiseBatch()); }
    if (kind == 'e') { EventBus.publish(new LjeSignal__e(Note__c = name)); }
  }
  public static void act(String name) {
    if (!plans.containsKey(name)) { return; }
    for (String step : plans.get(name).split(',')) {
      if (step.startsWith('try ')) {
        try { one(name, step.substring(4)); } catch (Exception e) { seen.add(e.getTypeName() + ':' + e.getMessage()); }
      } else { one(name, step); }
    }
  }
  static void one(String name, String step) {
    if (step == 'note') { seen.add(name); if (want != null && seen.size() == want) { throw new LjeSeenException(phase + ':' + String.join(seen, '/')); } }
    if (step == 'tell') { throw new LjeSeenException(phase + ':' + name + ':' + String.join(seen, '/')); }
    if (step == 'raise') { throw new LjeSeenException(phase + ':' + name + ' ran'); }
    if (step == 'assert') { System.assert(false, phase + ':' + name + ' ran'); }
    if (step == 'equals') { System.assertEquals(1, 2, phase + ':' + name + ' ran'); }
    if (step == 'null') { String s; s.length(); }
    if (step == 'baddml') { insert new Contact(); }
    if (step == 'soql') { for (Integer i = 0; i < 300; i++) { List<Account> a = [SELECT Id FROM Account LIMIT 1]; } }
    if (step == 'ninety') { for (Integer i = 0; i < 90; i++) { List<Account> a = [SELECT Id FROM Account LIMIT 1]; } seen.add('' + Limits.getQueries()); }
    if (step == 'save') { insert new Account(Name = name); }
    if (step == 'read') { seen.add(names()); }
    if (step == 'jobs') { seen.add(jobs()); }
    if (step == 'limits') { seen.add('queries=' + Limits.getQueries() + '/' + Limits.getLimitQueries() + ',dml=' + Limits.getDmlStatements() + '/' + Limits.getLimitDmlStatements() + ',queue=' + Limits.getQueueableJobs() + '/' + Limits.getLimitQueueableJobs() + ',future=' + Limits.getFutureCalls() + '/' + Limits.getLimitFutureCalls() + ',cpu=' + Limits.getLimitCpuTime() + ',heap=' + Limits.getLimitHeapSize() + ',mail=' + Limits.getEmailInvocations() + '/' + Limits.getLimitEmailInvocations() + ',callouts=' + Limits.getCallouts() + '/' + Limits.getLimitCallouts()); }
    if (step == 'context') { seen.add('batch=' + System.isBatch() + ',future=' + System.isFuture() + ',queue=' + System.isQueueable() + ',sched=' + System.isScheduled() + ',test=' + Test.isRunningTest()); }
    if (step == 'user') { seen.add(owner == UserInfo.getUserId() ? 'same user' : 'other user'); }
    if (step == 'mail') { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setToAddresses(new List<String>{'late@example.com'}); m.setSubject('late'); m.setPlainTextBody('late'); Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}); seen.add('mails ' + Limits.getEmailInvocations()); }
    if (step == 'mails') { seen.add('mails ' + Limits.getEmailInvocations()); }
    if (step == 'call') { HttpRequest r = new HttpRequest(); r.setEndpoint('https://example.com/late'); r.setMethod('GET'); seen.add('' + new Http().send(r).getStatusCode()); }
    if (step == 'rights') { String out; try { out = 'read ' + Database.query('SELECT Id, Name, Late__c FROM Account', AccessLevel.USER_MODE).size(); } catch (Exception e) { out = 'refused'; } seen.add(out + ' describe ' + Schema.sObjectType.Account.fields.getMap().get('Late__c').getDescribe().isAccessible()); }
    if (step == 'access') {
      String out = UserInfo.getUserType() + ' ' + UserInfo.getName();
      out += ' account ' + Schema.sObjectType.Account.isAccessible() + ' ' + Schema.sObjectType.Account.isCreateable() + ' field ' + Schema.sObjectType.Account.fields.getMap().get('Late__c').getDescribe().isAccessible();
      out += ' own ' + LjeThing__c.SObjectType.getDescribe().isAccessible() + ' ' + LjeThing__c.SObjectType.getDescribe().isCreateable() + ' ' + LjeThing__c.SObjectType.getDescribe().isUpdateable() + ' field ' + LjeThing__c.Note__c.getDescribe().isAccessible();
      try { out += ' user query ' + Database.query('SELECT Id, Note__c FROM LjeThing__c', AccessLevel.USER_MODE).size(); } catch (Exception e) { out += ' user query refused'; }
      try { out += ' system query ' + Database.query('SELECT Id, Note__c FROM LjeThing__c', AccessLevel.SYSTEM_MODE).size(); } catch (Exception e) { out += ' system query refused'; }
      seen.add(out);
    }
    if (step.startsWith('go ')) { launch(step.substring(3)); }
    if (step.startsWith('max ')) { AsyncOptions o = new AsyncOptions(); o.MaximumQueueableStackDepth = 5; System.enqueueJob(new LjeQueue(step.substring(4)), o); }
    if (step.startsWith('fin ')) { System.attachFinalizer(new LjeFinal(step.substring(4))); }
  }
  public static String names() {
    List<String> out = new List<String>();
    for (Account a : [SELECT Name FROM Account ORDER BY Name]) { out.add(a.Name); }
    return 'accounts=' + String.join(out, '+');
  }
  public static String jobs() {
    List<String> out = new List<String>();
    for (AsyncApexJob j : [SELECT JobType, Status, ApexClass.Name FROM AsyncApexJob WHERE ApexClass.Name LIKE 'Lje%']) { out.add(j.ApexClass.Name + '.' + j.JobType + '.' + j.Status); }
    out.sort();
    List<String> crons = new List<String>();
    for (CronTrigger c : [SELECT State, CronJobDetail.Name FROM CronTrigger WHERE CronJobDetail.Name LIKE 'lje%']) { crons.add(c.CronJobDetail.Name + '.' + c.State); }
    crons.sort();
    return 'jobs=' + String.join(out, '+') + ' crons=' + String.join(crons, '+');
  }
}
