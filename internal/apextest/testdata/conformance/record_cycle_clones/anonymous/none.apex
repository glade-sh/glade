Account one = new Account(Name = 'one');
Account two = new Account(Name = 'two');
one.Parent = two;
two.Parent = one;
Account copy = one;
System.assert(false, CycRun.look(copy, one, two));
