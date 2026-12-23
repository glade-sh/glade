@IsTest
private class RtStkTest49 {
  @IsTest static void stickyDescribeInTest49() {
    // A 68.0 class describes RT, then a 49.0 class describes it, inside a
    // 49.0 test method. HEAD value. Passed: Salesforce agrees with HEAD.
    // Failed: it does not (merge base gives 't avail=true|true').
    String v = 't avail=' + RtMix68.avail() + '|' + RtMix49.avail();
    System.assertEquals('t avail=false|false', v);
  }
}
