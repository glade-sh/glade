@IsTest private class GpSLeadQh {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), low.Id);
    User actor = Gp.mk('Standard User', new List<String>(), top.Id);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Lead(LastName = 'gp', Company = 'gp'); insert rec; }
    System.runAs(actor) { try { Lead q = (Lead) Database.query('SELECT Id, Description FROM Lead WHERE Id = \'' + rec.Id + '\''); q.Description = 'n'; update q; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
