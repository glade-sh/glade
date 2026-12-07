public class G5UserAccessOverloadVersion {
    public static void checkOverload(List<User> rows) {
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        Database.insert(rows, options, AccessLevel.SYSTEM_MODE);
    }
}
