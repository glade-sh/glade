public class FeJob implements Queueable { String t; public FeJob(String t) { this.t = t; } public void execute(QueueableContext c) { insert new FeSay__c(Name = 'job', Text__c = t); } }
