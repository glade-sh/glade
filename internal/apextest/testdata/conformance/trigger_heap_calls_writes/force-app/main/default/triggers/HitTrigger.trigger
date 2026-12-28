trigger HitTrigger on Account (before insert, after insert, before update, after update) {
    Integer now=Limits.getHeapSize();
    if(HitSeen.active) {
        HitSeen.figures.add(now);
        HitSeen.calls.add((Trigger.isBefore ? 'b' : 'a') + Trigger.new.size());
        if(Trigger.isBefore && HitSeen.action!=null) {
            Integer x0=Limits.getHeapSize();
            Integer x1;
            Integer x2;
            if(HitSeen.action=='description') {
                Trigger.new[0].Description='x';
                x1=Limits.getHeapSize();
                Trigger.new[0].Description='x'.repeat(30001);
                x2=Limits.getHeapSize();
            } else if(HitSeen.action=='number') {
                Trigger.new[0].NumberOfEmployees=1;
                x1=Limits.getHeapSize();
                Trigger.new[0].NumberOfEmployees=30001;
                x2=Limits.getHeapSize();
            } else if(HitSeen.action=='existing') {
                Trigger.new[0].Name='x';
                x1=Limits.getHeapSize();
                Trigger.new[0].Name='x'.repeat(100);
                x2=Limits.getHeapSize();
            } else if(HitSeen.action=='allRows') {
                for(Account r:Trigger.new) r.Description='x';
                x1=Limits.getHeapSize();
                Integer i=1000;
                for(Account r:Trigger.new) r.Description=String.valueOf(i++).repeat(25);
                x2=Limits.getHeapSize();
            } else if(HitSeen.action=='pressure' || HitSeen.action=='baseline') {
                String s0='a'.repeat(5000000);
                String s1='b'.repeat(5000000);
                String s2='c'.repeat(5000000);
                String s3='d'.repeat(5000000);
                String s4='e'.repeat(5000000);
                String s5='f'.repeat(5000000);
                String s6='g'.repeat(5000000);
                String s7='h'.repeat(5000000);
                String s8='i'.repeat(5000000);
                String s9='j'.repeat(5000000);
                String s10='k'.repeat(2400000);

                x1=Limits.getHeapSize();
                if(HitSeen.action=='pressure') Trigger.new[0].Description='x'.repeat(30001);
                x2=Limits.getHeapSize();
                System.assertEquals(52400000,s0.length()+s1.length()+s2.length()+s3.length()+s4.length()+s5.length()+s6.length()+s7.length()+s8.length()+s9.length()+s10.length());
            } else {
                x1=Limits.getHeapSize();
                x2=Limits.getHeapSize();
            }
            HitSeen.writes.addAll(new List<Integer>{x0,x1,x2});
        }
    }
}
