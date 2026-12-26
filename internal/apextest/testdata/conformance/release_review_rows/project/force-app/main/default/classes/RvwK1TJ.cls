@IsTest
public class RvwK1TJ implements Database.Batchable<SObject>, Database.Stateful {
        String tag; Set<String> keys;
        public RvwK1TJ(String tag, Set<String> keys) { this.tag = tag; this.keys = keys; }
        public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{ new Account(Name = 'x') }; }
        public void execute(Database.BatchableContext c, List<SObject> scope) {
            RvwLog.put(tag + ':job keys=' + String.valueOf(keys) + ' size=' + keys.size());
        }
        public void finish(Database.BatchableContext c) {}
}
