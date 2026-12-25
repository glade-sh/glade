public class BatObjectObjectFirst implements Database.Batchable<Object> {
    public Iterable<Object> start(Database.BatchableContext c) { return new List<Object>{ 'x' }; }
    public void execute(Database.BatchableContext c, List<Object> scope) { BatRun.markText(scope, 'object'); }
    public void execute(Database.BatchableContext c, List<String> scope) { BatRun.markText(scope, 'string'); }
    public void finish(Database.BatchableContext c) { }
}
