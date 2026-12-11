@IsTest private class GpSCaseQm {
  @IsTest static void probe() {
    UserRole top = [SELECT Id FROM UserRole WHERE DeveloperName = 'GpMdTop']; UserRole low = [SELECT Id FROM UserRole WHERE DeveloperName = 'GpMdLow'];
    User owner = Gp.mk('Standard User', new List<String>(), low.Id);
    User actor = Gp.mk('Standard User', new List<String>(), top.Id);
    String s = '';
    SObject rec; System.runAs(owner) { rec = new Case(Subject = 'gp'); insert rec; }
    System.runAs(actor) { try { Case q = (Case) Database.query('SELECT Id, Subject FROM Case WHERE Id = \'' + rec.Id + '\''); q.Subject = 'n'; update q; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } }
    Gp.fin(s);
  }
}
