@IsTest
private class GridContextProbeTest {
 @IsTest static void contextSplit() {
  User u=GridFacets.actor('Grid Observer','ctx');
  Schema.DescribeSObjectResult o=GridParcel__c.SObjectType.getDescribe();
  Schema.DescribeFieldResult n=GridParcel__c.Name.getDescribe();
  String outReadIn;
  System.runAs(u) { outReadIn=GridFacets.obj(o)+'/'+GridFacets.fld(n); }
  Schema.DescribeSObjectResult o2;
  Schema.DescribeFieldResult n2;
  System.runAs(u) { o2=GridParcel__c.SObjectType.getDescribe(); n2=GridParcel__c.Name.getDescribe(); }
  String inReadOut=GridFacets.obj(o2)+'/'+GridFacets.fld(n2);
  System.assertEquals('CTX|out-read-in:true,true,true,true/true,true,true;in-read-out:false,false,false,false/false,false,false|END', 'CTX|out-read-in:'+outReadIn+';in-read-out:'+inReadOut+'|END');
 }
 @IsTest static void contextSplitDynamic() {
  User u=GridFacets.actor('Grid Observer','ctd');
  Schema.DescribeSObjectResult o=Schema.getGlobalDescribe().get('GridParcel__c').getDescribe();
  String outReadIn;
  System.runAs(u) { outReadIn=GridFacets.obj(o); }
  Schema.DescribeSObjectResult o2;
  System.runAs(u) { o2=Schema.getGlobalDescribe().get('GridParcel__c').getDescribe(); }
  String inReadOut=GridFacets.obj(o2);
  System.assertEquals('CTD|out-read-in:true,true,true,true;in-read-out:false,false,false,false|END', 'CTD|out-read-in:'+outReadIn+';in-read-out:'+inReadOut+'|END');
 }
 @IsTest static void sessionSet() {
  User u=GridFacets.actor('Grid Observer','ses');
  GridFacets.assign(u,'GridSession');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assertEquals('SESSION|inactive:false,false,false,false/false,false,false/false,false,false/false,false,false/false,false,false|END', 'SESSION|inactive:'+row+'|END');
 }
 @IsTest static void sessionWithReadOnly() {
  User u=GridFacets.actor('Grid Observer','sro');
  GridFacets.assign(u,'GridSession');
  GridFacets.assign(u,'GridReadOnly');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assertEquals('SESSION_RO|inactive:true,false,false,false/false,false,false/false,false,false/false,false,false/true,false,false|END', 'SESSION_RO|inactive:'+row+'|END');
 }
}
