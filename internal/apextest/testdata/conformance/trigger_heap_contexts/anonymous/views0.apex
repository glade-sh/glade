String output='';
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|mineinsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|mineinsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|mineinsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|mineinsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|mineupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|mineupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|mineupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|mineupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|firstRowinsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|firstRowinsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|firstRowinsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|firstRowinsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
System.assert(false,output);
