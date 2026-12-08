@IsTest private class G2PExceptionShadowAPIMAJOR {
@IsTest static void observe() {

    AuraHandledException e = new AuraHandledException('owned source');
    List<String> values = new List<String>{e.marker(),e.getMessage()};
    try { throw e; } catch (Exception caught) { values.add(caught.getMessage()); }
    System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
