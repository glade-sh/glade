@IsTest private class GpSROQm {
  @IsTest static void probe() {
    UserRole top = [SELECT Id FROM UserRole WHERE DeveloperName = 'GpMdTop']; UserRole low = [SELECT Id FROM UserRole WHERE DeveloperName = 'GpMdLow'];
    User owner = Gp.mk('Standard User', new List<String>(), low.Id);
    User actor = Gp.mk('Standard User', new List<String>(), top.Id);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Gp_RO__c(Name = 'gp'); insert rec; }
    System.runAs(actor) { try { Gp_RO__c q = (Gp_RO__c) Database.query('SELECT Id, Name FROM Gp_RO__c WHERE Id = \'' + rec.Id + '\''); q.Name = 'n'; update q; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
