String output='';
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|handlerinsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|handlerinsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|handlerinsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|handlerinsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|handlerupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|handlerupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|handlerupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|handlerupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|retaininsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|retaininsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|retaininsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|retaininsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
System.assert(false,output);
