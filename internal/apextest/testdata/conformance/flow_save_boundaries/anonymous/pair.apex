String answers = 'ROWS';
for (Boolean refuse : new List<Boolean>{true,false}) {
    SaveWatch.events = '';
    SaveWatch.reject = refuse;
    Integer statements = Limits.getDmlStatements(), rows = Limits.getDmlRows();
    Invocable.Action action = Invocable.Action.createCustomAction('flow','CreatePair');
    Invocable.Action.Result r = action.invoke()[0];
    answers += '\npair' + refuse + ': ' + (r.isSuccess() ? 'done' : r.getErrors()[0].getCode()) + ' ' +
        SaveWatch.report(statements,rows) + ' first ' + [SELECT count() FROM Account WHERE Name='first'] +
        ' second ' + [SELECT count() FROM Account WHERE Name='second'];
}
System.assert(false,answers);
