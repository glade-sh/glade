Account one = new Account(Name = 'one');
Account two = new Account(Name = 'two');
one.Parent = two;
two.Parent = one;
Account copy = new List<Account>{ one, two }.deepClone()[0];
System.assert(false, CycRun.look(copy, one, two));
