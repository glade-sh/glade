Map<String, List<String>> outcomes = new Map<String, List<String>>();
String observation = G4CastCore__API__.account(new List<Object>());
outcomes.put(observation, new List<String>{'classControl'});
{
    List<Id> typed = new List<Id>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Id0');
}
{
    List<Id> typed = new List<Id>{'001000000000001'};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Id1');
}
{
    List<Id> typed = new List<Id>{'001000000000001', '001000000000001'};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Id2');
}
{
    List<Decimal> typed = new List<Decimal>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Decimal0');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Decimal1');
}
{
    List<Decimal> typed = new List<Decimal>{Decimal.valueOf('1.25'), Decimal.valueOf('1.25')};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Decimal2');
}
{
    List<Date> typed = new List<Date>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Date0');
}
{
    List<Date> typed = new List<Date>{Date.newInstance(2024, 1, 1)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Date1');
}
{
    List<Date> typed = new List<Date>{Date.newInstance(2024, 1, 1), Date.newInstance(2024, 1, 1)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Date2');
}
{
    List<Datetime> typed = new List<Datetime>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Datetime0');
}
{
    List<Datetime> typed = new List<Datetime>{Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Datetime1');
}
{
    List<Datetime> typed = new List<Datetime>{Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0), Datetime.newInstanceGmt(2024, 1, 1, 0, 0, 0)};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Datetime2');
}
{
    List<Boolean> typed = new List<Boolean>{};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Boolean0');
}
{
    List<Boolean> typed = new List<Boolean>{true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Boolean1');
}
{
    List<Boolean> typed = new List<Boolean>{true, true};
    List<Object> viewed = typed;
    Object boxed = viewed;
    String result = G4CastCore__API__.account(boxed);
    if (!outcomes.containsKey(result)) outcomes.put(result, new List<String>());
    outcomes.get(result).add('class-Boolean2');
}

Database.SaveResult inserted = Database.insert(new Account(Name='G4CastTrigger__API__'), false);
String triggerResult = inserted.isSuccess() ? 'accepted' : inserted.getErrors()[0].getMessage();
outcomes.put(triggerResult, new List<String>{'trigger-Boolean1'});
System.assert(false, 'G4CAST|' + JSON.serialize(outcomes));
