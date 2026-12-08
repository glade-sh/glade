public class EmailTxTypedIds {
    public static String run() {
        EmailMessage m=new EmailMessage(Subject='typed',Status='3',ToAddress='typed@example.invalid');
        try {
            m.ToIds=new List<Id>{UserInfo.getUserId()};
            Database.SaveResult s=Database.insert(m,false);
            return s.isSuccess()?'OK':String.valueOf(s.getErrors()[0].getStatusCode());
        } catch(Exception e) {return e.getTypeName()+': '+e.getMessage();}
    }
}
