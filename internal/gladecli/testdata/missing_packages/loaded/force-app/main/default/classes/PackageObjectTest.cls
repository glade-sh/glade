@IsTest
private class PackageObjectTest {
  @IsTest static void runs() {
    System.assertEquals(3, PackageObject.three());
  }
}
