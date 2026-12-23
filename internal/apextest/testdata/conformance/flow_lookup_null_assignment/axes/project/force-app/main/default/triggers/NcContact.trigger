trigger NcContact on Contact (after insert, after update) {
 List<Contact> updates=new List<Contact>();
 for(Contact item:Trigger.new) {
  if(item.LastName=='NcRow' && (Trigger.isInsert || Trigger.oldMap.get(item.Id).LastName!=item.LastName)) {
   updates.add(new Contact(Id=item.Id,Description=NcProbe.dynamicNull('NcParentV61',item.AccountId)));
  }
 }
 if(!updates.isEmpty()) update updates;
}
