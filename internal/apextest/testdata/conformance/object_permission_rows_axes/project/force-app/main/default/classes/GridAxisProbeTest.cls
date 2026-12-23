@IsTest private class GridAxisProbeTest {
 @IsTest static void wide() {
  User u=GridFacets.actor('Grid Observer','wide');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile:'+GridFacets.typed()); }
  GridFacets.assign(u,'GridEmpty');
  System.runAs(u) { rows.add('empty:'+GridFacets.typed()); }
  GridFacets.assign(u,'GridObject');
  System.runAs(u) { rows.add('object:'+GridFacets.typed()); }
  GridFacets.assign(u,'GridFull');
  System.runAs(u) { rows.add('full:'+GridFacets.typed()); }
  System.assert(false,'WIDE|'+String.join(rows,';')+'|END');
 }
 @IsTest static void dynamicDescribe() {
  User u=GridFacets.actor('Grid Observer','dyn');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile:'+GridFacets.dynamic()); }
  GridFacets.assign(u,'GridObject');
  System.runAs(u) { rows.add('object:'+GridFacets.dynamic()); }
  System.assert(false,'DYNAMIC|'+String.join(rows,';')+'|END');
 }
 @IsTest static void sharingReaders() {
  User u=GridFacets.actor('Grid Observer','shr');
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('profile-with:'+GridSharedReader.read()); rows.add('profile-without:'+GridUnsharedReader.read()); }
  GridFacets.assign(u,'GridObject');
  System.runAs(u) { rows.add('object-with:'+GridSharedReader.read()); rows.add('object-without:'+GridUnsharedReader.read()); }
  System.assert(false,'SHARING|'+String.join(rows,';')+'|END');
 }
 @IsTest static void queueableOrigin() {
  User u=GridFacets.actor('Grid Observer','que');
  GridFacets.assign(u,'GridObject');
  System.runAs(u) { Test.startTest(); System.enqueueJob(new GridFacetJob()); Test.stopTest(); }
  System.assert(false,'QUEUEABLE|object:'+GridFacets.last+'|END');
 }
 @IsTest static void triggerOrigin() {
  User u=GridFacets.actor('Grid Observer','trg');
  GridFacets.assign(u,'GridObject');
  String outcome;
  System.runAs(u) { try { insert new GridParcel__c(Name='T'); outcome='inserted'; } catch (Exception e) { outcome=e.getTypeName(); } }
  System.assert(false,'TRIGGER|object:'+outcome+':'+GridFacets.last+'|END');
 }
 @IsTest static void profileGrant() {
  User u=GridFacets.actor('Grid Holder','hold');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assert(false,'PROFILE_GRANT|holder:'+row+'|END');
 }
 @IsTest static void platformLicense() {
  String row;
  try {
   User u=GridFacets.actor('Grid Platform','plat');
   System.runAs(u) { row='profile:'+GridFacets.typed(); }
   GridFacets.assign(u,'GridObject');
   System.runAs(u) { row+=';object:'+GridFacets.typed(); }
  } catch (Exception e) { row='error:'+e.getTypeName()+':'+e.getMessage(); }
  System.assert(false,'PLATFORM|'+row+'|END');
 }
}
