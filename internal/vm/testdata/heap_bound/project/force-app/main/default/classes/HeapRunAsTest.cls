@IsTest
private class HeapRunAsTest {
    static User held;
    static List<User> heldList = new List<User>();

    static User fresh(String tag) {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        return new User(Alias = 'jdoe', Email = 'owned@example.invalid', EmailEncodingKey = 'UTF-8',
            LanguageLocaleKey = 'en_US', LastName = 'Doe', LocaleSidKey = 'en_US', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', Username = 'heaprunas.' + tag + '@example.invalid');
    }

    @IsTest static void localUser() {
        User u = fresh('local');
        List<String> pad = new List<String>{ 'a' };
        pad.add('b');
        System.runAs(u) {
            pad.add('c');
            pad.add('d');
        }
        pad.add('e');
        System.assertNotEquals(null, u.Id);
    }

    @IsTest static void listedUsers() {
        List<User> users = new List<User>{ fresh('l0'), fresh('l1'), fresh('l2') };
        Integer n = 0;
        n++;
        for (User u : users) {
            System.runAs(u) {
                n++;
                n++;
            }
        }
        n++;
        System.assertEquals(8, n);
    }

    @IsTest static void staticUser() {
        held = fresh('static');
        Integer n = 0;
        n++;
        System.runAs(held) {
            n++;
            n++;
        }
        n++;
        heldList.add(fresh('s0'));
        heldList.add(fresh('s1'));
        n++;
        n++;
        System.runAs(heldList[1]) {
            n++;
            n++;
        }
        n++;
    }

    @IsTest static void nestedBlocks() {
        User a = fresh('na');
        User b = fresh('nb');
        Map<String, User> byName = new Map<String, User>{ 'a' => a, 'b' => b };
        Integer n = 0;
        n++;
        System.runAs(byName.get('a')) {
            n++;
            System.runAs(byName.get('b')) {
                n++;
                n++;
            }
            n++;
        }
        n++;
        System.assertNotEquals(a.Id, b.Id);
    }

    @IsTest static void savedUserAndInactive() {
        User u = fresh('saved');
        insert u;
        Integer n = 0;
        n++;
        System.runAs(u) {
            n++;
            n++;
        }
        User off = fresh('off');
        off.IsActive = false;
        n++;
        n++;
        try {
            System.runAs(off) {
                n++;
            }
        } catch (Exception e) {
            n++;
        }
        n++;
        n++;
    }
}
