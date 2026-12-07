Integer before = Limits.getDmlStatements();
Id j = System.schedule('SWP-PJ-1', '0 0 0 1 1 ? 2099', new SwpSched());
System.pauseJobById(j);
Integer after = Limits.getDmlStatements();
String state = [SELECT State FROM CronTrigger WHERE Id=:j][0].State;
observed = 'PJ1 state=' + state + ' dml=' + (after - before);
