@IsTest
private class TprReadCaseT {
    static void code(String at, Case r) {
        try { TprLog.add(at + ' OwnerId set = ' + TprLog.v(r.OwnerId != null)); } catch (Exception e) { TprLog.fail(at + ' OwnerId set', e); }
        try { TprLog.add(at + ' Owner==null = ' + TprLog.v(r.Owner == null)); } catch (Exception e) { TprLog.fail(at + ' Owner==null', e); }
        try { TprLog.add(at + ' Owner = ' + TprLog.v(r.Owner)); } catch (Exception e) { TprLog.fail(at + ' Owner', e); }
        try { TprLog.add(at + ' Owner.Name = ' + TprLog.v(r.Owner.Name)); } catch (Exception e) { TprLog.fail(at + ' Owner.Name', e); }
        try { TprLog.add(at + ' Owner.Id==key = ' + TprLog.v(r.Owner.Id == r.OwnerId)); } catch (Exception e) { TprLog.fail(at + ' Owner.Id==key', e); }
        try { TprLog.add(at + ' Owner.Type = ' + TprLog.v(r.Owner.Type)); } catch (Exception e) { TprLog.fail(at + ' Owner.Type', e); }
        try { TprLog.add(at + ' getSObject(Owner) = ' + TprLog.v(r.getSObject('Owner'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Owner)', e); }
        try { TprLog.add(at + ' Owner.FirstName = ' + TprLog.v(r.Owner.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Owner.FirstName', e); }
    }
    static Id queue() { return [SELECT Id FROM Group WHERE DeveloperName = 'TprQueue' AND Type = 'Queue'].Id; }
    static void save(String name, Id owner) {
        Case c = new Case(Subject = name); if (owner != null) c.OwnerId = owner;
        try { insert c; code('code after insert ' + name, c); update c; code('code after update ' + name, c); } catch (Exception e) { TprLog.fail(name, e); }
    }
    static void queried(String name, Id owner) {
        Case c = new Case(Subject = name, OwnerId = owner); insert c;
        code('queried Owner.Name ' + name, [SELECT Subject, Owner.Name FROM Case WHERE Id = :c.Id]);
        code('queried Id only ' + name, [SELECT Id FROM Case WHERE Id = :c.Id]);
    }
    @IsTest static void userOwner() { Id q = queue(); TprLog.live = true; save('user', UserInfo.getUserId()); TprLog.done(); }
    @IsTest static void queueOwner() { Id q = queue(); TprLog.live = true; save('queue', q); TprLog.done(); }
    @IsTest static void defaultOwner() { TprLog.live = true; save('default', null); TprLog.done(); }
    @IsTest static void queriedUser() { queried('user', UserInfo.getUserId()); TprLog.done(); }
    @IsTest static void queriedQueue() { queried('queue', queue()); TprLog.done(); }
}