public without sharing class RtJob68 implements Queueable, Database.Batchable<Integer> {
 String tag; public RtJob68(String t) { tag=t; }
 public Boolean again=false;
 public void execute(QueueableContext c) { if(again) System.enqueueJob(new RtJob68(tag)); else write(tag); }
 public Iterable<Integer> start(Database.BatchableContext c) { return new List<Integer>{1}; }
 public void execute(Database.BatchableContext c, List<Integer> l) { write(tag+'|batch'); }
 public void finish(Database.BatchableContext c) { write(tag+'|finish'); }
 @future public static void later(String t) { write(t); }
 static void write(String t) { Database.insert(new RtLog__c(Name=t,Text__c=RtMore68.all()),AccessLevel.SYSTEM_MODE); }
}
