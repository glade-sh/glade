List<Integer> unused; List<Integer> xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);
