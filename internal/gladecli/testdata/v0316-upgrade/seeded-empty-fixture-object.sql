-- Definition and cursor saved by v0.3.16 for a fixture with no records.
delete from records where object_name = 'UpgradeLocal__c';
update object_definitions set definition_json = cast('{"apiName":"UpgradeLocal__c"}' as blob) where name = 'UpgradeLocal__c';
insert into id_sequences values ('UpgradeLocal__c', 42);
-- Fixtures can also set a cursor before defining the corresponding object.
insert into id_sequences values ('SequenceOnly__c', 43);
