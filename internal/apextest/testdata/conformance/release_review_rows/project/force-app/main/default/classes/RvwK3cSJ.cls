@IsTest
public class RvwK3cSJ implements Schedulable {
        List<Integer> a; List<Long> b;
        public RvwK3cSJ() { a = new List<Integer>{ 1 }; b = (List<Long>)(Object) a; }
        public void execute(SchedulableContext c) {
            try {
                b.add(2L);
                RvwLog.put('job ok a=' + a.size() + ' b=' + b.size() + ' a=' + String.valueOf(a) + ' b=' + String.valueOf(b));
            } catch (Exception e) {
                RvwLog.put('job ex ' + e.getTypeName() + ': ' + e.getMessage() + ' a=' + a.size() + ' b=' + b.size());
            }
        }
}
