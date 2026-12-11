@IsTest private class GpSLeadU {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), null);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Lead(LastName = 'gp', Company = 'gp'); insert rec; }
    System.runAs(actor) { try { Lead q = (Lead) Database.query('SELECT Id, Description FROM Lead WHERE Id = \'' + rec.Id + '\''); q.Description = 'n'; s = Gp.sr(new List<Database.SaveResult>{Database.update(q, AccessLevel.USER_MODE)}); } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
