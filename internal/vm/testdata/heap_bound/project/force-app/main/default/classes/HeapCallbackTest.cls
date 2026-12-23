@IsTest
private class HeapCallbackTest {
    @IsTest static void exc() { HeapCallbackHolder h = new HeapCallbackHolder(); for (Integer i = 0; i < 60; i++) { h.exc(i); } }
    @IsTest static void sorting() { HeapCallbackHolder h = new HeapCallbackHolder(); for (Integer i = 0; i < 40; i++) { h.sorting(i); } }
    @IsTest static void hashing() { HeapCallbackHolder h = new HeapCallbackHolder(); for (Integer i = 0; i < 30; i++) { h.hashing(i); } }
    @IsTest static void sobjectNative() { HeapCallbackHolder h = new HeapCallbackHolder(); for (Integer i = 0; i < 60; i++) { h.sobjectNative(i); } }
    @IsTest static void dmlWithTrigger() {
        HeapNativeHolder h = new HeapNativeHolder();
        for (Integer i = 0; i < 6; i++) {
            Account a = new Account(Name = 'ctl' + i);
            insert a;
            h.ctl = new ApexPages.StandardController(a);
            h.acct = a;
            h.controller(i);
        }
    }
}
