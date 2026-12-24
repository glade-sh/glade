@RestResource(urlMapping='/rtf50/*')
global without sharing class RtForm50 implements Database.Batchable<Integer>, Schedulable {
 // plan names the jobs that queue each other, the last one answers: queueable, future, schedule, finalizer, and
 // start, batch or finish for a batch that goes on in that method.
 String tag; List<String> plan; String at;
 global RtForm50(String tag, List<String> plan, String at) { this.tag=tag; this.plan=plan; this.at=at; }
 global RtForm50() {}
 @HttpGet global static String go() {
  next(RestContext.request.params.get('tag'),RestContext.request.params.get('plan').split(',')); return 'queued';
 }
 global static void next(String tag, List<String> plan) {
  if(plan.isEmpty()) { Database.insert(new RtLog__c(Name=tag,Text__c=RtMore50.all()),AccessLevel.SYSTEM_MODE); return; }
  List<String> rest=new List<String>(plan); String kind=rest.remove(0); RtForm50 job=new RtForm50(tag,rest,kind);
  if(kind=='future') later(tag,rest);
  else if(kind=='schedule') { Datetime t=System.now().addSeconds(75); System.schedule(tag,t.format('s m H d M \'?\' yyyy'),job); }
  else if(kind=='queueable' || kind=='finalizer') System.enqueueJob(new RtLink50(tag,rest,kind));
  else Database.executeBatch(job);
 }
 @future global static void later(String tag, List<String> plan) { next(tag,plan); }
 global void execute(SchedulableContext c) { next(tag,plan); }
 global Iterable<Integer> start(Database.BatchableContext c) { if(at=='start') next(tag,plan); return new List<Integer>{1}; }
 global void execute(Database.BatchableContext c, List<Integer> l) { if(at=='batch') next(tag,plan); }
 global void finish(Database.BatchableContext c) { if(at=='finish') next(tag,plan); }
}
