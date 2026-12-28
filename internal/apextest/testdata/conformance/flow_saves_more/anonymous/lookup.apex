String answers = 'ROWS';
for (Boolean reject : new List<Boolean>{false,true}) {
    String marker = 'Lookup' + reject;
    insert new Account(Name=marker);
    SaveTrace.refuse = reject;
    SaveTrace.events = '';
    Integer statements = Limits.getDmlStatements();
    Integer writes = Limits.getDmlRows();
    Invocable.Action action = Invocable.Action.createCustomAction('flow','DeleteLookup');
    action.setInvocationParameter('needle',marker);
    Invocable.Action.Result r = action.invoke()[0];
    SaveTrace.refuse = false;
    answers += '\n' + marker + ': ' + (r.isSuccess() ? 'done' : r.getErrors()[0].getCode()) +
        SaveTrace.events + ' dml ' + (Limits.getDmlStatements()-statements) + ' rows ' + (Limits.getDmlRows()-writes) +
        ' left ' + [SELECT count() FROM Account WHERE Name=:marker];
}
System.assert(false, answers);
