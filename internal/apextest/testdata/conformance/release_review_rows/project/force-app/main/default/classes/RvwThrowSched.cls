public class RvwThrowSched implements Schedulable {
    Id u;
    public RvwThrowSched(Id u) { this.u = u; }
    public void execute(SchedulableContext c) { Database.executeBatch(new RvwThrowBatch(u, false)); }
}
