@IsTest private class AccountInsert {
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
  @IsTest static void d5_05_account_no_name() { User u = std(); String s = 'ok'; System.runAs(u) { try { insert as user new Account(); } catch (Exception e) { s = SamFmt.ex(e); } } fin(s); }
  @IsTest static void d5_05b_account_no_name_def() { User u = std(); String s = 'ok'; System.runAs(u) { try { insert new Account(); } catch (Exception e) { s = SamFmt.ex(e); } } fin(s); }
  @IsTest static void namedAccount() { User u = std(); String s = 'ok'; System.runAs(u) { try { insert as user new Account(Name = 'named'); } catch (Exception e) { s = SamFmt.ex(e); } } fin(s); }
}
