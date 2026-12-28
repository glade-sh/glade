String output='';
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|firstRowupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|firstRowupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|firstRowupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|firstRowupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|oldMapinsert1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|oldMapinsert1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|oldMapinsert200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; output+='|oldMapinsert200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|oldMapupdate1none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|oldMapupdate1own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|oldMapupdate200none|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
{ Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; output+='|oldMapupdate200own|'+HitSeen.report(Limits.getHeapSize()); HitSeen.inside.clear(); HitSeen.figures.clear(); HitSeen.entry=null; HitSeen.keptHeap=null; HitSeen.kept=null; }
System.assert(false,output);
