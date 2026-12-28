@IsTest private class HitAsync {
    @IsTest static void asyncQueue1none() {
        Test.startTest(); System.enqueueJob(new HitQueue(1,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void controlQueue() {
        Test.startTest(); System.enqueueJob(new HitQueue(1,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(s.startsWith('H|'));
    }
    @IsTest static void asyncQueue1own() {
        Test.startTest(); System.enqueueJob(new HitQueue(1,'own')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void asyncQueue200none() {
        Test.startTest(); System.enqueueJob(new HitQueue(200,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void asyncQueue200own() {
        Test.startTest(); System.enqueueJob(new HitQueue(200,'own')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void asyncBatch1none() {
        Test.startTest(); Database.executeBatch(new HitBatch(1,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void controlBatch() {
        Test.startTest(); Database.executeBatch(new HitBatch(1,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(s.startsWith('H|'));
    }
    @IsTest static void asyncBatch1own() {
        Test.startTest(); Database.executeBatch(new HitBatch(1,'own')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void asyncBatch200none() {
        Test.startTest(); Database.executeBatch(new HitBatch(200,'none')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
    @IsTest static void asyncBatch200own() {
        Test.startTest(); Database.executeBatch(new HitBatch(200,'own')); Test.stopTest(); String s=[SELECT Description FROM Contact WHERE LastName='receipt' LIMIT 1].Description; System.assert(false,s);
    }
}
