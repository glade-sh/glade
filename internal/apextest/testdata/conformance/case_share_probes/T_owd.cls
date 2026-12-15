@IsTest private class T_owd {
  @IsTest static void probe() {
    Organization o = [SELECT DefaultCaseAccess, DefaultAccountAccess, DefaultContactAccess, DefaultLeadAccess, DefaultOpportunityAccess FROM Organization];
    Gp.fin('case=' + o.DefaultCaseAccess + ' account=' + o.DefaultAccountAccess + ' contact=' + o.DefaultContactAccess + ' lead=' + o.DefaultLeadAccess + ' opportunity=' + o.DefaultOpportunityAccess);
  }
}
