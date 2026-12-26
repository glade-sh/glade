@IsTest
private class TprReadContactT {
    static void code(String at, Contact r) {
        try { TprLog.add(at + ' AccountId set = ' + TprLog.v(r.AccountId != null)); } catch (Exception e) { TprLog.fail(at + ' AccountId set', e); }
        try { TprLog.add(at + ' Account==null = ' + TprLog.v(r.Account == null)); } catch (Exception e) { TprLog.fail(at + ' Account==null', e); }
        try { TprLog.add(at + ' Account = ' + TprLog.v(r.Account)); } catch (Exception e) { TprLog.fail(at + ' Account', e); }
        try { TprLog.add(at + ' Account.Name = ' + TprLog.v(r.Account.Name)); } catch (Exception e) { TprLog.fail(at + ' Account.Name', e); }
        try { TprLog.add(at + ' Account.ParentId = ' + TprLog.v(r.Account.ParentId)); } catch (Exception e) { TprLog.fail(at + ' Account.ParentId', e); }
        try { TprLog.add(at + ' Account.get(ParentId) = ' + TprLog.v(r.Account.get('ParentId'))); } catch (Exception e) { TprLog.fail(at + ' Account.get(ParentId)', e); }
        try { TprLog.add(at + ' Account.Parent==null = ' + TprLog.v(r.Account.Parent == null)); } catch (Exception e) { TprLog.fail(at + ' Account.Parent==null', e); }
        try { TprLog.add(at + ' Account.Parent = ' + TprLog.v(r.Account.Parent)); } catch (Exception e) { TprLog.fail(at + ' Account.Parent', e); }
        try { TprLog.add(at + ' Account.Parent.Name = ' + TprLog.v(r.Account.Parent.Name)); } catch (Exception e) { TprLog.fail(at + ' Account.Parent.Name', e); }
        try { TprLog.add(at + ' Account.getSObject(Parent) = ' + TprLog.v(r.Account.getSObject('Parent'))); } catch (Exception e) { TprLog.fail(at + ' Account.getSObject(Parent)', e); }
        try { TprLog.add(at + ' Account.Id==key = ' + TprLog.v(r.Account.Id == r.AccountId)); } catch (Exception e) { TprLog.fail(at + ' Account.Id==key', e); }
    }
    static void one(String name, Account a) {
        Contact c = new Contact(LastName = name, AccountId = a == null ? null : a.Id); insert c;
        code('unqueried ' + name, c);
        code('queried ' + name, [SELECT Account.Name FROM Contact WHERE Id = :c.Id]);
    }
    @IsTest static void accountWithParent() { Account top = new Account(Name = 'top'); insert top; Account a = new Account(Name = 'under', ParentId = top.Id); insert a; one('withParent', a); TprLog.done(); }
    @IsTest static void accountWithoutParent() { Account a = new Account(Name = 'lone'); insert a; one('noParent', a); TprLog.done(); }
    @IsTest static void noAccount() { one('noAccount', null); TprLog.done(); }
}