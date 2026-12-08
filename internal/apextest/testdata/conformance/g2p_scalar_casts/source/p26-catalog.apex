Map<String, List<String>> outcomes = new Map<String, List<String>>();
{
    List<Boolean> typed = new List<Boolean>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean0-G4CastCatalog__mdt');
}
{
    List<Boolean> typed = new List<Boolean>{true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean1-G4CastCatalog__mdt');
}
{
    List<Boolean> typed = new List<Boolean>{true, true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Boolean2-G4CastCatalog__mdt');
}
{
    List<Decimal> typed = new List<Decimal>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal0-G4CastCatalog__mdt');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal1-G4CastCatalog__mdt');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25'), Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = 'accepted';
        try {
            G4CastCatalog__mdt record = (G4CastCatalog__mdt) boxed;
            if (record == null) result = 'accepted:null';
        } catch (Exception failure) {
            result = failure.getTypeName() + ': ' + failure.getMessage();
        }
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('Decimal2-G4CastCatalog__mdt');
}
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
