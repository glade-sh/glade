Account one = new Account(Name = 'one');
Account two = new Account(Name = 'two');
one.Parent = two;
two.Parent = one;
Account copy = new Map<Integer, Account>{ 1 => one }.deepClone().get(1);
System.assert(false, CycRun.look(copy, one, two));
