List<String> xs = new List<String>{'a'}; String x = xs[0] += 'b'; System.assertEquals('ab', x); System.assertEquals(x, xs[0]);
