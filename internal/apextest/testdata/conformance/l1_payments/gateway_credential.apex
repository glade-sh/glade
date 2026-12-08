Id provider = '0cJ000000000001';
PaymentGateway gateway = new PaymentGateway(Status = 'Active', PaymentGatewayName = 'Gateway without credential', PaymentGatewayProviderId = provider);
Database.SaveResult outcome = Database.insert(gateway, false);
