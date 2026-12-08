List<String> outcome = new List<String>();
try {
    outcome.addAll(Juniper38MultipleBadnamed7a2bdSupport.observe());
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
