Database.SaveResult outcome = Database.insert(new PaymentGateway(
    Status = 'Active', PaymentGatewayName = 'Gateway without credential', PaymentGatewayProviderId = '001000000000099'
), false);
