@IsTest
public class RvwK3dSJ implements Schedulable {
        List<Integer> a; List<Long> b;
        public RvwK3dSJ() { a = new List<Integer>{ 1 }; b = a; }
        public void execute(SchedulableContext c) {
            try {
                b.add(2L);
                RvwLog.put('job ok a=' + a.size() + ' b=' + b.size() + ' a=' + String.valueOf(a) + ' b=' + String.valueOf(b));
            } catch (Exception e) {
                RvwLog.put('job ex ' + e.getTypeName() + ': ' + e.getMessage() + ' a=' + a.size() + ' b=' + b.size());
            }
        }
}
