Account one = new Account(Name = 'one');
Account two = new Account(Name = 'two');
one.Parent = two;
two.Parent = one;
Account copy = one.clone(false, false);
System.assert(false, CycRun.look(copy, one, two));
