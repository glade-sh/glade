@IsTest public class LjeUser {
  public static User make() {
    Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
    User u = new User(ProfileId = p.Id, LastName = 'Late', Alias = 'late', Email = 'late@example.com', Username = 'late' + Crypto.getRandomInteger() + '@example.com.late', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
    insert u;
    return u;
  }
}
