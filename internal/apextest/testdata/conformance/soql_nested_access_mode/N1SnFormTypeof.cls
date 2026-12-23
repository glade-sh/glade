@IsTest
private class N1SnFormTypeof {
  @IsTest static void run() {
    List<Event> a =
      [SELECT TYPEOF What WHEN Missing__c THEN Phone ELSE Name END FROM Event WHERE FORMULA('DurationInMinutes - DurationInMinutes') > 5];
    System.assert(false, 'OBS|ok');
  }
}
