@IsTest private class GpSROD {
  @IsTest static void probe() {
    UserRole top = new UserRole(Name = 'GpTop', DeveloperName = 'GpTop'); insert top;
    UserRole low = new UserRole(Name = 'GpLow', DeveloperName = 'GpLow', ParentRoleId = top.Id); insert low;
    User owner = Gp.mk('Standard User', new List<String>(), null);
    User actor = Gp.mk('Standard User', new List<String>(), null);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Gp_RO__c(Name = 'gp'); insert rec; }
    System.runAs(actor) { try { Gp_RO__c q = new Gp_RO__c(Id = rec.Id, Name = 'n'); s = Gp.sr(Database.update(new List<Gp_RO__c>{q}, false)); } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
