@IsTest
private class RtStkAsyncTest49 {
  @IsTest static void describeThenQueueable49() {
    // A 68.0 class describes RT in a 49.0 test, then Test.stopTest() runs a
    // 49.0 Queueable that describes RT. HEAD value. Passed: Salesforce agrees
    // with HEAD. Failed: it does not (merge base gives 'true|q avail=true').
    Boolean a = RtMix68.avail();
    Test.startTest();
    System.enqueueJob(new RtQ49());
    Test.stopTest();
    String v = a + '|' + [SELECT Title FROM Contact WHERE LastName='qprobe'][0].Title;
    System.assertEquals('false|q avail=false', v);
  }
}
