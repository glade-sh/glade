public class RvwThrowBatch implements Database.Batchable<SObject> {
    Id u; Boolean inStart;
    public RvwThrowBatch(Id u, Boolean inStart) { this.u = u; this.inStart = inStart; }
    public Iterable<SObject> start(Database.BatchableContext c) {
        if (inStart) throw new SeenException(UserInfo.getUserId() == u ? 'as user' : 'as runner');
        return new List<SObject>{ new Account(Name = 'x') };
    }
    public void execute(Database.BatchableContext c, List<SObject> scope) { throw new SeenException(UserInfo.getUserId() == u ? 'as user' : 'as runner'); }
    public void finish(Database.BatchableContext c) {}
}
