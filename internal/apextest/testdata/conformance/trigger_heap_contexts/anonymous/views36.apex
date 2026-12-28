String output='';
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|retainupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|retainupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|retainupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|retainupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|nothinginsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|nothinginsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|nothinginsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|nothinginsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|nothingupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|nothingupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|nothingupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|nothingupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
System.assert(false,output);
