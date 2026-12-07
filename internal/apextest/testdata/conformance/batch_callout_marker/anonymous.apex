Account row = new Account(Name = 'Review marker anonymous');
insert row;
Database.executeBatch(new ReviewMarkerBatch(row.Id));
