@IsTest private class G2MenuCatalogFields {private class ProbeException extends Exception {}
 @IsTest static void inventory() {User u=G2MenuSupport.subject('Standard User');System.runAs(u){
 List<String> rows=new List<String>();for(AppMenuItem a:[SELECT Name,ApplicationId,SortOrder FROM AppMenuItem WITH SYSTEM_MODE]){
 rows.add(a.Name+'='+ (a.ApplicationId==null ? 'null' : String.valueOf(a.ApplicationId).left(3))+'/'+a.SortOrder);}
 rows.sort();throw new ProbeException(String.join(rows,'|'));}}}
