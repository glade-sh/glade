@IsTest private class Hp5Fields {
    @IsTest static void names() { List<String> k = new List<String>(Account.SObjectType.getDescribe().fields.getMap().keySet()); k.sort(); System.assert(false, 'H|' + k.size() + '|' + String.join(k, ',')); }
}
