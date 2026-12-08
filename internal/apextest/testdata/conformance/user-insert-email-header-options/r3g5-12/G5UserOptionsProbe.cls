@IsTest private class G5UserOptionsProbe {
    private static User makeUser(Boolean valid) {
        return new User(Alias='citrine', LastName=valid ? 'Citrine' : null, Email='citrine@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
            Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
    }

    private static String insertRows(Boolean allOrNone, Boolean thirdFlag) {
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        options.optAllOrNone = allOrNone;
        if (thirdFlag) {
            options.EmailHeader.triggerAutoResponseEmail = false;
        }
        List<User> rows = new List<User>{makeUser(true), makeUser(false), makeUser(true)};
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

    @IsTest static void partial() {
        System.assert(false, 'G5USER|' + insertRows(false, false));
    }

    @IsTest static void atomic() {
        System.assert(false, 'G5USER|' + insertRows(true, false));
    }

    @IsTest static void thirdFlagFalse() {
        System.assert(false, 'G5USER|' + insertRows(false, true));
    }
}
