@IsTest
private class OwnTest {
  @IsTest static void runs() {
    fern__Thing__c row = new fern__Thing__c(Name = 'a', fern__Code__c = 'b');
    System.assertEquals('b', row.Code__c);
    System.assertEquals(4, Own.four());
  }
}
