public class GpHelpSame {
  public static void grant() { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'GpAdminFls'].Id); }
}
