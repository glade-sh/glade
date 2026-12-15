@IsTest private class GpSCaseU {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), null);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Case(Subject = 'gp'); insert rec; }
    System.runAs(actor) { try { Case q = (Case) Database.query('SELECT Id, Subject FROM Case WHERE Id = \'' + rec.Id + '\''); q.Subject = 'n'; s = Gp.sr(new List<Database.SaveResult>{Database.update(q, AccessLevel.USER_MODE)}); } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
