@IsTest
private class TwPartialT {
    @IsTest
    static void insert2t1c1Partial() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void insert201t200c1Partial() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, true, false, false, 'field'));
    }
    @IsTest
    static void insert201t1c1Partial() {
        System.assert(false, TwRun.run('insert', 201, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void insert2t1c1PartialRefused() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void insert201t200c1PartialRefused() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, true, true, false, 'field'));
    }
    @IsTest
    static void insert201t1c1PartialRefused() {
        System.assert(false, TwRun.run('insert', 201, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void update2t1c1Partial() {
        System.assert(false, TwRun.run('update', 2, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void update201t200c1Partial() {
        System.assert(false, TwRun.run('update', 201, 200, 1, true, false, false, 'field'));
    }
    @IsTest
    static void update201t1c1Partial() {
        System.assert(false, TwRun.run('update', 201, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void update2t1c1PartialRefused() {
        System.assert(false, TwRun.run('update', 2, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void update201t200c1PartialRefused() {
        System.assert(false, TwRun.run('update', 201, 200, 1, true, true, false, 'field'));
    }
    @IsTest
    static void update201t1c1PartialRefused() {
        System.assert(false, TwRun.run('update', 201, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void upsert2t1c1Partial() {
        System.assert(false, TwRun.run('upsert', 2, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void upsert201t200c1Partial() {
        System.assert(false, TwRun.run('upsert', 201, 200, 1, true, false, false, 'field'));
    }
    @IsTest
    static void upsert201t1c1Partial() {
        System.assert(false, TwRun.run('upsert', 201, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void upsert2t1c1PartialRefused() {
        System.assert(false, TwRun.run('upsert', 2, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void upsert201t200c1PartialRefused() {
        System.assert(false, TwRun.run('upsert', 201, 200, 1, true, true, false, 'field'));
    }
    @IsTest
    static void upsert201t1c1PartialRefused() {
        System.assert(false, TwRun.run('upsert', 201, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void queried2t1c1Partial() {
        System.assert(false, TwRun.run('queried', 2, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void queried201t200c1Partial() {
        System.assert(false, TwRun.run('queried', 201, 200, 1, true, false, false, 'field'));
    }
    @IsTest
    static void queried201t1c1Partial() {
        System.assert(false, TwRun.run('queried', 201, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void queried2t1c1PartialRefused() {
        System.assert(false, TwRun.run('queried', 2, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void queried201t200c1PartialRefused() {
        System.assert(false, TwRun.run('queried', 201, 200, 1, true, true, false, 'field'));
    }
    @IsTest
    static void queried201t1c1PartialRefused() {
        System.assert(false, TwRun.run('queried', 201, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void delete2t1c1Partial() {
        System.assert(false, TwRun.run('delete', 2, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void delete201t200c1Partial() {
        System.assert(false, TwRun.run('delete', 201, 200, 1, true, false, false, 'field'));
    }
    @IsTest
    static void delete201t1c1Partial() {
        System.assert(false, TwRun.run('delete', 201, 1, 1, true, false, false, 'field'));
    }
    @IsTest
    static void delete2t1c1PartialRefused() {
        System.assert(false, TwRun.run('delete', 2, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void delete201t200c1PartialRefused() {
        System.assert(false, TwRun.run('delete', 201, 200, 1, true, true, false, 'field'));
    }
    @IsTest
    static void delete201t1c1PartialRefused() {
        System.assert(false, TwRun.run('delete', 201, 1, 1, true, true, false, 'field'));
    }
    @IsTest
    static void insert2t1c1PartialRefusedAfter() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, true, true, true, 'field'));
    }
    @IsTest
    static void insert201t200c1PartialRefusedAfter() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, true, true, true, 'field'));
    }
    @IsTest
    static void insert201t1c1PartialRefusedAfter() {
        System.assert(false, TwRun.run('insert', 201, 1, 1, true, true, true, 'field'));
    }
    @IsTest
    static void insert2t0c1PartialRefused() {
        System.assert(false, TwRun.run('insert', 2, 0, 1, true, true, false, 'field'));
    }
    @IsTest
    static void queried2t0c1PartialRefused() {
        System.assert(false, TwRun.run('queried', 2, 0, 1, true, true, false, 'field'));
    }
    @IsTest
    static void insert2t1c1Refused() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, true, false, 'field'));
    }
    @IsTest
    static void insert201t200c1Refused() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, true, false, 'field'));
    }
    @IsTest
    static void update2t1c1Refused() {
        System.assert(false, TwRun.run('update', 2, 1, 1, false, true, false, 'field'));
    }
    @IsTest
    static void update201t200c1Refused() {
        System.assert(false, TwRun.run('update', 201, 200, 1, false, true, false, 'field'));
    }
}
