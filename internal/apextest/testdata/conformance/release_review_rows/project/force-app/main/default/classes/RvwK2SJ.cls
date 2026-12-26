@IsTest
public class RvwK2SJ implements Schedulable {
        Map<String, Integer> m; Set<String> keys;
        public RvwK2SJ(Map<String, Integer> m, Set<String> keys) { this.m = m; this.keys = keys; }
        public void execute(SchedulableContext c) {
            String before = String.valueOf(keys);
            m.put('c', 3);
            RvwLog.put('job before=' + before + ' after=' + String.valueOf(keys) + ' mkeys=' + String.valueOf(m.keySet()) + ' has=' + keys.contains('c'));
        }
}
