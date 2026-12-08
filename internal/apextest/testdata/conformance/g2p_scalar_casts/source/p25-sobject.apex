Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<Id> typed = new List<Id>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Id0-SObject');
}
{
    List<Id> typed = new List<Id>{'001000000000001'};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Id1-SObject');
}
{
    List<Id> typed = new List<Id>{'001000000000001', '001000000000001'};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Id2-SObject');
}
{
    List<Decimal> typed = new List<Decimal>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal0-SObject');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal1-SObject');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25'), Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal2-SObject');
}
{
    List<Date> typed = new List<Date>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Date0-SObject');
}
{
    List<Date> typed = new List<Date>{Date.newInstance(2024, 1, 1)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Date1-SObject');
}
{
    List<Date> typed = new List<Date>{Date.newInstance(2024, 1, 1), Date.newInstance(2024, 1, 1)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Date2-SObject');
}
{
    List<Datetime> typed = new List<Datetime>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Datetime0-SObject');
}
{
    List<Datetime> typed = new List<Datetime>{Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Datetime1-SObject');
}
{
    List<Datetime> typed = new List<Datetime>{Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0), Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Datetime2-SObject');
}
{
    List<Boolean> typed = new List<Boolean>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean0-SObject');
}
{
    List<Boolean> typed = new List<Boolean>{true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean1-SObject');
}
{
    List<Boolean> typed = new List<Boolean>{true, true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            SObject record = (SObject) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean2-SObject');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
