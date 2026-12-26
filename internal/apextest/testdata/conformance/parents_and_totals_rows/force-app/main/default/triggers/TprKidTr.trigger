trigger TprKidTr on TprKid__c (before insert, after insert, before update, after update) {
    if (TprLog.live) for (TprKid__c r : Trigger.new) {
        String at = (Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isInsert ? 'insert ' : 'update ') + r.Name;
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
}