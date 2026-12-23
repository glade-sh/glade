@IsTest private class PswNameTest {
    static Map<String, String> expected = new Map<String, String>{'namePrecedence' => 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca', 'nameRunAs' => 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;ok', 'nameSharing' => 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca|FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca|FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca', 'nameThrowN' => '1:FIELD_INTEGRITY_EXCEPTION:Name', 'nameUpdateNull' => 'REQUIRED_FIELD_MISSING:Name:API Name is required', 'nameUpsert' => 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca', 'nameValues' => 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca;ok;ok;ok;REQUIRED_FIELD_MISSING:Name:API Name is required;STRING_TOO_LONG:Name:API Name: data value too large: aaaaaaaa;REQUIRED_FIELD_MISSING:Name:API Name is required;REQUIRED_FIELD_MISSING:Name:API Name is required'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    static PermissionSet ps(String n, String l) { return new PermissionSet(Name = n, Label = l); }
    private with sharing class WithS { String go() { return PswUtil.rows(Database.insert(new List<PermissionSet>{ps('zz with probe', 'PswWith')}, false)); } }
    private without sharing class WithoutS { String go() { return PswUtil.rows(Database.insert(new List<PermissionSet>{ps('zz without probe', 'PswWithout')}, false)); } }
    private inherited sharing class InheritedS { String go() { return PswUtil.rows(Database.insert(new List<PermissionSet>{ps('zz inh probe', 'PswInh')}, false)); } }
    @IsTest static void nameValues() {
        List<String> names = new List<String>{'_abc', 'a.b', 'a$b', 'a\'b', 'a#b', 'A1_b2', 'abc_1', 'Nomé', '', 'a'.repeat(81)};
        List<PermissionSet> sets = new List<PermissionSet>();
        for (Integer i = 0; i < names.size(); i++) sets.add(ps(names[i], 'PswVal' + i));
        sets.add(new PermissionSet(Name = null, Label = 'PswValNull'));
        sets.add(new PermissionSet(Label = 'PswValOmit'));
        check('nameValues', PswUtil.rows(Database.insert(sets, false)));
    }
    @IsTest static void namePrecedence() {
        List<PermissionSet> sets = new List<PermissionSet>{new PermissionSet(Name = 'zz prec probe'), new PermissionSet(Name = 'zz prec probe2', Label = 'x'.repeat(81))};
        check('namePrecedence', PswUtil.rows(Database.insert(sets, false)));
    }
    @IsTest static void nameUpdateNull() {
        PermissionSet p = ps('PswUpd', 'PswUpd');
        insert p;
        PermissionSet c = new PermissionSet(Id = p.Id);
        c.Name = null;
        check('nameUpdateNull', PswUtil.rows(Database.update(new List<PermissionSet>{c}, false)));
    }
    @IsTest static void nameRunAs() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            out = PswUtil.rows(Database.insert(new List<PermissionSet>{ps('zz runas probe', 'PswRunAs'), ps('PswRunAsOk', 'PswRunAsOk')}, false));
        }
        check('nameRunAs', out);
    }
    @IsTest static void nameSharing() {
        check('nameSharing', new WithS().go() + '|' + new WithoutS().go() + '|' + new InheritedS().go());
    }
    @IsTest static void nameUpsert() {
        PermissionSet p = ps('PswUps', 'PswUps');
        insert p;
        List<PermissionSet> rs = new List<PermissionSet>{ps('zz ups probe', 'PswUpsNew'), new PermissionSet(Id = p.Id, Name = 'zz ups probe2')};
        check('nameUpsert', PswUtil.urows(Database.upsert(rs, false)));
    }
    @IsTest static void nameThrowN() {
        List<PermissionSet> rs = new List<PermissionSet>{ps('PswN0', 'PswN0'), ps('PswN1', 'PswN1'), ps('zz n probe', 'PswN2'), ps('PswN3', 'PswN3')};
        check('nameThrowN', PswUtil.thrown(rs));
    }
}
