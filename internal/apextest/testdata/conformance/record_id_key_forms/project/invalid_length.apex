List<String> results = new List<String>();
try {
    Id key = (Id)'tooShort';
    results.add('accepted');
} catch (Exception e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
System.assert(false, 'OBS|' + String.join(results, '|'));
