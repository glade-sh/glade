@IsTest(SeeAllData=true) private class ReportRuns {
static String show(Reports.ReportInstance x, Id rid){
 String s=x.getStatus()+':'+(x.getId()!=null)+':'+(x.getReportId()==rid)+':'+(x.getOwnerId()==UserInfo.getUserId())+':'+(x.getRequestDate()!=null)+':'+(x.getCompletionDate()!=null);
 try {
  Reports.ReportResults rs=x.getReportResults();
  s += rs==null ? ':null' : ':results'+(rs.getReportMetadata()==null ? ':no' : ':'+rs.getReportMetadata().getName()+':'+rs.getReportMetadata().getReportFormat());
 } catch(Exception e){s+=':'+e.getTypeName()+' '+e.getMessage();}
 return s;
}

@IsTest static void checkOne(){Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
List<String> o = new List<String>();
try {
 o.add('before='+Reports.ReportManager.getReportInstances(rid).size());
 Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid);
 o.add('new='+show(x,rid));
 o.add('get='+show(Reports.ReportManager.getReportInstance(x.getId()),rid));
 List<Reports.ReportInstance> runs=Reports.ReportManager.getReportInstances(rid);
 o.add('size='+runs.size());
 for(Reports.ReportInstance i:runs) o.add('list='+show(i,rid)+':'+(i.getId()==x.getId()));
} catch(Exception e){o.add(e.getTypeName()+' '+e.getMessage());}
System.assert(false,String.join(o,'|'));
}
@IsTest static void checkMany(){Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
List<String> o=new List<String>();
Reports.ReportMetadata md=Reports.ReportManager.describeReport(rid).getReportMetadata();
Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid,true);
Reports.ReportInstance y=Reports.ReportManager.runAsyncReport(rid,md);
Reports.ReportInstance z=Reports.ReportManager.runAsyncReport(rid,md,false);
o.add('x='+show(x,rid)); o.add('y='+show(y,rid)); o.add('z='+show(z,rid));
o.add('unique='+(x.getId()!=y.getId() && y.getId()!=z.getId() && x.getId()!=z.getId()));
for (Reports.ReportInstance i:Reports.ReportManager.getReportInstances(rid)) o.add(i.getId()==x.getId()?'x':i.getId()==y.getId()?'y':'z');
o.add('other='+Reports.ReportManager.getReportInstances([SELECT Id FROM Report WHERE DeveloperName='OtherAccounts' LIMIT 1].Id).size());
System.assert(false,String.join(o,'|'));
}
@IsTest static void checkStop(){Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Test.startTest();
Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid,false);
String first=show(x,rid);
Test.stopTest();
System.assert(false,first+'|stop='+show(x,rid)+'|get='+show(Reports.ReportManager.getReportInstance(x.getId()),rid)+'|size='+Reports.ReportManager.getReportInstances(rid).size());
}
@IsTest static void checkJobStop(){Test.startTest();System.enqueueJob(new Job());Test.stopTest();}
@IsTest static void checkJob(){System.enqueueJob(new Job());}
private class Job implements Queueable {public void execute(QueueableContext c){Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
List<String> o = new List<String>();
try {
 o.add('before='+Reports.ReportManager.getReportInstances(rid).size());
 Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid);
 o.add('new='+show(x,rid));
 o.add('get='+show(Reports.ReportManager.getReportInstance(x.getId()),rid));
 List<Reports.ReportInstance> runs=Reports.ReportManager.getReportInstances(rid);
 o.add('size='+runs.size());
 for(Reports.ReportInstance i:runs) o.add('list='+show(i,rid)+':'+(i.getId()==x.getId()));
} catch(Exception e){o.add(e.getTypeName()+' '+e.getMessage());}
System.assert(false,String.join(o,'|'));
}}
@IsTest static void checkControl(){Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
System.assert(false,'control '+Reports.ReportManager.runReport(rid).getReportMetadata().getName());}
@IsTest static void checkMissing(){Reports.ReportManager.runAsyncReport(UserInfo.getUserId());}
}
