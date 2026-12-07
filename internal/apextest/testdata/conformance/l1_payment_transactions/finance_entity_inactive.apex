Database.SaveResult outcome = Database.insert(new FinanceTransaction(ReferenceEntityType = 'Order'), false);
System.assert(Database.insert(new FinanceTransaction(ReferenceEntityType = 'Other', TotalAmountWithTax = 1, TransactionDate = Datetime.newInstance(2024, 1, 1), EffectiveDate = Datetime.newInstance(2024, 1, 1)), false).isSuccess());
