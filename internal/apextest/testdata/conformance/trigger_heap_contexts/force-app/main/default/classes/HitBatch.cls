public class HitBatch implements Database.Batchable<Integer> { Integer n; String text; public HitBatch(Integer size,String style) { n=size; text=style; }
public Iterable<Integer> start(Database.BatchableContext ctx) { return new List<Integer>{1}; } public void execute(Database.BatchableContext ctx,List<Integer> scope) { Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(n,text);
        
        HitSeen.startHeap=start;
        HitSeen.kind='asyncCall';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows;
        String report=HitSeen.report(Limits.getHeapSize());
        insert new Contact(LastName='receipt',Description=report);
 } public void finish(Database.BatchableContext ctx) {}}
