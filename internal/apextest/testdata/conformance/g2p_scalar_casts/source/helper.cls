public class G4CastCore__API__ {
    public static String account(Object boxed) {
        try {
            Account record = (Account) boxed;
            return record == null ? 'accepted:null' : 'accepted';
        } catch (Exception failure) {
            return failure.getTypeName() + ': ' + failure.getMessage();
        }
    }
}
