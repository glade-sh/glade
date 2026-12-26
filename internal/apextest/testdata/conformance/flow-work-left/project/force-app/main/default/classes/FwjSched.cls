public class FwjSched implements Schedulable { String name; public FwjSched(String n) { name = n; } public void execute(SchedulableContext c) { FwjLog.act(name); } }
