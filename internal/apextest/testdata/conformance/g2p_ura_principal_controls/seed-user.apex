String stamp = String.valueOf(Datetime.now().getTime());
String address = 'oriole.'+stamp+'@example.invalid';
User dormant = new User(Username=address, Email=address, LastName='OrioleDormantPrincipal',
    ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
    Alias='orioldor', TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', IsActive=false);
insert dormant;
