public class RvwSchedRun implements Schedulable {
    Id u; Id a; Boolean boom;
    public RvwSchedRun(Id u, Id a, Boolean boom) { this.u = u; this.a = a; this.boom = boom; }
    public void execute(SchedulableContext c) {
        String s = 'sched:who=' + RvwWho.who(u, a);
        RvwLog.put(s);
        if (boom) throw new RvwLog.BoomException('RVWRAN ' + s);
        Database.executeBatch(new RvwBatch(u, a, false));
    }
}
