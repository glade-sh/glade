Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<Id> typed = new List<Id>{null};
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
    outcomes.get(result).add('IdNull');
}
{
    List<Id> typed = new List<Id>{'001000000000001', '001000000000001', '001000000000001'};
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
    outcomes.get(result).add('IdTriple');
}
{
    List<Decimal> typed = new List<Decimal>{null};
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
    outcomes.get(result).add('DecimalNull');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25'), Decimal.valueOf('1.25'), Decimal.valueOf('1.25')};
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
    outcomes.get(result).add('DecimalTriple');
}
{
    List<Date> typed = new List<Date>{null};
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
    outcomes.get(result).add('DateNull');
}
{
    List<Date> typed = new List<Date>{Date.newInstance(2024, 1, 1), Date.newInstance(2024, 1, 1), Date.newInstance(2024, 1, 1)};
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
    outcomes.get(result).add('DateTriple');
}
{
    List<Datetime> typed = new List<Datetime>{null};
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
    outcomes.get(result).add('DatetimeNull');
}
{
    List<Datetime> typed = new List<Datetime>{Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0), Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0), Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0)};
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
    outcomes.get(result).add('DatetimeTriple');
}
{
    List<Boolean> typed = new List<Boolean>{null};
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
    outcomes.get(result).add('BooleanNull');
}
{
    List<Boolean> typed = new List<Boolean>{true, true, true};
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
    outcomes.get(result).add('BooleanTriple');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
