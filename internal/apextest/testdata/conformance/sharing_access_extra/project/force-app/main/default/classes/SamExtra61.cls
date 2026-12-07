@IsTest private class SamExtra61 {
  static User std() {
    Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
    String k = String.valueOf(Math.abs(Crypto.getRandomInteger()));
    User u = new User(Alias = 'sm' + k.left(5), Email = 'sam@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Sam', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', UserName = 'sam' + k + '@example.invalid.glade');
    Id adminSet = [SELECT Id FROM PermissionSet WHERE Name = 'Sam_Admin'].Id;
    System.runAs(new User(Id = UserInfo.getUserId())) {
      insert u;
      insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'Sam_Access'].Id);
      if ([SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :UserInfo.getUserId() AND PermissionSetId = :adminSet] == 0) { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = adminSet); }
    }
    return u;
  }
  static void fin(String s) { System.assert(false, 'RESULT => ' + s); }
  @IsTest static void u3_06_undelete_user() { User u = std(); Sam_Obj__c r = new Sam_Obj__c(Name = 'n', OwnerId = u.Id); insert r; delete r; String s = 'ok'; System.runAs(u) { try { List<Database.UndeleteResult> l = Database.undelete(new List<Id>{r.Id}, true, AccessLevel.USER_MODE); s = 'ok=' + l[0].isSuccess(); } catch (Exception e) { s = SamFmt.ex(e); } } fin(s); }
}
