@IsTest
private class TprReadKidT {
    static void code(String at, TprKid__c r) {
        try { TprLog.add(at + ' Parent__r==null = ' + TprLog.v(r.Parent__r == null)); } catch (Exception e) { TprLog.fail(at + ' Parent__r==null', e); }
        try { TprLog.add(at + ' Parent__r = ' + TprLog.v(r.Parent__r)); } catch (Exception e) { TprLog.fail(at + ' Parent__r', e); }
        try { TprLog.add(at + ' Parent__r.Name = ' + TprLog.v(r.Parent__r.Name)); } catch (Exception e) { TprLog.fail(at + ' Parent__r.Name', e); }
        try { TprLog.add(at + ' Parent__r.Id==key = ' + TprLog.v(r.Parent__r.Id == r.Parent__c)); } catch (Exception e) { TprLog.fail(at + ' Parent__r.Id==key', e); }
        try { TprLog.add(at + ' Parent__r.Code__c = ' + TprLog.v(r.Parent__r.Code__c)); } catch (Exception e) { TprLog.fail(at + ' Parent__r.Code__c', e); }
        try { TprLog.add(at + ' getSObject(Parent__r) = ' + TprLog.v(r.getSObject('Parent__r'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Parent__r)', e); }
        try { TprLog.add(at + ' Look__r==null = ' + TprLog.v(r.Look__r == null)); } catch (Exception e) { TprLog.fail(at + ' Look__r==null', e); }
        try { TprLog.add(at + ' Look__r = ' + TprLog.v(r.Look__r)); } catch (Exception e) { TprLog.fail(at + ' Look__r', e); }
        try { TprLog.add(at + ' Look__r.Name = ' + TprLog.v(r.Look__r.Name)); } catch (Exception e) { TprLog.fail(at + ' Look__r.Name', e); }
        try { TprLog.add(at + ' Look__r.Id==key = ' + TprLog.v(r.Look__r.Id == r.Look__c)); } catch (Exception e) { TprLog.fail(at + ' Look__r.Id==key', e); }
        try { TprLog.add(at + ' Look__r.Code__c = ' + TprLog.v(r.Look__r.Code__c)); } catch (Exception e) { TprLog.fail(at + ' Look__r.Code__c', e); }
        try { TprLog.add(at + ' getSObject(Look__r) = ' + TprLog.v(r.getSObject('Look__r'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Look__r)', e); }
    }
    @IsTest static void savedRecords() {
        TprParent__c a = new TprParent__c(Name = 'first', Code__c = 'a'), b = new TprParent__c(Name = 'second', Code__c = 'b'); insert new List<TprParent__c>{a, b};
        TprLog.live = true;
        TprKid__c k = new TprKid__c(Name = 'set', Parent__c = a.Id, Look__c = b.Id); insert k; code('code after insert set', k);
        update k; code('code after update set', k);
        TprKid__c n = new TprKid__c(Name = 'empty', Parent__c = a.Id); insert n; code('code after insert empty', n);
        TprLog.done();
    }
}