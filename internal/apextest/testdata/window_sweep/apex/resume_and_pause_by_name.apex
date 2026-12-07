Id byId = System.schedule('SWP-PJ-resume', '0 0 0 1 1 ? 2099', new SwpSched());
System.pauseJobById(byId);
System.resumeJobById(byId);
String resumedById = [SELECT State FROM CronTrigger WHERE Id = :byId].State;

String name = 'SWP-PJ-by-name';
Id byName = System.schedule(name, '0 0 0 1 1 ? 2099', new SwpSched());
System.pauseJobByName(name);
String pausedByName = [SELECT State FROM CronTrigger WHERE Id = :byName].State;
System.resumeJobByName(name);
String resumedByName = [SELECT State FROM CronTrigger WHERE Id = :byName].State;
observed = 'PAUSE_RESUME_OBS|' + resumedById + '|' + pausedByName + '|' + resumedByName;
