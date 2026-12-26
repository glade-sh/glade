@IsTest
private class TprReadTaskT {
    static void code(String at, Task r) {
        try { TprLog.add(at + ' Who==null = ' + TprLog.v(r.Who == null)); } catch (Exception e) { TprLog.fail(at + ' Who==null', e); }
        try { TprLog.add(at + ' Who = ' + TprLog.v(r.Who)); } catch (Exception e) { TprLog.fail(at + ' Who', e); }
        try { TprLog.add(at + ' Who.Name = ' + TprLog.v(r.Who.Name)); } catch (Exception e) { TprLog.fail(at + ' Who.Name', e); }
        try { TprLog.add(at + ' Who.Id==key = ' + TprLog.v(r.Who.Id == r.WhoId)); } catch (Exception e) { TprLog.fail(at + ' Who.Id==key', e); }
        try { TprLog.add(at + ' Who.Type = ' + TprLog.v(r.Who.Type)); } catch (Exception e) { TprLog.fail(at + ' Who.Type', e); }
        try { TprLog.add(at + ' getSObject(Who) = ' + TprLog.v(r.getSObject('Who'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Who)', e); }
        try { TprLog.add(at + ' Who.FirstName = ' + TprLog.v(r.Who.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Who.FirstName', e); }
        try { TprLog.add(at + ' What==null = ' + TprLog.v(r.What == null)); } catch (Exception e) { TprLog.fail(at + ' What==null', e); }
        try { TprLog.add(at + ' What = ' + TprLog.v(r.What)); } catch (Exception e) { TprLog.fail(at + ' What', e); }
        try { TprLog.add(at + ' What.Name = ' + TprLog.v(r.What.Name)); } catch (Exception e) { TprLog.fail(at + ' What.Name', e); }
        try { TprLog.add(at + ' What.Id==key = ' + TprLog.v(r.What.Id == r.WhatId)); } catch (Exception e) { TprLog.fail(at + ' What.Id==key', e); }
        try { TprLog.add(at + ' What.Type = ' + TprLog.v(r.What.Type)); } catch (Exception e) { TprLog.fail(at + ' What.Type', e); }
        try { TprLog.add(at + ' getSObject(What) = ' + TprLog.v(r.getSObject('What'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(What)', e); }
        try { TprLog.add(at + ' Owner.Name = ' + TprLog.v(r.Owner.Name)); } catch (Exception e) { TprLog.fail(at + ' Owner.Name', e); }
        try { TprLog.add(at + ' Owner.FirstName = ' + TprLog.v(r.Owner.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Owner.FirstName', e); }
    }
    static void save(String name, Id who, Id what) {
        Task t = new Task(Subject = name, WhoId = who, WhatId = what);
        try { insert t; code('code after insert ' + name, t); update t; code('code after update ' + name, t); } catch (Exception e) { TprLog.fail(name, e); }
    }
    static Account acc() { Account a = new Account(Name = 'acc'); insert a; return a; }
    static Contact con() { Contact c = new Contact(FirstName = 'Cora', LastName = 'Con'); insert c; return c; }
    static Lead led() { Lead l = new Lead(FirstName = 'Lea', LastName = 'Led', Company = 'x'); insert l; return l; }
    @IsTest static void contactAndAccount() { Id who = con().Id, what = acc().Id; TprLog.live = true; save('contact', who, what); TprLog.done(); }
    @IsTest static void leadOnly() { Id who = led().Id; TprLog.live = true; save('lead', who, null); TprLog.done(); }
    @IsTest static void neither() { TprLog.live = true; save('neither', null, null); TprLog.done(); }
    @IsTest static void queriedNames() {
        Task t = new Task(Subject = 'q', WhoId = con().Id, WhatId = acc().Id); insert t;
        code('queried names', [SELECT Subject, Who.Name, What.Name, Owner.Name FROM Task WHERE Id = :t.Id]);
        code('queried Id only', [SELECT Id FROM Task WHERE Id = :t.Id]);
        TprLog.done();
    }
}