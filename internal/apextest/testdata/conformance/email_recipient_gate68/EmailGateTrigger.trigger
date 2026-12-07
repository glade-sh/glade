trigger EmailGateTrigger on Account (after insert) {
    if (Trigger.new[0].Name == 'Email gate probe') {
        EmailMessage msg=new EmailMessage(Subject='Email gate',Status='3',ToIds=new List<String>());
        Database.SaveResult result=Database.insert(msg,false);
        EmailGateRoutes.triggered=result.isSuccess()?'ok':String.valueOf(result.getErrors()[0].getStatusCode());
    }
}
