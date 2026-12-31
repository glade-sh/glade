@IsTest private class NtTest {
    @IsTest static void get_plain() { System.assert(false, 'OBS ' + NtKit.go('get', 'plain')); }
    @IsTest static void get_fault() { System.assert(false, 'OBS ' + NtKit.go('get', 'fault')); }
    @IsTest static void rec_plain() { System.assert(false, 'OBS ' + NtKit.go('rec', 'plain')); }
    @IsTest static void rec_fault() { System.assert(false, 'OBS ' + NtKit.go('rec', 'fault')); }
    @IsTest static void getNone_plain() { System.assert(false, 'OBS ' + NtKit.go('getNone', 'plain')); }
    @IsTest static void getNone_fault() { System.assert(false, 'OBS ' + NtKit.go('getNone', 'fault')); }
    @IsTest static void typeGone_plain() { System.assert(false, 'OBS ' + NtKit.go('typeGone', 'plain')); }
    @IsTest static void typeGone_fault() { System.assert(false, 'OBS ' + NtKit.go('typeGone', 'fault')); }
    @IsTest static void typeAccount_plain() { System.assert(false, 'OBS ' + NtKit.go('typeAccount', 'plain')); }
    @IsTest static void typeAccount_fault() { System.assert(false, 'OBS ' + NtKit.go('typeAccount', 'fault')); }
    @IsTest static void typeText_plain() { System.assert(false, 'OBS ' + NtKit.go('typeText', 'plain')); }
    @IsTest static void typeText_fault() { System.assert(false, 'OBS ' + NtKit.go('typeText', 'fault')); }
    @IsTest static void typeNull_plain() { System.assert(false, 'OBS ' + NtKit.go('typeNull', 'plain')); }
    @IsTest static void typeNull_fault() { System.assert(false, 'OBS ' + NtKit.go('typeNull', 'fault')); }
    @IsTest static void recipNone_plain() { System.assert(false, 'OBS ' + NtKit.go('recipNone', 'plain')); }
    @IsTest static void recipNone_fault() { System.assert(false, 'OBS ' + NtKit.go('recipNone', 'fault')); }
    @IsTest static void recipGone_plain() { System.assert(false, 'OBS ' + NtKit.go('recipGone', 'plain')); }
    @IsTest static void recipGone_fault() { System.assert(false, 'OBS ' + NtKit.go('recipGone', 'fault')); }
    @IsTest static void recipInactive_plain() { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = new User(LastName = 'off', Alias = 'ntoff', Email = 'nt@example.invalid', Username = 'off' + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8', IsActive = false); insert u; Group g = new Group(Name = 'NtQ', Type = 'Queue'); insert g; NtKit.inactive = u.Id; NtKit.queue = g.Id; } System.assert(false, 'OBS ' + NtKit.go('recipInactive', 'plain')); }
    @IsTest static void recipInactive_fault() { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = new User(LastName = 'off', Alias = 'ntoff', Email = 'nt@example.invalid', Username = 'off' + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8', IsActive = false); insert u; Group g = new Group(Name = 'NtQ', Type = 'Queue'); insert g; NtKit.inactive = u.Id; NtKit.queue = g.Id; } System.assert(false, 'OBS ' + NtKit.go('recipInactive', 'fault')); }
    @IsTest static void recipAccount_plain() { System.assert(false, 'OBS ' + NtKit.go('recipAccount', 'plain')); }
    @IsTest static void recipAccount_fault() { System.assert(false, 'OBS ' + NtKit.go('recipAccount', 'fault')); }
    @IsTest static void recipQueue_plain() { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = new User(LastName = 'off', Alias = 'ntoff', Email = 'nt@example.invalid', Username = 'off' + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8', IsActive = false); insert u; Group g = new Group(Name = 'NtQ', Type = 'Queue'); insert g; NtKit.inactive = u.Id; NtKit.queue = g.Id; } System.assert(false, 'OBS ' + NtKit.go('recipQueue', 'plain')); }
    @IsTest static void recipQueue_fault() { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = new User(LastName = 'off', Alias = 'ntoff', Email = 'nt@example.invalid', Username = 'off' + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8', IsActive = false); insert u; Group g = new Group(Name = 'NtQ', Type = 'Queue'); insert g; NtKit.inactive = u.Id; NtKit.queue = g.Id; } System.assert(false, 'OBS ' + NtKit.go('recipQueue', 'fault')); }
    @IsTest static void recipText_plain() { System.assert(false, 'OBS ' + NtKit.go('recipText', 'plain')); }
    @IsTest static void recipText_fault() { System.assert(false, 'OBS ' + NtKit.go('recipText', 'fault')); }
    @IsTest static void titleNull_plain() { System.assert(false, 'OBS ' + NtKit.go('titleNull', 'plain')); }
    @IsTest static void titleNull_fault() { System.assert(false, 'OBS ' + NtKit.go('titleNull', 'fault')); }
    @IsTest static void bodyNull_plain() { System.assert(false, 'OBS ' + NtKit.go('bodyNull', 'plain')); }
    @IsTest static void bodyNull_fault() { System.assert(false, 'OBS ' + NtKit.go('bodyNull', 'fault')); }
    @IsTest static void bothNull_plain() { System.assert(false, 'OBS ' + NtKit.go('bothNull', 'plain')); }
    @IsTest static void bothNull_fault() { System.assert(false, 'OBS ' + NtKit.go('bothNull', 'fault')); }
    @IsTest static void bodyLong_plain() { System.assert(false, 'OBS ' + NtKit.go('bodyLong', 'plain')); }
    @IsTest static void bodyLong_fault() { System.assert(false, 'OBS ' + NtKit.go('bodyLong', 'fault')); }
    @IsTest static void targetNull_plain() { System.assert(false, 'OBS ' + NtKit.go('targetNull', 'plain')); }
    @IsTest static void targetNull_fault() { System.assert(false, 'OBS ' + NtKit.go('targetNull', 'fault')); }
    @IsTest static void targetGone_plain() { System.assert(false, 'OBS ' + NtKit.go('targetGone', 'plain')); }
    @IsTest static void targetGone_fault() { System.assert(false, 'OBS ' + NtKit.go('targetGone', 'fault')); }
    @IsTest static void targetText_plain() { System.assert(false, 'OBS ' + NtKit.go('targetText', 'plain')); }
    @IsTest static void targetText_fault() { System.assert(false, 'OBS ' + NtKit.go('targetText', 'fault')); }
    @IsTest static void base_plain() { System.assert(false, 'OBS ' + NtKit.go('base', 'plain')); }
    @IsTest static void quick_plain() { System.assert(false, 'OBS ' + NtKit.go('quick', 'plain')); }
    @IsTest static void quick_fault() { System.assert(false, 'OBS ' + NtKit.go('quick', 'fault')); }
}
