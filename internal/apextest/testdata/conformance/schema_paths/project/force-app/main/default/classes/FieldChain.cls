public class FieldChain extends FieldBase {
    public static String read() {
        return Account.SObjectType.Fields.Name.getDescribe().getName()
            + '/' + Contact.SObjectType.LastName.getDescribe().getName();
    }
}
