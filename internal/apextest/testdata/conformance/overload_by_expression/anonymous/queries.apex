String rows = 'ROWS';
Account acc = new Account(Name = 'p', NumberOfEmployees = 5, AnnualRevenue = 2);
insert acc;
acc = [SELECT Id, Name, NumberOfEmployees, AnnualRevenue, CreatedDate, ParentId, Parent.Name, (SELECT Id FROM Contacts) FROM Account WHERE Id = :acc.Id];
SObject sob = acc;
Object obj = acc;
Id k = acc.Id;
List<Account> accs = new List<Account>{ acc };
List<SObject> sobs = new List<SObject>{ acc };
List<Object> objs = new List<Object>{ acc };
Map<Id, Account> accById = new Map<Id, Account>(accs);
Map<Id, SObject> sobById = new Map<Id, SObject>(accs);
Map<String, Object> objByName = new Map<String, Object>{ 'a' => acc };
Map<String, Account> accByName = new Map<String, Account>{ 'a' => acc };
String text = JSON.serialize(new Account(Name = 'p'));
Boolean yes = true;
Account none1;
String none2;
List<Account> none3;
try { rows += '\nall, [SELECT COUNT() FROM Account]: ' + PikAll.f([SELECT COUNT() FROM Account]); } catch (Exception e) { rows += '\nall, [SELECT COUNT() FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT COUNT(Id) c FROM Account]: ' + PikAll.f([SELECT COUNT(Id) c FROM Account]); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0]: ' + PikAll.f([SELECT COUNT(Id) c FROM Account][0]); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + PikAll.f([SELECT COUNT(Id) c FROM Account][0].get('c')); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f([SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id FROM Account LIMIT 1][0]: ' + PikAll.f([SELECT Id FROM Account LIMIT 1][0]); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].get(0): ' + PikAll.f([SELECT Id FROM Account LIMIT 1].get(0)); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].Id: ' + PikAll.f([SELECT Id FROM Account LIMIT 1].Id); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + PikAll.f([SELECT Id, Name FROM Account LIMIT 1].Name); } catch (Exception e) { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + PikAll.f([SELECT Id, Name FROM Account LIMIT 1][0].Name); } catch (Exception e) { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].size(): ' + PikAll.f([SELECT Id FROM Account LIMIT 1].size()); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + PikAll.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]); } catch (Exception e) { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + PikAll.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]); } catch (Exception e) { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (Account) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((Account) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (Account) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((SObject) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((List<SObject>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((List<Account>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, new Map<Id, Account>([SELECT Id FROM Account]): ' + PikAll.f(new Map<Id, Account>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nall, new Map<Id, Account>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, new Map<Id, SObject>([SELECT Id FROM Account]): ' + PikAll.f(new Map<Id, SObject>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nall, new Map<Id, SObject>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
System.assert(false, rows);
