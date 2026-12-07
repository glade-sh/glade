public class G5SavedUserVersion implements Queueable {
    private String marker;

    public G5SavedUserVersion(String marker) {
        this.marker = marker;
    }

    public static String writeUser(String marker) {
        User row = new User(Alias='citrine', LastName=marker, Email='citrine@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
            Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
        if (marker.startsWith('Citrine queue ')) {
            row.IsActive = false;
        }
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        Database.SaveResult result = Database.insert(new List<User>{row}, options)[0];
        return result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode());
    }

    public void execute(QueueableContext context) {
        String outcome = writeUser(marker);
        System.assertEquals('ok', outcome, 'G5USER|' + outcome);
    }
}
