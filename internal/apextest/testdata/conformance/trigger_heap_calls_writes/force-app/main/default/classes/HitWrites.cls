@IsTest private class HitWrites {
    @IsTest static void insertnothing1none() {
        System.assert(false,HitRows.change(1,'none','nothing',false));
    }
    @IsTest static void insertnothing1own() {
        System.assert(false,HitRows.change(1,'own','nothing',false));
    }
    @IsTest static void insertnothing200none() {
        System.assert(false,HitRows.change(200,'none','nothing',false));
    }
    @IsTest static void insertnothing200own() {
        System.assert(false,HitRows.change(200,'own','nothing',false));
    }
    @IsTest static void controlinsertnothing() {
        HitRows.change(1,'none','nothing',false); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void insertdescription1none() {
        System.assert(false,HitRows.change(1,'none','description',false));
    }
    @IsTest static void insertdescription1own() {
        System.assert(false,HitRows.change(1,'own','description',false));
    }
    @IsTest static void insertdescription200none() {
        System.assert(false,HitRows.change(200,'none','description',false));
    }
    @IsTest static void insertdescription200own() {
        System.assert(false,HitRows.change(200,'own','description',false));
    }
    @IsTest static void controlinsertdescription() {
        HitRows.change(1,'none','description',false); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void insertnumber1none() {
        System.assert(false,HitRows.change(1,'none','number',false));
    }
    @IsTest static void insertnumber1own() {
        System.assert(false,HitRows.change(1,'own','number',false));
    }
    @IsTest static void insertnumber200none() {
        System.assert(false,HitRows.change(200,'none','number',false));
    }
    @IsTest static void insertnumber200own() {
        System.assert(false,HitRows.change(200,'own','number',false));
    }
    @IsTest static void controlinsertnumber() {
        HitRows.change(1,'none','number',false); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void insertexisting1none() {
        System.assert(false,HitRows.change(1,'none','existing',false));
    }
    @IsTest static void insertexisting1own() {
        System.assert(false,HitRows.change(1,'own','existing',false));
    }
    @IsTest static void insertexisting200none() {
        System.assert(false,HitRows.change(200,'none','existing',false));
    }
    @IsTest static void insertexisting200own() {
        System.assert(false,HitRows.change(200,'own','existing',false));
    }
    @IsTest static void controlinsertexisting() {
        HitRows.change(1,'none','existing',false); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void insertallRows1none() {
        System.assert(false,HitRows.change(1,'none','allRows',false));
    }
    @IsTest static void insertallRows1own() {
        System.assert(false,HitRows.change(1,'own','allRows',false));
    }
    @IsTest static void insertallRows200none() {
        System.assert(false,HitRows.change(200,'none','allRows',false));
    }
    @IsTest static void insertallRows200own() {
        System.assert(false,HitRows.change(200,'own','allRows',false));
    }
    @IsTest static void controlinsertallRows() {
        HitRows.change(1,'none','allRows',false); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void insertbaseline1none() {
        System.assert(false,HitRows.change(1,'none','baseline',false));
    }
    @IsTest static void insertbaseline1own() {
        System.assert(false,HitRows.change(1,'own','baseline',false));
    }
    @IsTest static void insertbaseline200none() {
        System.assert(false,HitRows.change(200,'none','baseline',false));
    }
    @IsTest static void insertbaseline200own() {
        System.assert(false,HitRows.change(200,'own','baseline',false));
    }
    @IsTest static void insertpressure1none() {
        System.assert(false,HitRows.change(1,'none','pressure',false));
    }
    @IsTest static void insertpressure1own() {
        System.assert(false,HitRows.change(1,'own','pressure',false));
    }
    @IsTest static void insertpressure200none() {
        System.assert(false,HitRows.change(200,'none','pressure',false));
    }
    @IsTest static void insertpressure200own() {
        System.assert(false,HitRows.change(200,'own','pressure',false));
    }
    @IsTest static void updatenothing1none() {
        System.assert(false,HitRows.change(1,'none','nothing',true));
    }
    @IsTest static void updatenothing1own() {
        System.assert(false,HitRows.change(1,'own','nothing',true));
    }
    @IsTest static void updatenothing200none() {
        System.assert(false,HitRows.change(200,'none','nothing',true));
    }
    @IsTest static void updatenothing200own() {
        System.assert(false,HitRows.change(200,'own','nothing',true));
    }
    @IsTest static void controlupdatenothing() {
        HitRows.change(1,'none','nothing',true); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void updatedescription1none() {
        System.assert(false,HitRows.change(1,'none','description',true));
    }
    @IsTest static void updatedescription1own() {
        System.assert(false,HitRows.change(1,'own','description',true));
    }
    @IsTest static void updatedescription200none() {
        System.assert(false,HitRows.change(200,'none','description',true));
    }
    @IsTest static void updatedescription200own() {
        System.assert(false,HitRows.change(200,'own','description',true));
    }
    @IsTest static void controlupdatedescription() {
        HitRows.change(1,'none','description',true); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void updatenumber1none() {
        System.assert(false,HitRows.change(1,'none','number',true));
    }
    @IsTest static void updatenumber1own() {
        System.assert(false,HitRows.change(1,'own','number',true));
    }
    @IsTest static void updatenumber200none() {
        System.assert(false,HitRows.change(200,'none','number',true));
    }
    @IsTest static void updatenumber200own() {
        System.assert(false,HitRows.change(200,'own','number',true));
    }
    @IsTest static void controlupdatenumber() {
        HitRows.change(1,'none','number',true); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void updateexisting1none() {
        System.assert(false,HitRows.change(1,'none','existing',true));
    }
    @IsTest static void updateexisting1own() {
        System.assert(false,HitRows.change(1,'own','existing',true));
    }
    @IsTest static void updateexisting200none() {
        System.assert(false,HitRows.change(200,'none','existing',true));
    }
    @IsTest static void updateexisting200own() {
        System.assert(false,HitRows.change(200,'own','existing',true));
    }
    @IsTest static void controlupdateexisting() {
        HitRows.change(1,'none','existing',true); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void updateallRows1none() {
        System.assert(false,HitRows.change(1,'none','allRows',true));
    }
    @IsTest static void updateallRows1own() {
        System.assert(false,HitRows.change(1,'own','allRows',true));
    }
    @IsTest static void updateallRows200none() {
        System.assert(false,HitRows.change(200,'none','allRows',true));
    }
    @IsTest static void updateallRows200own() {
        System.assert(false,HitRows.change(200,'own','allRows',true));
    }
    @IsTest static void controlupdateallRows() {
        HitRows.change(1,'none','allRows',true); System.assertEquals(3,HitSeen.writes.size());
    }
    @IsTest static void updatebaseline1none() {
        System.assert(false,HitRows.change(1,'none','baseline',true));
    }
    @IsTest static void updatebaseline1own() {
        System.assert(false,HitRows.change(1,'own','baseline',true));
    }
    @IsTest static void updatebaseline200none() {
        System.assert(false,HitRows.change(200,'none','baseline',true));
    }
    @IsTest static void updatebaseline200own() {
        System.assert(false,HitRows.change(200,'own','baseline',true));
    }
    @IsTest static void updatepressure1none() {
        System.assert(false,HitRows.change(1,'none','pressure',true));
    }
    @IsTest static void updatepressure1own() {
        System.assert(false,HitRows.change(1,'own','pressure',true));
    }
    @IsTest static void updatepressure200none() {
        System.assert(false,HitRows.change(200,'none','pressure',true));
    }
    @IsTest static void updatepressure200own() {
        System.assert(false,HitRows.change(200,'own','pressure',true));
    }
}
