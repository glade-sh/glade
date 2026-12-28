List<String> answers = new List<String>();
for (String selection : new List<String>{
    'What.Industry FROM Event',
    'Event.What.Industry FROM EventRelation',
    'Event.What.Name, Event.What.Type, Event.Who.LastName FROM EventRelation',
    'EventRelation.Event.What.Industry FROM EventRelation',
    'r.Event.What.AnnualRevenue FROM EventRelation r',
    'EventRelation.Event.What.Name FROM EventRelation',
    'r.Event.What.Name FROM EventRelation r',
    'Event.Account.Owner.Name FROM EventRelation',
    'Event.Owner.Name FROM EventRelation',
    'Event.Account.Industry FROM EventRelation',
    'Id,(SELECT Event.What.Industry FROM EventRelations) FROM Event',
    'Id,(SELECT Event.What.Name FROM EventRelations) FROM Event'
}) {
    try {
        Database.query('SELECT '+selection+' WHERE Id = null');
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName()+' '+e.getMessage().substringBefore('. If'));
    }
}
System.debug('OBS|'+String.join(answers,' / '));
