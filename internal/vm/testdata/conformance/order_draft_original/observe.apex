if (!outcome.isSuccess()) {
    Database.Error err = outcome.getErrors()[0];
    System.assert(false, 'OBS=' + JSON.serialize(new List<String>{String.valueOf(err.getStatusCode()), err.getMessage(), String.join(err.getFields(), ','), String.valueOf(outcome.getErrors().size())}));
}
System.assertNotEquals(null, outcome.getId());
