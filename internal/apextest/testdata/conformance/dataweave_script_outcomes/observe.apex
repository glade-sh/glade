List<String> observation;
try {
    String value = DataWeave.Script.createScript(resourceName).execute().getValueAsString();
    observation = new List<String>{'return', value};
} catch (Exception ex) {
    observation = new List<String>{'throw', ex.getTypeName()};
}
