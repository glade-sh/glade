List<String> answers = new List<String>();
for (String input : new List<String>{
    '{"records":[]}', '{"records":[{}]}',
    '{"done":true,"records":[]}', '{"totalSize":7,"records":[{}]}',
    '{"done":false,"totalSize":4,"records":[]}', '{"totalSize":2,"done":true}'
}) {
    String body = '{"Contacts":' + input + '}';
    try {
        Object loose = JSON.deserialize(body, Account.class);
        Object strict = JSON.deserializeStrict(body, Account.class);
        answers.add(JSON.serialize(loose) + '=' + (JSON.serialize(strict) == JSON.serialize(loose)));
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage());
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
