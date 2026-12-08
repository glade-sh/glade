Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<Blob> typed = new List<Blob>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Blob0');
}
{
    List<Blob> typed = new List<Blob>{Blob.valueOf('plum')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Blob1');
}
{
    List<Blob> typed = new List<Blob>{Blob.valueOf('plum'), Blob.valueOf('plum')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Blob2');
}
{
    List<Time> typed = new List<Time>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Time0');
}
{
    List<Time> typed = new List<Time>{Time.newInstance(9, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Time1');
}
{
    List<Time> typed = new List<Time>{Time.newInstance(9, 0, 0, 0), Time.newInstance(9, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Time2');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
