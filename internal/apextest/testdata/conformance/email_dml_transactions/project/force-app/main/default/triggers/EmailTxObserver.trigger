trigger EmailTxObserver on Account (before insert) {
for(Account a:Trigger.new)if(a.Name=='trigger emailtx') {
    EmailMessage m=new EmailMessage(Subject='trigger tx',Status='3',ToAddress='tx@example.invalid',ToIds=new String[]{String.valueOf(UserInfo.getUserId())});
    Database.SaveResult r=Database.insert(m,false);
    EmailTxProbe68.triggerResult=r.isSuccess()?'OK':String.valueOf(r.getErrors()[0].getStatusCode());
}
}