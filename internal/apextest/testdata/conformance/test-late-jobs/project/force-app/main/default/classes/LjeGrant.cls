@IsTest public class LjeGrant {
  public static User make() {
    User u = LjeUser.make();
    insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'LjeAccess'].Id);
    return u;
  }
  public static User find() { return [SELECT Id FROM User WHERE Alias = 'late' LIMIT 1]; }
}
