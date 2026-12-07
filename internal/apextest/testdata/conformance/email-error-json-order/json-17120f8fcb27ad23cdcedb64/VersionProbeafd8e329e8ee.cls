@IsTest private class VersionProbeafd8e329e8ee {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Account a=new Account(Name='Synthetic');insert a;Messaging.SingleEmailMessage m=new Messaging.SingleEmailMessage();m.setSubject('Synthetic');m.setPlainTextBody('Synthetic');m.setToAddresses(new String[]{String.valueOf(a.Id)});Messaging.SendEmailResult[] r=Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m},false);o.put('success',r[0].isSuccess());o.put('errors',r[0].getErrors());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126EMAIL_004|'+JSON.serialize(o));
}
}
