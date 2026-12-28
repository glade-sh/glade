@IsTest private class CatalogWrites {
    private interface Writer { void remove(SObject row, String mode); }
    private with sharing class Shared implements Writer {
        public void remove(SObject row,String mode) {
            if (mode=='user') Database.delete(row,AccessLevel.USER_MODE);
            else if (mode=='system') Database.delete(row,AccessLevel.SYSTEM_MODE);
            else delete row;
        }
    }
    private without sharing class Unshared implements Writer {
        public void remove(SObject row,String mode) {
            if (mode=='user') Database.delete(row,AccessLevel.USER_MODE);
            else if (mode=='system') Database.delete(row,AccessLevel.SYSTEM_MODE);
            else delete row;
        }
    }
    @IsTest static void compare() {
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User u = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Catalog', Alias='catalog',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        Database.insert(u, AccessLevel.SYSTEM_MODE);
        List<String> results = new List<String>();
        for (Writer w:new List<Writer>{new Shared(),new Unshared()}) {
            for (Boolean mine:new List<Boolean>{false,true}) {
                for (String mode:new List<String>{'default','user','system'}) {
                    List<SObject> records=new List<SObject>{new Product2(Name='Catalog'),new Pricebook2(Name='Prices'),new Account(Name='Customer')};
                    if (!mine) Database.insert(records,AccessLevel.SYSTEM_MODE);
                    System.runAs(u) {
                        if (mine) Database.insert(records,AccessLevel.SYSTEM_MODE);
                        for (SObject row:records) {
                            String s=mode+' '+String.valueOf(row.getSObjectType())+' ';
                            try { w.remove(row,mode); s+='ok'; }
                            catch (DmlException e) { s+=String.valueOf(e.getDmlType(0)); }
                            catch (Exception e) { s+=e.getTypeName(); }
                            results.add(s);
                        }
                    }
                }
            }
        }
        System.assert(false,'writes '+String.join(results,' | '));
    }
}
