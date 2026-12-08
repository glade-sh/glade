public class EmailGateV68 {
    public static String own() {
        EmailMessage msg = new EmailMessage(Subject='Email gate',Status='3',ToIds=new List<String>());
        Database.SaveResult saved=Database.insert(msg,false);
        return saved.isSuccess()?'ok':String.valueOf(saved.getErrors()[0].getStatusCode());
    }
    public static String via68() { return EmailGateV68.own(); }
    public static String via62() { return EmailGateV62.own(); }
    public static String via63() { return EmailGateV63.own(); }
    public static String via64() { return EmailGateV64.own(); }
    public static String via65() { return EmailGateV65.own(); }
    public static String via66() { return EmailGateV66.own(); }
    public static String via67() { return EmailGateV67.own(); }
}
