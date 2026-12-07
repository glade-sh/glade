List<String> outcome = new List<String>();
try {
    outcome.addAll(Juniper38MultipleBadnamed3b6ddSupport.observe());
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
