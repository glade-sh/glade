List<String> outcomes = new List<String>();
for (String clause : new List<String>{'order', 'where'}) {
    G4LeadBindHelper.outcome = 'not-run';
    List<Account> rows = [SELECT Id FROM Account WHERE Name = :G4LeadBindHelper.lookup(clause) LIMIT 1];
    outcomes.add(clause + '=' + G4LeadBindHelper.outcome);
}
System.debug('G4BIND ' + String.join(outcomes, ' | '));
