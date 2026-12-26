public class FwjQueue implements Queueable { String name; public FwjQueue(String n) { name = n; } public void execute(QueueableContext c) { FwjLog.act(name); } }
