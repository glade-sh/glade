@IsTest
private class TsgmTest {
  @IsTest static void read() { Contact row = new Contact(LastName = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Contact WHERE Id = :row.Id].Description); }
  @IsTest static void after() { Lead row = new Lead(LastName = 'x', Company = 'c'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Lead WHERE Id = :row.Id].Description); }
  @IsTest static void early() { Case row = new Case(Subject = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Case WHERE Id = :row.Id].Description); }
  @IsTest static void staticVar() { Opportunity row = new Opportunity(Name = 'x', StageName = 'Prospecting', CloseDate = Date.today()); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Opportunity WHERE Id = :row.Id].Description); }
  @IsTest static void staticMethod() { Campaign row = new Campaign(Name = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Campaign WHERE Id = :row.Id].Description); }
  @IsTest static void writes() { Task row = new Task(Subject = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Task WHERE Id = :row.Id].Description); }
  @IsTest static void param() { Event row = new Event(Subject = 'x', DurationInMinutes = 5, ActivityDateTime = Datetime.now()); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Event WHERE Id = :row.Id].Description); }
  @IsTest static void local() { Product2 row = new Product2(Name = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Product2 WHERE Id = :row.Id].Description); }
  @IsTest static void chain() { Account row = new Account(Name = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Account WHERE Id = :row.Id].Description); }
  @IsTest static void record() { Account own = new Account(Name = 'o'); insert own; Asset row = new Asset(Name = 'x', AccountId = own.Id); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Asset WHERE Id = :row.Id].Description); }
  @IsTest static void loop() { Pricebook2 row = new Pricebook2(Name = 'x'); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Pricebook2 WHERE Id = :row.Id].Description); }
}
