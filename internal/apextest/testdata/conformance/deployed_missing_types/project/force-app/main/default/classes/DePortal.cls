public class DePortal {
  public static void run() {
    User u = new User(IsPortalEnabled=true, PortalRole='x');
    u.IsPortalEnabled = true;
    Object o = new Map<String, Object>{ 'a' => u.IsPortalEnabled, 'b' => u.PortalRole, 'c' => u.UserRole.PortalRole };
    Schema.SObjectField f = User.IsPortalEnabled;
    Boolean b = [SELECT Id FROM User].IsPortalEnabled;
  }
}
