@IsTest
private class ClockProjection {
    @IsTest static void projection() {
        Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
        ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
        insert clock;
        String rendered = '' + [SELECT Second__c, First__c, Derived__c FROM ProbeClock__c WHERE Id=:clock.Id];
        System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
    }
    @IsTest static void reverseProjection() {
        Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
        ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
        insert clock;
        String rendered = '' + [SELECT Derived__c, First__c, Second__c FROM ProbeClock__c WHERE Id=:clock.Id];
        System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
    }
    @IsTest static void nullProjection() {
        Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
        ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
        insert clock;
        String rendered = '' + [SELECT Optional__c FROM ProbeClock__c WHERE Id=:clock.Id];
        System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
    }
    @IsTest static void emptyProjection() {
        Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
        ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
        insert clock;
        String rendered = '' + [SELECT First__c FROM ProbeClock__c WHERE Name='absent'];
        System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
    }
    @IsTest static void edited() {
        Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
        ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
        insert clock;
        List<ProbeClock__c> clocks = [SELECT First__c, Second__c FROM ProbeClock__c WHERE Id=:clock.Id];
        clocks[0].First__c = t.addDays(3);
        String rendered = '' + clocks;
        System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
    }
    @IsTest static void fractionalRunAs() {
        User actor = new User(ProfileId=UserInfo.getProfileId(),
            LastName='Probe', Alias='gpactor', Email='actor@example.invalid',
            Username='probe.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles');
        insert actor;
        System.runAs(actor) {
            Datetime t = (Datetime) JSON.deserialize('"2021-07-09T12:34:56.789Z"', Datetime.class);
            ProbeClock__c clock = new ProbeClock__c(Name='sample', First__c=t, Second__c=t.addHours(4));
            insert clock;
            String rendered = '' + [SELECT First__c, Second__c FROM ProbeClock__c WHERE Id=:clock.Id];
            System.assert(false, 'OBS|' + rendered.replace(String.valueOf(clock.Id), '<ID>'));
        }
    }
}
