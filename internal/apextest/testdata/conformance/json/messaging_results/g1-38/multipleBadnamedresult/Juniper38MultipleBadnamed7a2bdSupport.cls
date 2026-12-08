public class Juniper38MultipleBadnamed7a2bdSupport {
    public static List<String> observe() { List<String> outcome = new List<String>();
    Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
    msg.setSubject('Juniper'); msg.setPlainTextBody('Alder');
    msg.setToAddresses(new List<String>{'not-an-email', null});

    Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, false)[0];
    outcome.add(JSON.serialize(result)); return outcome; }
}
