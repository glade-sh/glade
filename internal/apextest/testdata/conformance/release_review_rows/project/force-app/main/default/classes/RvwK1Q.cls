@IsTest
public class RvwK1Q {
    public class J implements Queueable {
        String tag; Set<String> keys;
        public J(String tag, Set<String> keys) { this.tag = tag; this.keys = keys; }
        public void execute(QueueableContext c) {
            RvwLog.put(tag + ':job keys=' + String.valueOf(keys) + ' size=' + keys.size());
        }
    }
    @IsTest static void run() {
        Map<String, Integer> p = new Map<String, Integer>{ 'a' => 1 };
        Map<String, Integer> r = new Map<String, Integer>{ 'a' => 1 };
        Test.startTest();
        System.enqueueJob(new J('put', p.keySet()));
        p.put('b', 2);
        System.enqueueJob(new J('remove', r.keySet()));
        r.remove('a');
        Test.stopTest();
        System.assert(false, 'OBS ' + RvwLog.dump());
    }
}
