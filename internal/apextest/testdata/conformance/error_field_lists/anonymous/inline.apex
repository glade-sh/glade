try {
    insert new Account();
} catch (DmlException failure) {
    List<String> fields = failure.getDmlFieldNames(0);
    List<String> copied = fields.clone();
    copied.clear();
    String answer = fields.size() + ' ' + copied.size();
    try {
        fields.clear();
        answer += ' ' + fields.size();
    } catch (Exception e) {
        answer += ' caught ' + e.getTypeName();
    }
    System.debug('OBS|' + answer);
}
