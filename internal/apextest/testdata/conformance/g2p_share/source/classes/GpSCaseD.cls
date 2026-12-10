@IsTest private class GpSCaseD {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), null);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Case(Subject = 'gp'); insert rec; }
    System.runAs(actor) { try { Case q = new Case(Id = rec.Id, Subject = 'n'); s = Gp.sr(Database.update(new List<Case>{q}, false)); } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
