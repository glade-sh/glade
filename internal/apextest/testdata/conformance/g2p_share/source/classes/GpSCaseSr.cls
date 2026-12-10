@IsTest private class GpSCaseSr {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), low.Id);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Case(Subject = 'gp'); insert rec; }
    System.runAs(actor) { try { Case q = new Case(Id = rec.Id, Subject = 'n'); update q; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
