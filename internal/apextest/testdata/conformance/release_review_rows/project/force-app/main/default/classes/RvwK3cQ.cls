@IsTest
public class RvwK3cQ {
    public class J implements Queueable {
        List<Integer> a; List<Long> b;
        public J() { a = new List<Integer>{ 1 }; b = (List<Long>)(Object) a; }
        public void execute(QueueableContext c) {
            try {
                b.add(2L);
                RvwLog.put('job ok a=' + a.size() + ' b=' + b.size() + ' a=' + String.valueOf(a) + ' b=' + String.valueOf(b));
            } catch (Exception e) {
                RvwLog.put('job ex ' + e.getTypeName() + ': ' + e.getMessage() + ' a=' + a.size() + ' b=' + b.size());
            }
        }
    }
    @IsTest static void run() {
        Test.startTest();
        System.enqueueJob(new J());
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
