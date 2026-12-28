public with sharing class CopyNumbers {
    private static String longs(List<Object> src, List<Long> expected) {
        List<Long> nums = new List<Long>();
        List<Object> wide = nums;
        try {
            wide.addAll(src);
            return '' + (nums == expected) + '/' + (wide == src) + '/' + wide;
        } catch (Exception e) { return e.getTypeName() + '/' + nums.size(); }
    }
    public static String pairs() {
        List<Long> expected = new List<Long>{1L,2L};
        return longs(new List<Object>{1,2}, expected)
            + ' ' + longs(new List<Object>{1L,2}, expected)
            + ' ' + longs(new List<Object>{1,2L}, expected)
            + ' ' + longs(new List<Object>{1L,2L}, expected);
    }
    public static String more() {
        return longs(new List<Object>{1}, new List<Long>{1L})
            + ' ' + longs(new List<Object>{null,2,3}, new List<Long>{null,2L,3L})
            + ' ' + longs(new List<Object>{1,'x',3}, new List<Long>())
            + ' ' + longs(new List<Object>{'x',1}, new List<Long>());
    }
    public static String fractions() {
        List<Decimal> nums = new List<Decimal>();
        List<Object> wide = nums;
        List<Object> src = new List<Object>{1,2L,3};
        try {
            wide.addAll(src);
            return '' + (nums == new List<Decimal>{1,2,3}) + '/' + (wide == src) + '/' + wide;
        } catch (Exception e) { return e.getTypeName() + '/' + nums.size(); }
    }
    public static void checkLongs() {
        List<Long> nums = new List<Long>();
        List<Object> wide = nums;
        wide.addAll(new List<Object>{1,2});
        System.assertEquals(new List<Long>{1L,2L}, nums);
    }
}
