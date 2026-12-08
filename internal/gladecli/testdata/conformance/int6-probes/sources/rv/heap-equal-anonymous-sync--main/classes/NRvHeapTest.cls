@IsTest
private class NRvHeapTest {
    @IsTest
    static void shareSync() {
        NRvHeap.run(1, 'istest');
    }

    @IsTest
    static void shareAsync() {
        Test.startTest();
        NRvHeap.enqueue(1);
        Test.stopTest();
    }

    @IsTest
    static void equalSync() {
        NRvHeap.run(2, 'istest');
    }

    @IsTest
    static void equalAsync() {
        Test.startTest();
        NRvHeap.enqueue(2);
        Test.stopTest();
    }

    @IsTest
    static void substringSync() {
        NRvHeap.run(3, 'istest');
    }

    @IsTest
    static void substringAsync() {
        Test.startTest();
        NRvHeap.enqueue(3);
        Test.stopTest();
    }

    @IsTest
    static void staticAsync() {
        Test.startTest();
        NRvHeap.enqueue(4);
        Test.stopTest();
    }
}
