@IsTest private class SetNumbersDecimal {
    @IsTest static void fromList() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        Set<Decimal> dst=new Set<Decimal>(d);
        List<Object> outList=new List<Object>();
        for (Object n:dst) outList.add(n);
        System.assert(false,NumberFlags.inspect(outList[0]));
    }
}
