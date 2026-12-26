public class FwjLog {
  public static Map<String, String> plans = new Map<String, String>();
  public static List<String> seen = new List<String>();
  public static void plan(String name, String script) { plans.put(name, script); }
  public static void go(String name, String script) {
    plans.put(name, script);
    if (name.startsWith('q')) { System.enqueueJob(new FwjQueue(name)); }
    if (name.startsWith('f')) { FwjFuture.go(name); }
    if (name.startsWith('s')) { System.schedule('fwj ' + name, '0 0 0 1 1 ? 2050', new FwjSched(name)); }
  }
  public static void act(String name) {
    seen.add(name + ' ' + UserInfo.getUserType() + (System.isQueueable() ? ' queueable' : '') + (System.isFuture() ? ' future' : '') + (System.isBatch() ? ' batch' : ''));
    if (!plans.containsKey(name)) { return; }
    for (String step : plans.get(name).split(',')) {
      if (step == 'raise') { throw new FwjSeenException(name + ' ran'); }
      if (step == 'tell') { tell(); }
      if (step == 'q2') { System.enqueueJob(new FwjQueue('q2')); }
      if (step.startsWith('put ')) { put(step.substring(4)); }
    }
  }
  public static void put(String kind) {
    if (kind == 'async') { Database.insert(new FwjParcel__c(Name = 'async'), AccessLevel.SYSTEM_MODE); }
    if (kind == 'past') { Database.insert(new FwjParcel__c(Name = 'timed', Due__c = System.now().addDays(-1)), AccessLevel.SYSTEM_MODE); }
    if (kind == 'soon') { Database.insert(new FwjParcel__c(Name = 'timed', Due__c = System.now().addSeconds(1)), AccessLevel.SYSTEM_MODE); }
    if (kind == 'far') { Database.insert(new FwjParcel__c(Name = 'timed', Due__c = System.now().addDays(1)), AccessLevel.SYSTEM_MODE); }
    if (kind == 'never') { Database.insert(new FwjParcel__c(Name = 'timed'), AccessLevel.SYSTEM_MODE); }
    if (kind == 'both') { Database.insert(new FwjParcel__c(Name = 'both', Due__c = System.now().addDays(-1)), AccessLevel.SYSTEM_MODE); }
    if (kind == 'two') { Database.insert(new List<FwjParcel__c>{ new FwjParcel__c(Name = 'async'), new FwjParcel__c(Name = 'async') }, AccessLevel.SYSTEM_MODE); }
    if (kind == 'change') { FwjParcel__c p = new FwjParcel__c(Name = 'change'); Database.insert(p, AccessLevel.SYSTEM_MODE); p.Note__c = 'x'; Database.update(p, AccessLevel.SYSTEM_MODE); }
    if (kind == 'gone') { FwjParcel__c p = new FwjParcel__c(Name = 'async'); Database.insert(p, AccessLevel.SYSTEM_MODE); delete p; }
    if (kind == 'pausePast') { new Flow.Interview.FwjPause(new Map<String, Object>{ 'due' => System.now().addDays(-1) }).start(); }
    if (kind == 'pauseFar') { new Flow.Interview.FwjPause(new Map<String, Object>{ 'due' => System.now().addDays(1) }).start(); }
    if (kind == 'listen') { new Flow.Interview.FwjListen(new Map<String, Object>()).start(); }
    if (kind == 'signal') { EventBus.publish(new FwjSignal__e(Note__c = 'x')); }
    if (kind == 'quick') { EventBus.publish(new FwjQuick__e(Note__c = 'x')); }
    if (kind == 'heard') { new Flow.Interview.FwjListen(new Map<String, Object>()).start(); EventBus.publish(new FwjSignal__e(Note__c = 'x')); }
  }
  public static void stop() { try { Test.stopTest(); seen.add('stopped'); } catch (Exception e) { seen.add('caught ' + e.getTypeName() + ' ' + e.getMessage().left(200)); } }
  public static void tell() { throw new FwjSeenException(String.join(seen, '/') + ' | jobs ' + [SELECT COUNT() FROM AsyncApexJob] + ' interviews ' + [SELECT COUNT() FROM FlowInterview] + ' parcels ' + [SELECT COUNT() FROM FwjParcel__c]); }
}
