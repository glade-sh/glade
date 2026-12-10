@IsTest private class GpU12 {
  static String run(Case c) { try { Case d = new Case(Subject = 'gp2'); insert d; delete d; return Gp.udr(Database.undelete(new List<SObject>{c, d}, true)); } catch (Exception e) { return Gp.ex(e); } }
  @IsTest static void probe() {
    Map<String,User> users = new Map<String,User>();
    users.put('min', Gp.mk('Minimum Access - Salesforce', new List<String>{'GpCaseDel'}, null));
    users.put('minAll', Gp.mk('Minimum Access - Salesforce', new List<String>{'GpCaseAll'}, null));
    users.put('std', Gp.mk('Standard User', new List<String>(), null));
    String out = '';
    for (String actor : new List<String>{'min', 'minAll', 'std', 'admin'}) {
      Case c = new Case(Subject = 'gp'); insert c; delete c;
      String s = '';
      if (actor == 'admin') { s = run(c); } else { System.runAs(users.get(actor)) { s = run(c); } }
      out += actor + '=' + s + ' | ';
    }
    Gp.fin(out);
  }
}
