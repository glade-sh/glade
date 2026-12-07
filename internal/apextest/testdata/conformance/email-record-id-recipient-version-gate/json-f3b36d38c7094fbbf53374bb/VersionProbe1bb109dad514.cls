@IsTest private class VersionProbe1bb109dad514 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Lead l=new Lead(LastName='Synthetic',Company='Synthetic',Email='synthetic@example.invalid');insert l;Messaging.SingleEmailMessage m=new Messaging.SingleEmailMessage();m.setSubject('Synthetic');m.setPlainTextBody('Synthetic');m.setToAddresses(new String[]{String.valueOf(l.Id)});Messaging.SendEmailResult[] r=Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m},false);o.put('success',r[0].isSuccess());o.put('errors',r[0].getErrors());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126EMAIL_006|'+JSON.serialize(o));
}
}
