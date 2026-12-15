public class GpHelp67 {
  public static void grant() { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'GpAdminFls'].Id); }
}
