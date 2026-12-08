Id missingProvider15 = '0cJ000000008751';
Id missingProvider18 = '0cJ000000008751EAA';
Id wrongProvider15 = '001000000008751';
Id wrongProvider18 = '001000000008751AAA';
Id invalidCredential = '0XA000000008751GAA';
List<String> labels = new List<String>{
    'omitted-provider', 'null-provider', 'missing-provider-15', 'missing-provider-18',
    'wrong-provider-15', 'wrong-provider-18', 'missing-provider-invalid-credential',
    'wrong-provider-invalid-credential'
};
List<PaymentGateway> rows = new List<PaymentGateway>{
    new PaymentGateway(MerchantCredentialId = invalidCredential),
    new PaymentGateway(PaymentGatewayProviderId = null, MerchantCredentialId = invalidCredential),
    new PaymentGateway(PaymentGatewayProviderId = missingProvider15),
    new PaymentGateway(PaymentGatewayProviderId = missingProvider18),
    new PaymentGateway(PaymentGatewayProviderId = wrongProvider15),
    new PaymentGateway(PaymentGatewayProviderId = wrongProvider18),
    new PaymentGateway(PaymentGatewayProviderId = missingProvider18, MerchantCredentialId = invalidCredential),
    new PaymentGateway(PaymentGatewayProviderId = wrongProvider18, MerchantCredentialId = invalidCredential)
};
for (Integer i = 0; i < rows.size(); i++) {
    PaymentGateway gateway = rows[i];
    gateway.Status = 'Active';
    gateway.PaymentGatewayName = 'Apricot Lantern';
    try {
        Database.SaveResult result = Database.insert(gateway, false);
        System.debug('R5G2|09|' + labels[i] + '|success=' + result.isSuccess());
        for (Database.Error error : result.getErrors()) {
            System.debug('R5G2|09|' + labels[i] + '|' + error.getStatusCode()
                + '|' + JSON.serialize(error.getFields()) + '|' + error.getMessage());
        }
    } catch (Exception error) {
        System.debug('R5G2|09|' + labels[i] + '|exception|' + error.getTypeName() + '|' + error.getMessage());
    }
}
