Id credential = '0XA000000000001';
Id provider = '0cJ000000000001';
PaymentGateway gateway = new PaymentGateway(Status = 'Active', PaymentGatewayName = 'Gateway without provider', MerchantCredentialId = credential);
Database.SaveResult outcome = Database.insert(gateway, false);
System.assert(Database.insert(new PaymentGateway(
    Status = 'Active', PaymentGatewayName = 'Configured gateway', MerchantCredentialId = credential, PaymentGatewayProviderId = provider
), false).isSuccess());
