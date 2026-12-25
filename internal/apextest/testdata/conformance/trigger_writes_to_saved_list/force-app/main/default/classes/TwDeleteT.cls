@IsTest
private class TwDeleteT {
    @IsTest
    static void delete2t1c1() {
        System.assert(false, TwRun.run('delete', 2, 1, 1, false, false, false, 'field'));
    }
    @IsTest
    static void delete200t199c1() {
        System.assert(false, TwRun.run('delete', 200, 199, 1, false, false, false, 'field'));
    }
    @IsTest
    static void delete201t200c1() {
        System.assert(false, TwRun.run('delete', 201, 200, 1, false, false, false, 'field'));
    }
    @IsTest
    static void delete201t1c1() {
        System.assert(false, TwRun.run('delete', 201, 1, 1, false, false, false, 'field'));
    }
    @IsTest
    static void delete201t1c2() {
        System.assert(false, TwRun.run('delete', 201, 1, 2, false, false, false, 'field'));
    }
    @IsTest
    static void delete201t200c2() {
        System.assert(false, TwRun.run('delete', 201, 200, 2, false, false, false, 'field'));
    }
    @IsTest
    static void delete2t1c1After() {
        System.assert(false, TwRun.run('delete', 2, 1, 1, false, false, true, 'field'));
    }
    @IsTest
    static void delete200t199c1After() {
        System.assert(false, TwRun.run('delete', 200, 199, 1, false, false, true, 'field'));
    }
    @IsTest
    static void delete201t200c1After() {
        System.assert(false, TwRun.run('delete', 201, 200, 1, false, false, true, 'field'));
    }
    @IsTest
    static void delete201t1c1After() {
        System.assert(false, TwRun.run('delete', 201, 1, 1, false, false, true, 'field'));
    }
    @IsTest
    static void delete201t1c2After() {
        System.assert(false, TwRun.run('delete', 201, 1, 2, false, false, true, 'field'));
    }
    @IsTest
    static void delete201t200c2After() {
        System.assert(false, TwRun.run('delete', 201, 200, 2, false, false, true, 'field'));
    }
}
