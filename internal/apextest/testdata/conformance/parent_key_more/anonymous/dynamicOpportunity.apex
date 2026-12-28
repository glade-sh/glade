String answer = '';
for (String name : new List<String>{'Key__c','Plain__c'}) {
    Opportunity row = new Opportunity();
    answer += name+'=';
    try { row.put(name,'x'); answer += 'OK'; }
    catch (Exception e) { answer += e.getTypeName()+'/'+e.getMessage(); }
    try { answer += '/read='+String.valueOf(row.get(name)); }
    catch (Exception e) { answer += '/'+e.getTypeName()+'/'+e.getMessage(); }
    answer += '|';
}
System.assert(false,answer);
