List<Time> xs = new List<Time>{Time.newInstance(1,0,0,0)}; Time x = xs[0] += 1; System.assertEquals(x, xs[0]);
