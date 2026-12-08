public class Juniper38UserTargetnamedresultSupport {
    public static List<String> observe() { List<String> outcome = new List<String>();
    Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
    msg.setSubject('Juniper'); msg.setPlainTextBody('Alder');
    msg.setTargetObjectId(UserInfo.getUserId());

    Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, false)[0];
    outcome.add(JSON.serialize(result)); return outcome; }
}
