@IsTest(SeeAllData=true) private class ReportRuns {

static String runs(Id rid,List<Reports.ReportInstance> rows){
 String o='';
 Map<Id,Integer> seen=new Map<Id,Integer>();
 for (Reports.ReportInstance x:rows){
  if(!seen.containsKey(x.getId())) seen.put(x.getId(),seen.size());
  o+=seen.get(x.getId());
 }
 o+=':';
 for(Reports.ReportInstance x:Reports.ReportManager.getReportInstances(rid)) o+=seen.get(x.getId());
 return o;
}
static String info(Reports.ReportInstance x){
 String o=x.getStatus()+':'+(x.getCompletionDate()!=null);
 try {
 Reports.ReportResults rs=x.getReportResults();
 o+=':'+rs.getHasDetailRows()+':'+rs.getReportMetadata().getName();
 }catch(Exception e){o+=':'+e.getTypeName();}
 return o;
}
@IsTest static void plain(){
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportMetadata md=Reports.ReportManager.describeReport(rid).getReportMetadata();
 Test.startTest();
 List<Reports.ReportInstance> rr=new List<Reports.ReportInstance>();
 rr.add(Reports.ReportManager.runAsyncReport(rid));
 rr.add(Reports.ReportManager.runAsyncReport(rid,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid,true));
 rr.add(Reports.ReportManager.runAsyncReport(rid));
 rr.add(Reports.ReportManager.runAsyncReport(rid,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid,true));
 String o=String.valueOf(rr[0].getId()).substring(0,3)+':'+runs(rid,rr);
 Test.stopTest();
 o+='|'+runs(rid,rr);
 for(Reports.ReportInstance x:rr) o+='|'+info(x)+'/'+info(Reports.ReportManager.getReportInstance(x.getId()));
 System.assert(false,o);
}
@IsTest static void meta(){
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportMetadata md=Reports.ReportManager.describeReport(rid).getReportMetadata();
 Test.startTest();
 List<Reports.ReportInstance> rr=new List<Reports.ReportInstance>();
 rr.add(Reports.ReportManager.runAsyncReport(rid,md));
 rr.add(Reports.ReportManager.runAsyncReport(rid,md,true));
 rr.add(Reports.ReportManager.runAsyncReport(rid,md,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid));
 rr.add(Reports.ReportManager.runAsyncReport(rid,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid,true));
 String o=String.valueOf(rr[0].getId()).substring(0,3)+':'+runs(rid,rr);
 Test.stopTest();
 o+='|'+runs(rid,rr);
 for(Reports.ReportInstance x:rr) o+='|'+info(x)+'/'+info(Reports.ReportManager.getReportInstance(x.getId()));
 System.assert(false,o);
}
@IsTest static void reverse(){
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportMetadata md=Reports.ReportManager.describeReport(rid).getReportMetadata();
 Test.startTest();
 List<Reports.ReportInstance> rr=new List<Reports.ReportInstance>();
 rr.add(Reports.ReportManager.runAsyncReport(rid,true));
 rr.add(Reports.ReportManager.runAsyncReport(rid,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid,md,false));
 rr.add(Reports.ReportManager.runAsyncReport(rid,md,true));
 rr.add(Reports.ReportManager.runAsyncReport(rid,md));
 rr.add(Reports.ReportManager.runAsyncReport(rid));
 String o=String.valueOf(rr[0].getId()).substring(0,3)+':'+runs(rid,rr);
 Test.stopTest();
 o+='|'+runs(rid,rr);
 for(Reports.ReportInstance x:rr) o+='|'+info(x)+'/'+info(Reports.ReportManager.getReportInstance(x.getId()));
 System.assert(false,o);
}
@IsTest static void outside(){
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportInstance a=Reports.ReportManager.runAsyncReport(rid);
 Test.startTest();
 Reports.ReportInstance b=Reports.ReportManager.runAsyncReport(rid,true);
 Test.stopTest();
 Reports.ReportInstance c=Reports.ReportManager.runAsyncReport(rid);
 System.assert(false,runs(rid,new List<Reports.ReportInstance>{a,b,c})+'|'+info(a)+'|'+info(b)+'|'+info(c));
}
@IsTest static void alone(){
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Test.startTest();
 Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid);
 Test.stopTest();
 System.assert(false,info(x)+'|'+info(Reports.ReportManager.getReportInstance(x.getId())));
}
}
