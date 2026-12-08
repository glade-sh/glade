@IsTest
private class PartnerUpdateTest {
    @TestSetup static void makeOwner() {
        UserRole role = new UserRole(Name='Partner account owner');
        insert role;
        insert new User(Alias='pcowner', Email='pcowner@example.invalid',
            LastName='Partner Probe Owner', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
            ProfileId=UserInfo.getProfileId(), UserRoleId=role.Id,
            Username='pcowner'+Crypto.getRandomLong()+'@example.invalid');
    }

    static User owner() {
        return [SELECT Id FROM User WHERE Alias='pcowner' LIMIT 1];
    }

    @IsTest static void control() {
        System.runAs(owner()) {
            Account a = new Account(Name='Control');
            insert a;
            update new Account(Id=a.Id, Name='Saved');
            Account saved = [SELECT Name, IsPartner FROM Account WHERE Id=:a.Id WITH SYSTEM_MODE];
            System.assertEquals('Saved', saved.Name);
            System.assertEquals(false, saved.IsPartner);
        }
    }

    @IsTest static void staleFlag() {
        System.runAs(owner()) {
            Account a = new Account(Name='Before');
            insert a;
            Account stale = [SELECT Id, IsPartner FROM Account WHERE Id=:a.Id WITH SYSTEM_MODE];
            System.assertEquals(false, stale.IsPartner);
            Account activation = new Account(Id=a.Id);
            activation.IsPartner = true;
            update activation;
            System.assertEquals(true, [SELECT IsPartner FROM Account WHERE Id=:a.Id WITH SYSTEM_MODE].IsPartner);
            stale.Name = 'After';
            String outcome = 'saved';
            try {
                update stale;
            } catch (DmlException e) {
                outcome = String.valueOf(e.getDmlStatusCode(0));
            }
            Account saved = [SELECT Name, IsPartner FROM Account WHERE Id=:a.Id WITH SYSTEM_MODE];
            System.assert(false, 'OBS|stale|'+outcome+'|'+saved.Name+'|'+saved.IsPartner);
        }
    }

    static void measure(Integer rows, Integer perAccount, Boolean setPartner, Integer batches) {
        System.runAs(owner()) {
            List<Account> accounts = new List<Account>();
            for (Integer i=0; i<rows; i++) accounts.add(new Account(Name='Before'));
            insert accounts;
            List<Contact> contacts = new List<Contact>();
            List<Account> updates = new List<Account>();
            for (Account a : accounts) {
                for (Integer j=0; j<perAccount; j++) {
                    contacts.add(new Contact(AccountId=a.Id, LastName='Member'));
                }
                Account change = new Account(Id=a.Id, Name='After');
                if (setPartner) change.IsPartner = true;
                updates.add(change);
            }
            if (!contacts.isEmpty()) insert contacts;
            Test.startTest();
            Integer limitBefore = Limits.getLimitCpuTime();
            Integer before = Limits.getCpuTime();
            if (batches == 1) {
                update updates;
            } else {
                List<Account> batch = new List<Account>();
                for (Account change : updates) {
                    batch.add(change);
                    if (batch.size() == rows/batches) {
                        update batch;
                        batch.clear();
                    }
                }
            }
            Integer used = Limits.getCpuTime() - before;
            Integer limitAfter = Limits.getLimitCpuTime();
            Test.stopTest();
            System.assertEquals(rows, [SELECT COUNT() FROM Account WHERE Name='After' AND IsPartner=:setPartner WITH SYSTEM_MODE]);
            System.assert(false, 'OBS|cpu|'+used+'|'+limitBefore+'|'+limitAfter);
        }
    }
    @IsTest static void cpu1x0Name() { measure(1, 0, false, 1); }
    @IsTest static void cpu1x0Activate() { measure(1, 0, true, 1); }
    @IsTest static void cpu1x1Name() { measure(1, 1, false, 1); }
    @IsTest static void cpu1x1Activate() { measure(1, 1, true, 1); }
    @IsTest static void cpu1x20Name() { measure(1, 20, false, 1); }
    @IsTest static void cpu1x20Activate() { measure(1, 20, true, 1); }
    @IsTest static void cpu50x0Name() { measure(50, 0, false, 1); }
    @IsTest static void cpu50x0Activate() { measure(50, 0, true, 1); }
    @IsTest static void cpu50x1Name() { measure(50, 1, false, 1); }
    @IsTest static void cpu50x1Activate() { measure(50, 1, true, 1); }
    @IsTest static void cpu50x20Name() { measure(50, 20, false, 1); }
    @IsTest static void cpu50x20Activate() { measure(50, 20, true, 1); }
    @IsTest static void cpu200x0Name() { measure(200, 0, false, 1); }
    @IsTest static void cpu200x0Activate() { measure(200, 0, true, 1); }
    @IsTest static void cpu200x1Name() { measure(200, 1, false, 1); }
    @IsTest static void cpu200x1Activate() { measure(200, 1, true, 1); }
    @IsTest static void cpu200x20Name() { measure(200, 20, false, 1); }
    @IsTest static void cpu200x20Activate() { measure(200, 20, true, 1); }
    @IsTest static void loopName() { measure(200, 20, false, 20); }
    @IsTest static void loopActivate() { measure(200, 20, true, 20); }
}
