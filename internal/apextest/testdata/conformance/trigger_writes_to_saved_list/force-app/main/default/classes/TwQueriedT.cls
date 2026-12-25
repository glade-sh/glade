@IsTest
private class TwQueriedT {
    @IsTest
    static void queried2t1c1() {
        System.assert(false, TwRun.run('queried', 2, 1, 1, false, false, false, 'field'));
    }
    @IsTest
    static void queried200t199c1() {
        System.assert(false, TwRun.run('queried', 200, 199, 1, false, false, false, 'field'));
    }
    @IsTest
    static void queried201t200c1() {
        System.assert(false, TwRun.run('queried', 201, 200, 1, false, false, false, 'field'));
    }
    @IsTest
    static void queried201t1c1() {
        System.assert(false, TwRun.run('queried', 201, 1, 1, false, false, false, 'field'));
    }
    @IsTest
    static void queried201t1c2() {
        System.assert(false, TwRun.run('queried', 201, 1, 2, false, false, false, 'field'));
    }
    @IsTest
    static void queried201t200c2() {
        System.assert(false, TwRun.run('queried', 201, 200, 2, false, false, false, 'field'));
    }
    @IsTest
    static void queried2t1c1After() {
        System.assert(false, TwRun.run('queried', 2, 1, 1, false, false, true, 'field'));
    }
    @IsTest
    static void queried200t199c1After() {
        System.assert(false, TwRun.run('queried', 200, 199, 1, false, false, true, 'field'));
    }
    @IsTest
    static void queried201t200c1After() {
        System.assert(false, TwRun.run('queried', 201, 200, 1, false, false, true, 'field'));
    }
    @IsTest
    static void queried201t1c1After() {
        System.assert(false, TwRun.run('queried', 201, 1, 1, false, false, true, 'field'));
    }
    @IsTest
    static void queried201t1c2After() {
        System.assert(false, TwRun.run('queried', 201, 1, 2, false, false, true, 'field'));
    }
    @IsTest
    static void queried201t200c2After() {
        System.assert(false, TwRun.run('queried', 201, 200, 2, false, false, true, 'field'));
    }
}
