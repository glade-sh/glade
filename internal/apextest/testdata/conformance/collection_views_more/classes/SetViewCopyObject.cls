@IsTest private class SetViewCopyObject {
    @IsTest static void fromList() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        Set<Object> dst=new Set<Object>(d);
    }
}
