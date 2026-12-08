Database.SaveResult outcome = Database.insert(new Order(EffectiveDate = Date.today(), Status = 'Draft'), false);
