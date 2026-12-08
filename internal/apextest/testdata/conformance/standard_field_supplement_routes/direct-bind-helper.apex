List<String> outcomes = new List<String>();
for (String clause : new List<String>{'order', 'where'}) {
    G4LeadBindHelper.outcome = 'not-run';
    G4LeadBindHelper.lookup(clause);
    outcomes.add(clause + '=' + G4LeadBindHelper.outcome);
}
System.debug('G4BIND ' + String.join(outcomes, ' | '));
