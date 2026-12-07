-- Reduced SQLite dump from Glade v0.3.16, commit 7fb6a2b92bce2cc72dc0f21f629a5765fb0c75a7.
-- Created by db seed with the adjacent project and one undeclared object.
-- Omit platform seed rows and database location details. The test supplies
-- the temporary project path and filesystem identity for its copy.
pragma user_version = 1;
CREATE TABLE id_sequences ( object_name text primary key, sequence integer not null );
CREATE TABLE object_definitions ( name text primary key, definition_json blob not null );
CREATE TABLE org_meta ( key text primary key, value text not null );
CREATE TABLE records ( object_name text not null, id text not null, record_json blob not null, primary key(object_name, id) );
CREATE TABLE schema_migrations ( version integer primary key, applied_at text not null default (datetime('now')) );
insert into schema_migrations(version) values (1);
insert into org_meta values ('apiVersion', '65.0');
insert into org_meta values ('glade.org.features', '["PersonAccounts"]');
insert into org_meta values ('glade.project.schemaFingerprint', 'c733347b84fe3735694119b79ab1c8edd262d00fed4d37d8092f1fc8a9a17672');
insert into org_meta values ('glade.project.sourceApiVersion', '49.0');
insert into object_definitions values ('UpgradeLocal__c', cast('{"apiName":"UpgradeLocal__c","keyPrefix":"a99"}' as blob));
insert into records values ('UpgradeLocal__c', 'a99000000000001', cast('{"id":"a99000000000001","object":"UpgradeLocal__c","fields":{"Name":{"kind":"string","string":"Upgrade local data"}},"system":{}}' as blob));
