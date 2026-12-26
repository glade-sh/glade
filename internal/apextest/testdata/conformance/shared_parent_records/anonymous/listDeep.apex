Contact a = ShrRun.made();
Contact b = new List<Contact>{ a }.deepClone()[0];
System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
