List<String> outcome = new List<String>();
try {
    outcome.addAll(Juniper38UserTargetnamedp8a93cSupport.observe());
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
