public class Dependent {
    public static Builder choose() {
        return new Builder().pick(Contact.SObjectType);
    }
}
