@IsTest
public class RvwK3cTJ implements Database.Batchable<SObject>, Database.Stateful {
        List<Integer> a; List<Long> b;
        public RvwK3cTJ() { a = new List<Integer>{ 1 }; b = (List<Long>)(Object) a; }
        public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{ new Account(Name = 'x') }; }
        public void execute(Database.BatchableContext c, List<SObject> scope) {
            try {
                b.add(2L);
                RvwLog.put('job ok a=' + a.size() + ' b=' + b.size() + ' a=' + String.valueOf(a) + ' b=' + String.valueOf(b));
            } catch (Exception e) {
                RvwLog.put('job ex ' + e.getTypeName() + ': ' + e.getMessage() + ' a=' + a.size() + ' b=' + b.size());
            }
        }
        public void finish(Database.BatchableContext c) {}
}
