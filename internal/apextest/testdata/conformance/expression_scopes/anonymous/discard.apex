List<Date> ds = new List<Date>{Date.today()}; ds[0] += 1; System.assertEquals(Date.today().addDays(1), ds[0]); List<Integer> xs = new List<Integer>{1}; xs[0] += 1; System.assertEquals(2, xs[0]);
