public class HeapGrowthThrower {
    public void run(Integer n) {
        List<String> held = new List<String>();
        for (Integer i = 0; i < n * 2; i++) {
            String text = HeapHolder.big(i);
            held.add(text);
            if (i == n) {
                throw new HeapErrException('stopped at ' + i);
            }
        }
    }
}
