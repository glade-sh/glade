public class BatStringStringFirst implements Database.Batchable<String> {
    public Iterable<String> start(Database.BatchableContext c) { return new List<String>{ 'x' }; }
    public void execute(Database.BatchableContext c, List<String> scope) { BatRun.markText(scope, 'string'); }
    public void execute(Database.BatchableContext c, List<Object> scope) { BatRun.markText(scope, 'object'); }
    public void finish(Database.BatchableContext c) { }
}
