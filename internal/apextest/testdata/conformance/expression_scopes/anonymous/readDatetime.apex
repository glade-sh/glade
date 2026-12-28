Datetime d = Datetime.newInstanceGmt(2020, 1, 1, 1, 0, 0); List<Datetime> xs = new List<Datetime>{d}; Datetime x = xs[0] += 1; System.assertEquals(d.addDays(1), x); System.assertEquals(x, xs[0]);
