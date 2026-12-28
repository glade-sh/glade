@IsTest
private class HeapOwners {
    private static User makeOwner(String label) {
        String address = EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@' + 'example.invalid';
        return new User(ProfileId=UserInfo.getProfileId(), Username=address, Email=address,
            Alias=label, LastName=label, TimeZoneSidKey='America/Los_Angeles',
            LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
    }

    private static void seed(Boolean sharedOwner) {
        User u = makeOwner('East');
        User v = makeOwner('West');
        insert new List<User>{u, v};
        System.runAs(u) {
            Account p = new Account(Name='root', OwnerId=u.Id);
            insert p;
            insert new Account(Name='leaf', ParentId=p.Id, OwnerId=sharedOwner ? u.Id : v.Id);
        }
    }

    @IsTest static void emptyCaseXXX() {
        seed(true);
        Integer before = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void parentShared() {
        seed(true);
        Integer before = Limits.getHeapSize();
        List<Account> a = Database.query('SELECT Parent.Name, Parent.OwnerId, Owner.Name FROM Account');
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a.size());
    }

    @IsTest static void parentUnique() {
        seed(false);
        Integer before = Limits.getHeapSize();
        List<Account> a = Database.query('SELECT Parent.Name, Parent.OwnerId, Owner.Name FROM Account');
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a.size());
    }

    @IsTest static void simpleShared() {
        seed(true);
        Integer before = Limits.getHeapSize();
        List<Account> a = Database.query('SELECT Owner.Name FROM Account');
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a.size());
    }

    @IsTest static void simpleUnique() {
        seed(false);
        Integer before = Limits.getHeapSize();
        List<Account> a = Database.query('SELECT Owner.Name FROM Account');
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a.size());
    }

    @IsTest static void passCheckXXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);


    }
}
