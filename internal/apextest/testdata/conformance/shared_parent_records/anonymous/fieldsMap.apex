Account parent = ShrRun.stored();
List<Contact> rows = ShrRun.rows();
Account got = (Account) rows[0].getPopulatedFieldsAsMap().get('Account');
Boolean one = got === rows[0].Account;
got.Name = 'changed';
System.assert(false, 'ROWS\none: ' + one + '\nrow: ' + rows[0].Account.Name + '\nother row: ' + rows[1].Account.Name);
