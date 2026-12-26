@IsTest
public class RvwK2Q {
    public class J implements Queueable {
        Map<String, Integer> m; Set<String> keys;
        public J(Map<String, Integer> m, Set<String> keys) { this.m = m; this.keys = keys; }
        public void execute(QueueableContext c) {
            String before = String.valueOf(keys);
            m.put('c', 3);
            RvwLog.put('job before=' + before + ' after=' + String.valueOf(keys) + ' mkeys=' + String.valueOf(m.keySet()) + ' has=' + keys.contains('c'));
        }
    }
    @IsTest static void run() {
        Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        System.enqueueJob(new J(m, m.keySet()));
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
