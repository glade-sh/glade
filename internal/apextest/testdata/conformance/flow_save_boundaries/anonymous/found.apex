String answers = 'ROWS';
for (String name : new List<String>{'DeleteFirst','DeleteAll','UpdateFirst','UpdateAll'}) {
    insert new List<Account>{new Account(Name=name),new Account(Name=name)};
    SaveWatch.events = '';
    Integer statements = Limits.getDmlStatements(), rows = Limits.getDmlRows();
    Flow.Interview.createInterview(name,new Map<String,Object>()).start();
    answers += '\n' + name + ': ' + SaveWatch.report(statements,rows) +
        ' left ' + [SELECT count() FROM Account WHERE Name=:name];
}
System.assert(false,answers);
