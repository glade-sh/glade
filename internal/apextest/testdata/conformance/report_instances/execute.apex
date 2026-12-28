static String show(Reports.ReportInstance x, Id rid){
 String s=x.getStatus()+':'+(x.getId()!=null)+':'+(x.getReportId()==rid)+':'+(x.getOwnerId()==UserInfo.getUserId())+':'+(x.getRequestDate()!=null)+':'+(x.getCompletionDate()!=null);
 try {
  Reports.ReportResults rs=x.getReportResults();
  s += rs==null ? ':null' : ':results'+(rs.getReportMetadata()==null ? ':no' : ':'+rs.getReportMetadata().getName()+':'+rs.getReportMetadata().getReportFormat());
 } catch(Exception e){s+=':'+e.getTypeName()+' '+e.getMessage();}
 return s;
}
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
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
