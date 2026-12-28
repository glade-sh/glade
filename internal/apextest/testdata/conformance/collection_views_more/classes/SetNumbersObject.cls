@IsTest private class SetNumbersObject {
    @IsTest static void fromList() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        List<Object> dst=new List<Object>(d);
    }
}
