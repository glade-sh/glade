@IsTest private class ReadOnlyDelete {
  static User mk(String profile, String extra, Boolean active) {
    Profile p = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1];
    String k = String.valueOf(Math.abs(Crypto.getRandomInteger()));
    User u = new User(Alias = 'sm' + k.left(5), Email = 'sam@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Sam', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', UserName = 'sam' + k + '@example.invalid.glade', IsActive = active);
    Id adminSet = [SELECT Id FROM PermissionSet WHERE Name = 'Sam_Admin'].Id;
    System.runAs(new User(Id = UserInfo.getUserId())) {
      insert u;
      if (profile == 'Standard User') { insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'Sam_Access'].Id); }
      if (extra != null) { insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :extra].Id); }
      if ([SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :UserInfo.getUserId() AND PermissionSetId = :adminSet] == 0) { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = adminSet); }
    }
    return u;
  }
  static User std(String extra) { return mk('Standard User', extra, true); }
  static Sam_RO__c ro(User u) { Sam_RO__c r = new Sam_RO__c(Name = 'r', OwnerId = u.Id); insert as system r; return r; }
  static void fin(String s) { System.assert(false, 'RESULT => ' + s); }
  @IsTest static void d1_03_del_user() { User u = std(null); Sam_RO__c r = ro(u); String s; System.runAs(u) { try { delete as user r; s = 'ok'; } catch (Exception e) { s = SamFmt.ex(e); } } fin(s + ' left=' + [SELECT COUNT() FROM Sam_RO__c]); }
  @IsTest static void grantedDelete() { User u = std(null); Sam_Sh__c r = new Sam_Sh__c(Name = 'mine', OwnerId = u.Id); insert as system r; String s = 'ok'; System.runAs(u) { try { delete as user r; } catch (Exception e) { s = SamFmt.ex(e); } } fin(s + ' left=' + [SELECT COUNT() FROM Sam_Sh__c]); }
}
