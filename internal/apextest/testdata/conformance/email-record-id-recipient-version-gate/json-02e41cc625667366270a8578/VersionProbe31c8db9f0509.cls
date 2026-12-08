@IsTest private class VersionProbe31c8db9f0509 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Messaging.SingleEmailMessage m=new Messaging.SingleEmailMessage();m.setSubject('Synthetic');m.setPlainTextBody('Synthetic');m.setToAddresses(new String[]{String.valueOf(UserInfo.getUserId())});Messaging.SendEmailResult[] r=Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m},false);o.put('success',r[0].isSuccess());o.put('errors',r[0].getErrors());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126EMAIL_001|'+JSON.serialize(o));
}
}
