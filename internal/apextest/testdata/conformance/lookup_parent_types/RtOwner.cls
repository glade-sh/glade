@IsTest
private class RtOwner {
    static String show(String title, SObject r) { SObject p = r.getSObject('Owner'); return title + ': ' + (p == null ? 'null' : 'type=' + p.getSObjectType() + ' json=' + JSON.serialize(p).substringBetween('"type":"', '"') + (p instanceof User ? ' isUser' : '') + (p.isSet('Name') ? ' name' : '')); }
    static void go(Id o, String who) {
        List<String> l = new List<String>(); insert new Case(Subject = 's', OwnerId = o); insert new Lead(LastName = 'l', Company = 'c', OwnerId = o); insert new RtOwn__c(Name = 'r', OwnerId = o); Account a = new Account(Name = 'a'); insert a; insert new Task(Subject = 't', WhatId = a.Id, OwnerId = o); insert new Event(Subject = 'e', OwnerId = o, DurationInMinutes = 5, ActivityDateTime = Datetime.now());
        for (String s : new List<String>{ 'Case', 'Lead', 'RtOwn__c', 'Task', 'Event' }) { l.add(show(s + ' Owner.Name', Database.query('SELECT Owner.Name FROM ' + s + ' LIMIT 1'))); l.add(show(s + ' Owner.Type', Database.query('SELECT Owner.Type FROM ' + s + ' LIMIT 1'))); l.add(show(s + ' TYPEOF', Database.query('SELECT TYPEOF Owner WHEN User THEN Name, Alias END FROM ' + s + ' LIMIT 1'))); }
        System.assert(false, 'OBS ' + String.join(l, ' ; '));
    }
    @IsTest static void runningUser() { go(UserInfo.getUserId(), 'running'); }
    @IsTest static void otherUser() { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = new User(Alias = 'rtown', LastName = 'Own', Email = 'own@example.invalid', Username = 'own' + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); insert u; } go(u.Id, 'other'); }
}
