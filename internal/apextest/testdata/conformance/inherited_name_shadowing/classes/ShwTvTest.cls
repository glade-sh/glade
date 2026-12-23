@IsTest
private class ShwTvTest {
  @IsTest static void reads() {
    ShwKTvS a = new ShwKTvS();
    String s = a.pubinst;
    Integer n = ShwKTvS.pubInst;
    System.assertEquals('top.inst|4', s + '|' + n);
  }
}
