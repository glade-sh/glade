@IsTest private class GridWideningProbeTest {
 @IsTest static void contextSplit() {
  User u=GridFacets.actor('Grid Observer','ctx');
  Schema.DescribeSObjectResult oOut=GridParcel__c.SObjectType.getDescribe();
  Schema.DescribeFieldResult nOut=GridParcel__c.Name.getDescribe();
  Schema.DescribeSObjectResult oIn;
  Schema.DescribeFieldResult nIn;
  String a;
  System.runAs(u) { a=GridFacets.obj(oOut)+'/'+GridFacets.fld(nOut); oIn=GridParcel__c.SObjectType.getDescribe(); nIn=GridParcel__c.Name.getDescribe(); }
  String b=GridFacets.obj(oIn)+'/'+GridFacets.fld(nIn);
  System.assertEquals('CTX|out-read-in:true,false,false,false/false,false,false;in-read-out:true,true,true,true/false,false,false|END','CTX|out-read-in:'+a+';in-read-out:'+b+'|END');
 }
 @IsTest static void heldPairs() {
  List<String> rows=new List<String>();
  User a=GridFacets.actor('Grid Observer','pra'); GridFacets.assign(a,'GridReadOnly'); GridFacets.assign(a,'GridObject');
  System.runAs(a) { rows.add('ro+object:'+GridFacets.typed()); }
  User b=GridFacets.actor('Grid Observer','prb'); GridFacets.assign(b,'GridReadOnly'); GridFacets.assign(b,'GridEmpty');
  System.runAs(b) { rows.add('ro+empty:'+GridFacets.typed()); }
  User c=GridFacets.actor('Grid Observer','prc'); GridFacets.assign(c,'GridObject'); GridFacets.assign(c,'GridViewAll');
  System.runAs(c) { rows.add('object+viewall:'+GridFacets.typed()); }
  User d=GridFacets.actor('Grid Holder','prd'); GridFacets.assign(d,'GridReadOnly');
  System.runAs(d) { rows.add('holder+ro:'+GridFacets.typed()); }
  User e=GridFacets.actor('Grid Observer','pre'); GridFacets.assign(e,'GridReadOnly'); GridFacets.assign(e,'GridReadBare'); GridFacets.assign(e,'GridEmpty');
  System.runAs(e) { rows.add('ro+bare+empty:'+GridFacets.typed()); }
  System.assertEquals('PAIRS|ro+object:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true;ro+empty:true,false,false,false/false,false,false/false,false,false/false,false,false/true,false,false;object+viewall:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true;holder+ro:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true;ro+bare+empty:true,false,false,false/false,false,false/false,false,false/false,false,false/true,false,false|END','PAIRS|'+String.join(rows,';')+'|END');
 }
 @IsTest static void omittedFlags() {
  User u=GridFacets.actor('Grid Observer','omit'); GridFacets.assign(u,'GridReadBare');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assertEquals('OMITTED|bare:true,false,false,false/false,false,false/false,false,false/false,false,false/true,false,false|END','OMITTED|bare:'+row+'|END');
 }
 @IsTest static void sessionSet() {
  User u=GridFacets.actor('Grid Observer','sess'); GridFacets.assign(u,'GridSession');
  String row;
  System.runAs(u) { row=GridFacets.typed(); }
  System.assertEquals('SESSION|inactive:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true|END','SESSION|inactive:'+row+'|END');
 }
 @IsTest static void asyncOrigins() {
  User u=GridFacets.actor('Grid Observer','asy'); GridFacets.assign(u,'GridObject');
  System.runAs(u) { Test.startTest(); GridFacetFuture.run(); Database.executeBatch(new GridFacetBatch()); Test.stopTest(); }
  System.assertEquals('ASYNC|future:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true;batch:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true|END','ASYNC|future:'+GridFacets.futureRow+';batch:'+GridFacets.batchRow+'|END');
 }
 @IsTest static void flowOrigin() {
  User u=GridFacets.actor('Grid Observer','flw'); GridFacets.assign(u,'GridObject');
  String outcome;
  System.runAs(u) { try { Flow.Interview.createInterview('GridFlagFlow', new Map<String,Object>()).start(); outcome='ran'; } catch (Exception e) { outcome=e.getTypeName(); } }
  System.assertEquals('FLOW|ran:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true|END','FLOW|'+outcome+':'+GridFacets.flowRow+'|END');
 }
 @IsTest static void describeRoutes() {
  List<String> rows=new List<String>();
  User p=GridFacets.actor('Grid Observer','rtp');
  User u=GridFacets.actor('Grid Observer','rto'); GridFacets.assign(u,'GridObject');
  for (User x : new List<User>{p,u}) {
   System.runAs(x) {
    Schema.DescribeSObjectResult s=Schema.describeSObjects(new List<String>{'GridParcel__c'})[0];
    Schema.DescribeSObjectResult t=Schema.SObjectType.GridParcel__c;
    rows.add(GridFacets.obj(s)+'/'+GridFacets.fld(s.fields.getMap().get('score__c').getDescribe())+'/'+GridFacets.obj(t)+'/'+GridFacets.fld(Schema.SObjectType.GridParcel__c.fields.Note__c)+'/'+GridFacets.obj(new GridParcel__c().getSObjectType().getDescribe())+'/'+GridFacets.fld(GridParcel__c.Flag__c.getDescribe().getSObjectField().getDescribe()));
   }
  }
  System.assertEquals('ROUTES|profile:false,false,false,false/false,false,false/false,false,false,false/false,false,false/false,false,false,false/false,false,false;object:true,true,true,true/false,false,false/true,true,true,true/false,false,false/true,true,true,true/false,false,false|END','ROUTES|profile:'+rows[0]+';object:'+rows[1]+'|END');
 }
 @IsTest static void relayChain() {
  User p=GridFacets.actor('Grid Observer','rlp');
  User u=GridFacets.actor('Grid Observer','rlo'); GridFacets.assign(u,'GridObject');
  List<String> rows=new List<String>();
  System.runAs(p) { rows.add('profile:'+GridRelayReader.read()+'~inherited:'+GridInheritedReader.read()); }
  System.runAs(u) { rows.add('object:'+GridRelayReader.read()+'~inherited:'+GridInheritedReader.read()); }
  System.assertEquals('RELAY|profile:inline:false,false,false,false/false,false;back:false,false,false,false/false,false,false/false,false,false/false,false,false/false,false,false~inherited:false,false,false,false/false,false,false/false,false,false/false,false,false/false,false,false;object:inline:true,true,true,true/false,true;back:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true~inherited:true,true,true,true/false,false,false/false,false,false/false,false,false/true,true,true|END','RELAY|'+String.join(rows,';')+'|END');
 }
 @IsTest static void autoNumberName() {
  User u=GridFacets.actor('Grid Observer','auto');
  String row;
  System.runAs(u) { row=GridFacets.obj(GridTally__c.SObjectType.getDescribe())+'/'+GridFacets.fld(GridTally__c.Name.getDescribe())+'/'+GridFacets.fld(GridTally__c.Memo__c.getDescribe()); }
  System.assertEquals('AUTONAME|false,false,false,false/false,false,false/false,false,false|END','AUTONAME|'+row+'|END');
 }
 @IsTest static void runtimeSet() {
  User u=GridFacets.actor('Grid Observer','rts');
  PermissionSet ps=new PermissionSet(Name='GridRuntime',Label='GridRuntime');
  insert ps;
  insert new ObjectPermissions(ParentId=ps.Id,SobjectType='GridParcel__c',PermissionsRead=true,PermissionsCreate=true,PermissionsEdit=true,PermissionsDelete=true);
  insert new FieldPermissions(ParentId=ps.Id,SobjectType='GridParcel__c',Field='GridParcel__c.Note__c',PermissionsRead=true,PermissionsEdit=true);
  PermissionSetAssignment a=new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=ps.Id);
  insert a;
  List<String> rows=new List<String>();
  System.runAs(u) { rows.add('granted:'+GridFacets.typed()); }
  delete a;
  System.runAs(u) { rows.add('removed:'+GridFacets.typed()); }
  System.assertEquals('RUNTIME|granted:true,true,true,true/false,false,false/true,true,true/false,false,false/true,true,true;removed:false,false,false,false/false,false,false/false,false,false/false,false,false/false,false,false|END','RUNTIME|'+String.join(rows,';')+'|END');
 }
 @IsTest static void relayHelperApi() {
  List<String> vs=new List<String>();
  for (ApexClass c : [SELECT Name, ApiVersion FROM ApexClass WHERE Name LIKE 'GridRelayReader%' OR Name LIKE 'GridWideningProbeTest%' ORDER BY Name]) { vs.add(c.Name+'='+c.ApiVersion); }
  System.assert(false,'RELAY_API|'+String.join(vs,',')+'|END');
 }
}
