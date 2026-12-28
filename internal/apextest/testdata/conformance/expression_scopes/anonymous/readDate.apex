List<Date> xs = new List<Date>{Date.today()}; Date x = xs[0] += 1; System.assertEquals(Date.today().addDays(1), x); System.assertEquals(x, xs[0]);
