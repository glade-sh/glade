trigger HitTrigger on Account (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    Integer now=Limits.getHeapSize();
    if(HitSeen.active) {
        HitSeen.figures.add(now);
        if(Trigger.isBefore) {
            if(HitSeen.kind=='mine') {
                Integer x=Limits.getHeapSize();
                List<Account> mine=Trigger.new;
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='firstRow') {
                Integer x=Limits.getHeapSize();
                Account one=Trigger.new[0];
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='oldMap') {
                Integer x=Limits.getHeapSize();
                Map<Id,Account> old=Trigger.oldMap;
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='handler') {
                Integer x=Limits.getHeapSize();
                HitRows.handler(Trigger.new);
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='retain') {
                Integer x=Limits.getHeapSize();
                HitRows.retain(Trigger.new);
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='flag') {
                Integer x=Limits.getHeapSize();
                Integer count=HitFlag.records.size();
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='bare') {
                Integer x=Limits.getHeapSize();
                Integer count=HitBare.records.size();
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='nothing') {
                Integer x=Limits.getHeapSize();
                
                Integer y=Limits.getHeapSize();
                HitSeen.inside.add(x);
                HitSeen.inside.add(y);
            }
            if(HitSeen.kind=='nested') {
                List<Contact> children=new List<Contact>();
                for(Account row:Trigger.new) children.add(new Contact(LastName=row.Name,Description=row.Description));
                insert children;
            }
        }
    }
}

