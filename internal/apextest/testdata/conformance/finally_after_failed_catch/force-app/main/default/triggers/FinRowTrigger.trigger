trigger FinRowTrigger on FinRow__c (before insert, after insert) {
    String name = Trigger.new[0].Name;
    if (name == (Trigger.isBefore ? 'before body' : 'after body')) {
        try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); }
    }
    if (Trigger.isBefore && name == 'before throw') {
        try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); throw new IllegalArgumentException('second'); } finally { FinRun.add('finally'); }
    }
    if (Trigger.isBefore && name == 'before handler') { FinRun.callInCatch(); }
    if (Trigger.isBefore && name == 'before no catch') { try { FinRun.fail('first'); } finally { FinRun.add('finally'); } }
    if (Trigger.isBefore && name == 'before error') { try { FinRun.fail('first'); } catch (Exception e) { Trigger.new[0].addError('refused'); FinRun.fail('second'); } finally { FinRun.add('finally'); } }
}
