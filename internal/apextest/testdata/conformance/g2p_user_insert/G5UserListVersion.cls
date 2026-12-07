@IsTest private class G5UserListVersion {
    private static User makeUser(Boolean valid) {
        return new User(Alias='citrine', LastName=valid ? 'Citrine' : null, Email='citrine@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
            Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
    }

    private static String insertRows(List<User> rows) {
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        List<String> outcomes = new List<String>();
        try {
            for (Database.SaveResult result : Database.insert(rows, options)) {
                outcomes.add(result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode()));
            }
        } catch (DmlException problem) {
            outcomes.add(problem.getTypeName() + '/' + problem.getDmlStatusCode(0));
        } catch (Exception problem) {
            outcomes.add(problem.getTypeName());
        }
        return String.join(outcomes, ',');
    }

    @IsTest static void threeValid() {
        String observation = insertRows(new List<User>{makeUser(true), makeUser(true), makeUser(true)});
        System.assert(false, 'G5USER|' + observation);
    }

    @IsTest static void mixedValidity() {
        String observation = insertRows(new List<User>{makeUser(true), makeUser(false), makeUser(true)});
        System.assert(false, 'G5USER|' + observation);
    }
}
