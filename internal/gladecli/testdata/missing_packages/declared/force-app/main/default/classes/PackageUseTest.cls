@IsTest
private class PackageUseTest {
  @IsTest static void runs() {
    System.assertEquals(2, PackageUse.two());
  }
}
