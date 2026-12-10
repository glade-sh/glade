@IsTest private class GpSRWU {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), null);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Gp_RW__c(Name = 'gp'); insert rec; }
    System.runAs(actor) { try { Gp_RW__c q = (Gp_RW__c) Database.query('SELECT Id, Name FROM Gp_RW__c WHERE Id = \'' + rec.Id + '\''); q.Name = 'n'; s = Gp.sr(new List<Database.SaveResult>{Database.update(q, AccessLevel.USER_MODE)}); } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
