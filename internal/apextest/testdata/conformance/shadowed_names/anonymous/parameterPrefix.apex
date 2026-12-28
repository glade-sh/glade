List<String> spare, ITEMS;
void bump(List<Integer> items) { ++items[0]; }
List<Integer> values = new List<Integer>{1};
bump(values);
System.assertEquals(2, values[0]);
