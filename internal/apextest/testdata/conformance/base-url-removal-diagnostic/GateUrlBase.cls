@IsTest private class GateUrlBase {

@IsTest static void probe() {
Boolean available = URL.getSalesforceBaseUrl() != null; System.assert(false,'BASE_URL|'+available);
}
}
