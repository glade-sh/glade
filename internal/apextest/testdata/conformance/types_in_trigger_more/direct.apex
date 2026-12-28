insert new Account(Name = 'identity');
String identity = Keep.log;
insert new Account(Name = 'writes');
String writes = Keep.log;
insert new Account(Name = 'retain');
System.assert(false, 'OBS|' + identity + '|' + writes + '|' + Keep.inspect(Keep.saved) + '|END');
