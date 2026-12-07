Id book = '01s000000000001';
Id account = '001000000000101';
Id entry = '01u000000000101';
Id originalId = '801000000000101';
Id originalItem = '802000000000101';
Database.SaveResult savedReduction = Database.insert(new Order(
    AccountId = account, EffectiveDate = Date.today(), Status = 'Draft', Pricebook2Id = book,
    IsReductionOrder = true, OriginalOrderId = originalId
), false, AccessLevel.SYSTEM_MODE);
System.assert(savedReduction.isSuccess(), 'reduction order setup: ' + String.valueOf(savedReduction.getErrors()));
Id reductionId = savedReduction.getId();
Database.SaveResult outcome = Database.insert(new OrderItem(
    OrderId = reductionId, OriginalOrderItemId = originalItem, PricebookEntryId = entry, Quantity = 1, UnitPrice = 10
), false, AccessLevel.SYSTEM_MODE);
Database.SaveResult negativeQuantity = Database.insert(new OrderItem(
    OrderId = reductionId, OriginalOrderItemId = originalItem, PricebookEntryId = entry, Quantity = -1, UnitPrice = 10
), false, AccessLevel.SYSTEM_MODE);
System.assert(negativeQuantity.isSuccess(), 'negative reduction quantity: ' + String.valueOf(negativeQuantity.getErrors()));
