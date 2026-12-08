public class Dependent {
    public static Builder choose() {
        Schema.SObjectType Contact = Account.SObjectType;
        return new Builder().pick(Contact);
    }
}
