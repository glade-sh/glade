Savepoint beforeMode = Database.setSavepoint();
List<String> names = new List<String>{
    'AlternativePaymentMethod', 'CardPaymentMethod', 'DigitalWallet', 'Payment',
    'PaymentAuthorization', 'PaymentAuthAdjustment', 'Refund'
};
Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe();
Id authorizationId;
if (types.containsKey('PaymentAuthorization')) {
    SObject authorization = types.get('PaymentAuthorization').newSObject();
    authorization.put('Amount', 7);
    authorization.put('Status', 'Draft');
    authorization.put('ProcessingMode', 'External');
    try {
        Database.SaveResult result = Database.insert(authorization, false);
        authorizationId = result.getId();
        for (Database.Error error : result.getErrors()) {
            System.debug('R5G2|10|setup-authorization|' + error.getStatusCode() + '|' + error.getMessage());
        }
    } catch (Exception error) {
        System.debug('R5G2|10|setup-authorization|exception|' + error.getTypeName() + '|' + error.getMessage());
    }
}
for (String name : names) {
    Schema.SObjectType token = types.get(name);
    if (token == null || !token.getDescribe().fields.getMap().containsKey('ProcessingMode')) {
        System.debug('R5G2|10|' + name + '|unavailable');
        continue;
    }
    if (name == 'PaymentAuthAdjustment' && authorizationId == null) {
        System.debug('R5G2|10|' + name + '|authorization-unavailable');
        continue;
    }
    Boolean method = name.endsWith('Method') || name == 'DigitalWallet';
    for (String mode : new List<String>{'Salesforce', 'salesforce', 'SALESFORCE', 'External'}) {
        for (Boolean badStatus : new List<Boolean>{false, true}) {
            for (Boolean useUpsert : new List<Boolean>{false, true}) {
                String label = name + '|' + mode + '|bad-status=' + badStatus + '|upsert=' + useUpsert;
                SObject row = token.newSObject();
                row.put('Status', badStatus ? 'Apricot Lantern' : (method ? 'Active' : 'Draft'));
                row.put('ProcessingMode', mode);
                if (!method) row.put('Amount', 7);
                if (name == 'Payment') row.put('Type', 'Sale');
                if (name == 'Refund') row.put('Type', 'Referenced');
                if (name == 'PaymentAuthAdjustment') {
                    row.put('Type', 'Reversal');
                    row.put('PaymentAuthorizationId', authorizationId);
                }
                try {
                    List<Database.Error> errors;
                    Boolean succeeded;
                    if (useUpsert) {
                        Database.UpsertResult result = Database.upsert(row, false);
                        succeeded = result.isSuccess();
                        errors = result.getErrors();
                    } else {
                        Database.SaveResult result = Database.insert(row, false);
                        succeeded = result.isSuccess();
                        errors = result.getErrors();
                    }
                    if (succeeded) System.debug('R5G2|10|' + label + '|success');
                    for (Database.Error error : errors) {
                        System.debug('R5G2|10|' + label + '|' + error.getStatusCode()
                            + '|' + JSON.serialize(error.getFields()) + '|' + error.getMessage());
                    }
                } catch (Exception error) {
                    System.debug('R5G2|10|' + label + '|exception|' + error.getTypeName() + '|' + error.getMessage());
                }
            }
        }
    }
}

Database.rollback(beforeMode);
