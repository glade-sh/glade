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
try { rows += '\nall, acc.clone(): ' + PikAll.f(acc.clone()); } catch (Exception e) { rows += '\nall, acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, acc.clone(true): ' + PikAll.f(acc.clone(true)); } catch (Exception e) { rows += '\nall, acc.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, acc.clone(true, true, true, true): ' + PikAll.f(acc.clone(true, true, true, true)); } catch (Exception e) { rows += '\nall, acc.clone(true, true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sob.clone(): ' + PikAll.f(sob.clone()); } catch (Exception e) { rows += '\nall, sob.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sob.clone(true): ' + PikAll.f(sob.clone(true)); } catch (Exception e) { rows += '\nall, sob.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, ((SObject) acc).clone(): ' + PikAll.f(((SObject) acc).clone()); } catch (Exception e) { rows += '\nall, ((SObject) acc).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (Account) acc.clone(): ' + PikAll.f((Account) acc.clone()); } catch (Exception e) { rows += '\nall, (Account) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, (SObject) acc.clone(): ' + PikAll.f((SObject) acc.clone()); } catch (Exception e) { rows += '\nall, (SObject) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs.clone(): ' + PikAll.f(accs.clone()); } catch (Exception e) { rows += '\nall, accs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs.deepClone(): ' + PikAll.f(accs.deepClone()); } catch (Exception e) { rows += '\nall, accs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs.deepClone(true, true, true): ' + PikAll.f(accs.deepClone(true, true, true)); } catch (Exception e) { rows += '\nall, accs.deepClone(true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs.deepClone()[0]: ' + PikAll.f(accs.deepClone()[0]); } catch (Exception e) { rows += '\nall, accs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs.deepClone().get(0): ' + PikAll.f(accs.deepClone().get(0)); } catch (Exception e) { rows += '\nall, accs.deepClone().get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobs.clone(): ' + PikAll.f(sobs.clone()); } catch (Exception e) { rows += '\nall, sobs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobs.deepClone(): ' + PikAll.f(sobs.deepClone()); } catch (Exception e) { rows += '\nall, sobs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobs.deepClone()[0]: ' + PikAll.f(sobs.deepClone()[0]); } catch (Exception e) { rows += '\nall, sobs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accById.clone(): ' + PikAll.f(accById.clone()); } catch (Exception e) { rows += '\nall, accById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accById.deepClone(): ' + PikAll.f(accById.deepClone()); } catch (Exception e) { rows += '\nall, accById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accById.deepClone().values(): ' + PikAll.f(accById.deepClone().values()); } catch (Exception e) { rows += '\nall, accById.deepClone().values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobById.clone(): ' + PikAll.f(sobById.clone()); } catch (Exception e) { rows += '\nall, sobById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobById.deepClone(): ' + PikAll.f(sobById.deepClone()); } catch (Exception e) { rows += '\nall, sobById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, new Account(Name = x).clone(): ' + PikAll.f(new Account(Name = 'x').clone()); } catch (Exception e) { rows += '\nall, new Account(Name = x).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, accs[0].clone(): ' + PikAll.f(accs[0].clone()); } catch (Exception e) { rows += '\nall, accs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
try { rows += '\nall, sobs[0].clone(): ' + PikAll.f(sobs[0].clone()); } catch (Exception e) { rows += '\nall, sobs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
System.assert(false, rows);
