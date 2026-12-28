@IsTest private class ReferenceInsertTest {
    interface Saver { String save(SObject row, Boolean change, Boolean partial); }
    class DefaultSaver implements Saver {
        public String save(SObject row, Boolean change, Boolean partial) {
            try {
                if (partial) {
                    Database.SaveResult result = change ? Database.update(row, false) : Database.insert(row, false);
                    if (!result.isSuccess()) return String.valueOf(result.getErrors()[0].getStatusCode());
                } else if (change) {
                    update row;
                } else {
                    insert row;
                }
                return 'saved';
            } catch (DmlException e) {
                return String.valueOf(e.getDmlType(0));
            } catch (Exception e) {
                return e.getTypeName();
            }
        }
    }
    with sharing class SharingSaver implements Saver {
        public String save(SObject row, Boolean change, Boolean partial) {
            try {
                if (partial) {
                    Database.SaveResult result = change ? Database.update(row, false) : Database.insert(row, false);
                    if (!result.isSuccess()) return String.valueOf(result.getErrors()[0].getStatusCode());
                } else if (change) {
                    update row;
                } else {
                    insert row;
                }
                return 'saved';
            } catch (DmlException e) {
                return String.valueOf(e.getDmlType(0));
            } catch (Exception e) {
                return e.getTypeName();
            }
        }
    }
    without sharing class SystemSaver implements Saver {
        public String save(SObject row, Boolean change, Boolean partial) {
            try {
                if (partial) {
                    Database.SaveResult result = change ? Database.update(row, false) : Database.insert(row, false);
                    if (!result.isSuccess()) return String.valueOf(result.getErrors()[0].getStatusCode());
                } else if (change) {
                    update row;
                } else {
                    insert row;
                }
                return 'saved';
            } catch (DmlException e) {
                return String.valueOf(e.getDmlType(0));
            } catch (Exception e) {
                return e.getTypeName();
            }
        }
    }

    static User make(String profile, Id role, Id person) {
        String suffix = String.valueOf(Crypto.getRandomInteger());
        User actor = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id,
            UserRoleId = role, ContactId = person, LastName = 'Reader', Alias = 'reader',
            Email = 'reader' + '@example.invalid', Username = 'reader' + suffix + '@example.invalid',
            TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert actor;
        return actor;
    }

    static User actor(String kind) {
        if (kind == 'guest') return [SELECT Id, UserType FROM User WHERE UserType = 'Guest' LIMIT 1];
        if (kind == 'standard') return make('Standard User', null, null);
        UserRole role = new UserRole(Name = 'Store'); insert role;
        User owner = make('System Administrator', role.Id, null);
        Contact person;
        System.runAs(owner) {
            Account home = new Account(Name = 'Home'); insert home;
            person = new Contact(LastName = 'Member', AccountId = home.Id); insert person;
        }
        User member;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            member = make('Customer Community User', null, person.Id);
        }
        return member;
    }

    static SObject parent(String target) {
        if (target == 'Shelf') return new Shelf__c(Name = 's');
        if (target == 'Open') return new Open__c(Name = 'o');
        if (target == 'Closed') return new Closed__c(Name = 'c');
        return new Account(Name = 'a');
    }

    static SObject child(String target, String op, Id key) {
        if (op == 'contact') return new Contact(LastName = 'c', AccountId = key);
        if (op == 'detail') {
            if (target == 'Shelf') return new ShelfDetail__c(Name = 'd', M1__c = key);
            if (target == 'Open') return new OpenDetail__c(Name = 'd', M1__c = key);
            if (target == 'Closed') return new ClosedDetail__c(Name = 'd', M1__c = key);
            return new AccountDetail__c(Name = 'd', M1__c = key);
        }
        Item__c item = new Item__c(Name = 'i');
        if (op != 'empty') item.put(target + '__c', key);
        return item;
    }

    with sharing class Reader {
        public Integer visible(String target, Id key) {
            String obj = target == 'Account' ? target : target + '__c';
            return Database.countQuery('SELECT COUNT() FROM ' + obj + ' WHERE Id = :key');
        }
    }

    static void check(String kind, String target, Boolean own) {
        User u = actor(kind);
        SObject p = parent(target);
        if (!own) {
            System.runAs(new User(Id = UserInfo.getUserId())) { insert p; }
        }
        List<String> observations = new List<String>();
        System.runAs(u) {
            if (own) {
                String creation = new DefaultSaver().save(p, false, false);
                System.assertEquals('saved', creation, 'PARENT|' + creation);
            }
            try {
                observations.add('seen=' + new Reader().visible(target, p.Id));
            } catch (Exception e) {
                observations.add('seen=' + e.getTypeName());
            }
            List<String> ops = new List<String>{'insert', 'detail', 'update'};
            if (target == 'Shelf') ops.add('empty');
            if (target == 'Account') ops.add('contact');
            for (String op : ops) {
                List<String> answers = new List<String>();
                for (Saver saver : new List<Saver>{new DefaultSaver(), new SharingSaver(), new SystemSaver()}) {
                    for (Boolean partial : new List<Boolean>{false, true}) {
                        SObject row = child(target, op, p.Id);
                        if (op == 'update') {
                            Item__c original = new Item__c(Name = 'u');
                            String setup = new DefaultSaver().save(original, false, false);
                            if (setup != 'saved') { answers.add('setup:' + setup); continue; }
                            row.Id = original.Id;
                        }
                        answers.add(saver.save(row, op == 'update', partial));
                    }
                }
                observations.add(op + '=' + String.join(answers, ','));
            }
        }
        System.assert(false, 'REF|' + String.join(observations, '|'));
    }

    @IsTest static void guestShelfForeign() { check('guest', 'Shelf', false); }
    @IsTest static void guestShelfOwn() { check('guest', 'Shelf', true); }
    @IsTest static void guestOpenForeign() { check('guest', 'Open', false); }
    @IsTest static void guestOpenOwn() { check('guest', 'Open', true); }
    @IsTest static void guestClosedForeign() { check('guest', 'Closed', false); }
    @IsTest static void guestClosedOwn() { check('guest', 'Closed', true); }
    @IsTest static void guestAccountForeign() { check('guest', 'Account', false); }
    @IsTest static void guestAccountOwn() { check('guest', 'Account', true); }
    @IsTest static void communityShelfForeign() { check('community', 'Shelf', false); }
    @IsTest static void communityShelfOwn() { check('community', 'Shelf', true); }
    @IsTest static void communityOpenForeign() { check('community', 'Open', false); }
    @IsTest static void communityOpenOwn() { check('community', 'Open', true); }
    @IsTest static void communityClosedForeign() { check('community', 'Closed', false); }
    @IsTest static void communityClosedOwn() { check('community', 'Closed', true); }
    @IsTest static void communityAccountForeign() { check('community', 'Account', false); }
    @IsTest static void communityAccountOwn() { check('community', 'Account', true); }
    @IsTest static void standardShelfForeign() { check('standard', 'Shelf', false); }
    @IsTest static void standardShelfOwn() { check('standard', 'Shelf', true); }
    @IsTest static void standardOpenForeign() { check('standard', 'Open', false); }
    @IsTest static void standardOpenOwn() { check('standard', 'Open', true); }
    @IsTest static void standardClosedForeign() { check('standard', 'Closed', false); }
    @IsTest static void standardClosedOwn() { check('standard', 'Closed', true); }
    @IsTest static void standardAccountForeign() { check('standard', 'Account', false); }
    @IsTest static void standardAccountOwn() { check('standard', 'Account', true); }
}
