@IsTest private class GpSOwd {
  @IsTest static void probe() {
    Organization o = [SELECT DefaultCaseAccess, DefaultLeadAccess, DefaultAccountAccess FROM Organization];
    String s = 'case=' + o.DefaultCaseAccess + ' lead=' + o.DefaultLeadAccess + ' account=' + o.DefaultAccountAccess;
    for (UserRole r : [SELECT DeveloperName, ParentRole.DeveloperName FROM UserRole WHERE DeveloperName LIKE 'GpMd%' ORDER BY DeveloperName]) { s += ' role=' + r.DeveloperName + '<' + r.ParentRole.DeveloperName; }
    Gp.fin(s);
  }
}
