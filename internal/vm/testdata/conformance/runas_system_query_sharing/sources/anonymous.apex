System.runAs(new User(Id=UserInfo.getUserId())) {
    System.debug(Database.query('SELECT Id FROM CapturePrivate__c', AccessLevel.SYSTEM_MODE).size());
}
