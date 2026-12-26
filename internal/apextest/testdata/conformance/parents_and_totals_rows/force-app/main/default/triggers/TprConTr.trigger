trigger TprConTr on Contact (before insert, after insert) {
    if (TprLog.live) {
        TprLog.add('contact ' + (Trigger.isBefore ? 'before' : 'after') + ' x' + Trigger.size);
        for (Contact c : Trigger.new) {
            try { TprLog.add('  in trigger' + ' AccountId set = ' + TprLog.v(c.AccountId != null)); } catch (Exception e) { TprLog.fail('  in trigger' + ' AccountId set', e); }
            try { TprLog.add('  in trigger' + ' Account = ' + TprLog.v(c.Account)); } catch (Exception e) { TprLog.fail('  in trigger' + ' Account', e); }
            try { TprLog.add('  in trigger' + ' Account.TprExt__c = ' + TprLog.v(c.Account.TprExt__c)); } catch (Exception e) { TprLog.fail('  in trigger' + ' Account.TprExt__c', e); }
        }
    }
}