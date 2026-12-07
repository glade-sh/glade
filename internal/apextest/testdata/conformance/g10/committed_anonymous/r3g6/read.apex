Map<String,String> observations = new Map<String,String>();
for (Account row : [SELECT Name, Description FROM Account WHERE Name LIKE 'Larch-%'
    ORDER BY Name]) {
    observations.put(row.Name,row.Description);
}
System.debug('G6|'+JSON.serialize(observations));
