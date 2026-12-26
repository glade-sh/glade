trigger TmdClsQueue on Account (before insert) {
  if (Trigger.new[0].Name != 'clsQueue') return;
  class Job implements Queueable { public void execute(QueueableContext c) { insert new Contact(LastName = 'job'); } } System.enqueueJob(new Job()); Trigger.new[0].Description = 'queued';
}
