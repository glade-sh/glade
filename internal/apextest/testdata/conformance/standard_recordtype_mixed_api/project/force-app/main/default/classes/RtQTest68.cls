@IsTest
private class RtQTest68 {
  @IsTest static void queueable49FromTest68() {
    Test.startTest();
    System.enqueueJob(new RtQ49());
    Test.stopTest();
    // HEAD value. Passed: Salesforce agrees with HEAD. Failed: it does not
    // (merge base gives 'q avail=true').
    System.assertEquals('q avail=false', [SELECT Title FROM Contact WHERE LastName='qprobe'][0].Title);
  }
}
