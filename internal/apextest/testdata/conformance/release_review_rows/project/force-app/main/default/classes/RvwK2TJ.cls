@IsTest
public class RvwK2TJ implements Database.Batchable<SObject>, Database.Stateful {
        Map<String, Integer> m; Set<String> keys;
        public RvwK2TJ(Map<String, Integer> m, Set<String> keys) { this.m = m; this.keys = keys; }
        public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{ new Account(Name = 'x') }; }
        public void execute(Database.BatchableContext c, List<SObject> scope) {
            String before = String.valueOf(keys);
            m.put('c', 3);
            RvwLog.put('job before=' + before + ' after=' + String.valueOf(keys) + ' mkeys=' + String.valueOf(m.keySet()) + ' has=' + keys.contains('c'));
        }
        public void finish(Database.BatchableContext c) {}
}
