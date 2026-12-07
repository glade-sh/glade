System.assertEquals(false, Test.isRunningTest());
List<List<String>> observed = new List<List<String>>();
for (Database.SaveResult result : results) {
    if (result.isSuccess()) {
        observed.add(new List<String>{'SUCCESS', '', ''});
    } else {
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        observed.add(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        });
    }
}
System.assert(false, 'DML|' + JSON.serialize(observed));
