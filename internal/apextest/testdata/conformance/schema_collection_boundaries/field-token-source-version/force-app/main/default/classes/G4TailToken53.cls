public class G4TailToken53 {
    public static Schema.SObjectField tier() {
        return Account.SObjectType.getDescribe().fields.getMap().get('Tier');
    }
}
