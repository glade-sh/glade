public class HitQueue implements Queueable { Integer n; String text; public HitQueue(Integer size,String style) { n=size; text=style; }
public void execute(QueueableContext ctx) { Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(n,text);
        
        HitSeen.startHeap=start;
        HitSeen.kind='asyncCall';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows;
        String report=HitSeen.report(Limits.getHeapSize());
        insert new Contact(LastName='receipt',Description=report);
 }}
