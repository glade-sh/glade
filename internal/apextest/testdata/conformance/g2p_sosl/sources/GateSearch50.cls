public class GateSearch50 {
    public static List<String> names(String term) {
        List<List<SObject>> groups=Search.query('FIND \'' + term + '\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
        List<String> names=new List<String>();
        for (SObject row: groups[0]) {names.add((String)row.get('QualifiedApiName'));}
        names.sort();
        return names;
    }
    public static Map<String,List<String>> observe() {
        Map<String,List<String>> data=new Map<String,List<String>>();
        for(String term:new List<String>{'acc*','Account*','Cont*','pro*','Quote*','GateNoSuchLabel'}){data.put(term,names(term));}
        return data;
    }
}
