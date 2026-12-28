void bump(List<Integer> xs) { ++xs[0]; } List<Integer> vals = new List<Integer>{1}; bump(vals); System.assertEquals(2, vals[0]);
