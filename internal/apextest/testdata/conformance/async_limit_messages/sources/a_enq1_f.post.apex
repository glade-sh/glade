String key = 'ANON-FUTURE-1-__A__';
String children = key + '-%';
List<AsyncApexJob> jobs = [SELECT Status, ExtendedStatus FROM AsyncApexJob WHERE JobType = 'Future' AND ApexClass.Name = 'FutureEnqueue__A__' ORDER BY CreatedDate DESC LIMIT 1];
if (jobs.isEmpty() || (jobs[0].Status != 'Completed' && jobs[0].Status != 'Failed')) {
    obs = 'PENDING';
} else {
    List<Account> parents = [SELECT Description FROM Account WHERE Name = :key];
    obs = jobs[0].Status + '|' + jobs[0].ExtendedStatus + '|' + (parents.isEmpty() ? 'NOREC' : parents[0].Description) + '|' + [SELECT COUNT() FROM Account WHERE Name LIKE :children];
}
