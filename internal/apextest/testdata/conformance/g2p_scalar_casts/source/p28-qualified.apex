Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<System.Id> typed = new List<System.Id>{};
    List<Object> viewed = (List<Object>)typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Id0');
}
{
    List<System.Decimal> typed = new List<System.Decimal>{};
    List<Object> viewed = (List<Object>)typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal0');
}
{
    List<System.Date> typed = new List<System.Date>{};
    List<Object> viewed = (List<Object>)typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Date0');
}
{
    List<System.Datetime> typed = new List<System.Datetime>{};
    List<Object> viewed = (List<Object>)typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Datetime0');
}
{
    List<System.Boolean> typed = new List<System.Boolean>{};
    List<Object> viewed = (List<Object>)typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            Account record = (Account) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean0');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
