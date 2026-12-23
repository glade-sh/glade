@IsTest private class GridShapeProbeTest {
 static String obj(Schema.DescribeSObjectResult o) { return GridFacets.obj(o); }
 static String fld(Schema.DescribeFieldResult f) { return GridFacets.fld(f); }
 static String vault() { return obj(GridVault__c.SObjectType.getDescribe())+'/'+fld(GridVault__c.Tag__c.getDescribe())+'/'+fld(GridVault__c.Name.getDescribe()); }
 static String leaf() { return obj(GridLeaf__c.SObjectType.getDescribe())+'/'+fld(GridLeaf__c.Mark__c.getDescribe())+'/'+fld(GridLeaf__c.Name.getDescribe())+'/'+fld(GridLeaf__c.Parcel__c.getDescribe()); }
 static String extras() { return fld(GridParcel__c.Ratio__c.getDescribe())+'/'+fld(GridParcel__c.Motto__c.getDescribe())+'/'+fld(GridParcel__c.Due__c.getDescribe()); }
 @IsTest static void privateObject() {
  User u=GridFacets.actor('Grid Observer','priv');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile:'+vault()); }
  GridFacets.assign(u,'GridVaultObject');
  System.runAs(u) { rows.add('object:'+vault()); }
  System.assert(false,'PRIVATE|'+String.join(rows,';')+'|END');
 }
 @IsTest static void detailObject() {
  User u=GridFacets.actor('Grid Observer','leaf');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile:'+leaf()); }
  GridFacets.assign(u,'GridLeafObject');
  System.runAs(u) { rows.add('object:'+leaf()); }
  System.assert(false,'DETAIL|'+String.join(rows,';')+'|END');
 }
 @IsTest static void extraFields() {
  User u=GridFacets.actor('Grid Observer','xtra');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile:'+extras()); }
  GridFacets.assign(u,'GridObject');
  System.runAs(u) { rows.add('object:'+extras()); }
  System.assert(false,'EXTRA|'+String.join(rows,';')+'|END');
 }
 @IsTest static void otherObjectProfile() {
  User u=GridFacets.actor('Grid Lister','list');
  String row;
  System.runAs(u) { row='parcel:'+GridFacets.typed()+';vault:'+vault(); }
  System.assert(false,'LISTER|'+row+'|END');
 }
 @IsTest static void viewAllSet() {
  User u=GridFacets.actor('Grid Observer','vall');
  GridFacets.assign(u,'GridViewAll');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assert(false,'VIEW_ALL|object:'+row+'|END');
 }
 @IsTest static void readOnlySet() {
  User u=GridFacets.actor('Grid Observer','read');
  GridFacets.assign(u,'GridReadOnly');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assert(false,'READ_ONLY|object:'+row+'|END');
 }
 @IsTest static void nestedRunAs() {
  User u=GridFacets.actor('Grid Observer','nest');
  User v=GridFacets.actor('Grid Observer','nesv');
  GridFacets.assign(v,'GridObject');
  List<String> rows=new List<String>();
  System.runAs(u) { System.runAs(v) { rows.add('inner-object:'+GridFacets.typed()); } rows.add('outer-profile:'+GridFacets.typed()); }
  System.assert(false,'NESTED|'+String.join(rows,';')+'|END');
 }
}
