@IsTest(SeeAllData=true)
private class N1Otw {
 @IsTest static void probe() {
  String o;
  try { List<OutboundEngagementTmplView> rows = new List<OutboundEngagementTmplView>(); o = 'type'; } catch (Exception e) { o = e.getTypeName() + ':' + e.getMessage(); }
  System.assert(false, 'AXIS|' + o);
 }
}
