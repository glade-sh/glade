public class FieldReader extends FieldBase {
    public static Schema.SObjectField token() {
        return Account.Fields.Name;
    }
    public static String read() {
        return token().getDescribe().getName() + '/' + Contact.fields.LastName.getDescribe().getName()
            + '/' + Account.Name.getDescribe().getName() + '/' + (FieldBase.account == null);
    }
}
