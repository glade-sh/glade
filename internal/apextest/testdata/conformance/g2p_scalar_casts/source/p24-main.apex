Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<Long> typed = new List<Long>{};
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
    outcomes.get(result).add('Long0');
}
{
    List<Long> typed = new List<Long>{2L};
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
    outcomes.get(result).add('Long1');
}
{
    List<Long> typed = new List<Long>{2L, 2L};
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
    outcomes.get(result).add('Long2');
}
{
    List<Double> typed = new List<Double>{};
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
    outcomes.get(result).add('Double0');
}
{
    List<Double> typed = new List<Double>{2.5};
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
    outcomes.get(result).add('Double1');
}
{
    List<Double> typed = new List<Double>{2.5, 2.5};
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
    outcomes.get(result).add('Double2');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
