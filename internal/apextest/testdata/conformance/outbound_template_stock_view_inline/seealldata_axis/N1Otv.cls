@IsTest(SeeAllData=true)
private class N1Otv {
 @IsTest static void probe() {
  String o;
  try { List<SObject> rows = [SELECT Id FROM OutboundEngagementTmplView LIMIT 1]; o = 'rows:' + rows.size(); } catch (Exception e) { o = e.getTypeName() + ':' + e.getMessage(); }
  System.assert(false, 'AXIS|' + o);
 }
}
