@IsTest
private class BrokenTest {
  @IsTest static void runs() {
    Broken.uses();
  }
}
