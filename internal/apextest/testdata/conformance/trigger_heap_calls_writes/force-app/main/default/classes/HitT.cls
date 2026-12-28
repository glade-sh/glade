@IsTest private class HitT {
    @IsTest static void controlstaticCall() {
        System.assert(HitRows.run(1,'none').startsWith('H|')); System.assertEquals(2,HitSeen.figures.size());
    }
    @IsTest static void controlinstanceCall() {
        System.assert(new HitRows().instanceSave(1,'none').startsWith('H|')); System.assertEquals(2,HitSeen.figures.size());
    }
    @IsTest static void controlsharingCall() {
        System.assert(HitShared.run(1,'none').startsWith('H|')); System.assertEquals(2,HitSeen.figures.size());
    }
    @IsTest static void controltwoDeep() {
        System.assert(HitRows.relay(1,'none').startsWith('H|')); System.assertEquals(2,HitSeen.figures.size());
    }
    @IsTest static void staticCall1none() {
        System.assert(false,HitRows.run(1,'none'));
    }
    @IsTest static void instanceCall1none() {
        System.assert(false,new HitRows().instanceSave(1,'none'));
    }
    @IsTest static void sharingCall1none() {
        System.assert(false,HitShared.run(1,'none'));
    }
    @IsTest static void twoDeep1none() {
        System.assert(false,HitRows.relay(1,'none'));
    }
    @IsTest static void staticCall1own() {
        System.assert(false,HitRows.run(1,'own'));
    }
    @IsTest static void instanceCall1own() {
        System.assert(false,new HitRows().instanceSave(1,'own'));
    }
    @IsTest static void sharingCall1own() {
        System.assert(false,HitShared.run(1,'own'));
    }
    @IsTest static void twoDeep1own() {
        System.assert(false,HitRows.relay(1,'own'));
    }
    @IsTest static void staticCall200none() {
        System.assert(false,HitRows.run(200,'none'));
    }
    @IsTest static void instanceCall200none() {
        System.assert(false,new HitRows().instanceSave(200,'none'));
    }
    @IsTest static void sharingCall200none() {
        System.assert(false,HitShared.run(200,'none'));
    }
    @IsTest static void twoDeep200none() {
        System.assert(false,HitRows.relay(200,'none'));
    }
    @IsTest static void staticCall200own() {
        System.assert(false,HitRows.run(200,'own'));
    }
    @IsTest static void instanceCall200own() {
        System.assert(false,new HitRows().instanceSave(200,'own'));
    }
    @IsTest static void sharingCall200own() {
        System.assert(false,HitShared.run(200,'own'));
    }
    @IsTest static void twoDeep200own() {
        System.assert(false,HitRows.relay(200,'own'));
    }
}
