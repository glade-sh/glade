Contact entry = new Contact();
List<String> answers = new List<String>();
String body = '{"Contacts":{"records":[]}}';
for (Type target : new List<Type>{User.class, Account.class}) {
    try {
        JSON.deserializeStrict(body, target);
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage());
    }
    try {
        answers.add(JSON.serialize(JSON.deserialize(body, target)));
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage());
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
