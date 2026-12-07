List<String> outcome = new List<String>();
try {
    outcome.addAll(Juniper38MultipleBadnamed0fbe9Support.observe());
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
