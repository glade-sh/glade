@IsTest
public class RvwK1SJ implements Schedulable {
        String tag; Set<String> keys;
        public RvwK1SJ(String tag, Set<String> keys) { this.tag = tag; this.keys = keys; }
        public void execute(SchedulableContext c) {
            RvwLog.put(tag + ':job keys=' + String.valueOf(keys) + ' size=' + keys.size());
        }
}
