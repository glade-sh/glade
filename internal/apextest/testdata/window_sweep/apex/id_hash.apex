Account a = new Account(Name = 'glade-swp-idhash');
insert a;
Id full = a.Id;
Id short15 = Id.valueOf(full.toString().substring(0, 15));
observed = 'IDHASH_OBS|eq=' + (full == short15) + '|hashEq=' + (full.hashCode() == short15.hashCode());
