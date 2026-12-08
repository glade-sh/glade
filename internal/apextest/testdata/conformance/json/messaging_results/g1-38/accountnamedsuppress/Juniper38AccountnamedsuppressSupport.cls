public class Juniper38AccountnamedsuppressSupport {
    public static List<String> observe() { List<String> outcome = new List<String>(); Account row = new Account(Name='Juniper'); insert row; Id recipient = row.Id;
    Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
    msg.setSubject('Juniper'); msg.setPlainTextBody('Alder');
    msg.setToAddresses(new List<String>{String.valueOf(recipient)});

    Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, false)[0];
    for (Messaging.SendEmailError err : result.getErrors()) outcome.add(JSON.serialize(err, true)); return outcome; }
}
