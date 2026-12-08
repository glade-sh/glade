@IsTest public class G2Fixture {
 public static void users() {
  Id pid=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id;
  Map<String,Id> rs=new Map<String,Id>();
  for(UserRole r:[SELECT Id,DeveloperName FROM UserRole]) rs.put(r.DeveloperName,r.Id);
  Map<String,String> roles=new Map<String,String>{'senior'=>'VisSenior','junior'=>'VisJunior','peer'=>'VisSenior','other'=>'VisOther','norole'=>null,'norole2'=>null};
  List<User> us=new List<User>();
  for(String key:roles.keySet()){
   String addr=key+String.valueOf(Crypto.getRandomLong())+'@example.invalid';
   us.add(new User(Alias=key,LastName='Gate'+key,Username=addr,Email=addr,ProfileId=pid,
    UserRoleId=roles.get(key)==null?null:rs.get(roles.get(key)),TimeZoneSidKey='GMT',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US'));
  }
  insert us;
 }
 public static User actor(String key) {String last='Gate'+key;return [SELECT Id FROM User WHERE LastName=:last LIMIT 1];}
 public List<Contact> contacts; public List<Account> accounts; public User observer;
 public G2Fixture(String role) {
  observer=actor(role);User owner=actor(role=='norole'?'norole2':'senior');
  accounts=new List<Account>{new Account(Name='Gate read',OwnerId=owner.Id),new Account(Name='Gate hidden',OwnerId=owner.Id)};
  insert accounts;
  contacts=new List<Contact>{new Contact(FirstName='Gladecontactprobe',LastName='Gate read',AccountId=accounts[0].Id,OwnerId=owner.Id),new Contact(FirstName='Gladecontactprobe',LastName='Gate hidden',AccountId=accounts[1].Id,OwnerId=owner.Id)};
  insert contacts;
 }
 public AccountShare grant(String level) {
  AccountShare s=new AccountShare(AccountId=accounts[0].Id,UserOrGroupId=observer.Id,RowCause='Manual',AccountAccessLevel='Read',OpportunityAccessLevel='None',CaseAccessLevel='None');
  if(level!=null)s.put('ContactAccessLevel',level);
  insert s;return s;
 }
}
