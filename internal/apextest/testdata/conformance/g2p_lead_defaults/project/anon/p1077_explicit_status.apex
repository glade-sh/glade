String out='';
try{ Id rta=[SELECT Id FROM RecordType WHERE SobjectType='Lead' AND DeveloperName='GpLeadA'].Id;Id rtb=[SELECT Id FROM RecordType WHERE SobjectType='Lead' AND DeveloperName='GpLeadB'].Id; Lead l=new Lead(LastName='GpR2 L',Company='C',Status='Open - Not Contacted',RecordTypeId=rta); out+='BEFORE status='+l.Status+' rating='+l.Rating+' unread='+l.IsUnreadByOwner+' rt='+l.RecordTypeId;
insert l; Lead r=[SELECT LastName,Status,Rating,LeadSource,IsUnreadByOwner,RecordTypeId,Company FROM Lead WHERE Id=:l.Id];
out+=' AFTER status='+r.Status+' rating='+r.Rating+' src='+r.LeadSource+' unread='+r.IsUnreadByOwner+' rt='+(r.RecordTypeId==null?'null':'set')+' company='+r.Company;
}catch(Exception e){out+=' EX '+e.getTypeName()+': '+e.getMessage();}
System.debug('G2P|'+out);
