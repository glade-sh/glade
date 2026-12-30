public class RtQueue implements Queueable {
    public Map<RtKey, String> m = new Map<RtKey, String>(); public Set<RtKey> set1 = new Set<RtKey>(); public RtKey one; public Integer left; public String caller;
    public RtQueue(Integer left) { this.left = left; for (String k : new List<String>{ 'a', 'b', 'c' }) { RtKey x = new RtKey(k); if (one == null) one = x; m.put(x, k); set1.add(x); } caller = 'filled ' + RtKey.now(); }
    public void execute(QueueableContext c) {
        String s = 'start ' + RtKey.now(); s += ' | size ' + m.size() + ' ' + RtKey.now(); Boolean b = m.containsKey(new RtKey('a')); s += ' | containsKey ' + b + ' ' + RtKey.now(); b = set1.contains(new RtKey('b')); s += ' | set contains ' + b + ' ' + RtKey.now(); s += ' | same object ' + m.containsKey(one) + ' ' + RtKey.now();
        if (left > 0) { left--; System.enqueueJob(this); s += ' | enqueue again ' + RtKey.now(); }
        insert new RtObj__c(Name = 'queue' + left, Say__c = caller + ' || ' + s);
    }
}
