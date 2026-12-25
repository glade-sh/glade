@IsTest
private class TwListT {
    @IsTest
    static void insert2t1c1Replace() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, false, 'replace'));
    }
    @IsTest
    static void insert201t200c1Replace() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, false, 'replace'));
    }
    @IsTest
    static void insert201t1c2Replace() {
        System.assert(false, TwRun.run('insert', 201, 1, 2, false, false, false, 'replace'));
    }
    @IsTest
    static void insert2t1c1AfterReplace() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, true, 'replace'));
    }
    @IsTest
    static void insert201t200c1AfterReplace() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, true, 'replace'));
    }
    @IsTest
    static void insert2t1c1Add() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, false, 'add'));
    }
    @IsTest
    static void insert201t200c1Add() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, false, 'add'));
    }
    @IsTest
    static void insert201t1c2Add() {
        System.assert(false, TwRun.run('insert', 201, 1, 2, false, false, false, 'add'));
    }
    @IsTest
    static void insert2t1c1AfterAdd() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, true, 'add'));
    }
    @IsTest
    static void insert201t200c1AfterAdd() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, true, 'add'));
    }
    @IsTest
    static void insert2t1c1Remove() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, false, 'remove'));
    }
    @IsTest
    static void insert201t200c1Remove() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, false, 'remove'));
    }
    @IsTest
    static void insert201t1c2Remove() {
        System.assert(false, TwRun.run('insert', 201, 1, 2, false, false, false, 'remove'));
    }
    @IsTest
    static void insert2t1c1AfterRemove() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, true, 'remove'));
    }
    @IsTest
    static void insert201t200c1AfterRemove() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, true, 'remove'));
    }
    @IsTest
    static void insert2t1c1Clear() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, false, 'clear'));
    }
    @IsTest
    static void insert201t200c1Clear() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, false, 'clear'));
    }
    @IsTest
    static void insert201t1c2Clear() {
        System.assert(false, TwRun.run('insert', 201, 1, 2, false, false, false, 'clear'));
    }
    @IsTest
    static void insert2t1c1AfterClear() {
        System.assert(false, TwRun.run('insert', 2, 1, 1, false, false, true, 'clear'));
    }
    @IsTest
    static void insert201t200c1AfterClear() {
        System.assert(false, TwRun.run('insert', 201, 200, 1, false, false, true, 'clear'));
    }
}
