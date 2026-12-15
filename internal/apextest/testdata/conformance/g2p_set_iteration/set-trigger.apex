Account row = new Account(Name='Elm-set-VERSION');
insert row;
System.debug('G6|'+[SELECT Description FROM Account WHERE Id=:row.Id].Description);
