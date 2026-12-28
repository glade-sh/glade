@IsTest private class ReferenceInventory {
    static void inventory(Integer part) {
        Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
        List<String> names = new List<String>(objects.keySet());
        names.sort();
        List<String> rows = new List<String>();
        Map<String, String> abbreviate = new Map<String, String>{
            'CreatedById'=>'C', 'LastModifiedById'=>'L', 'OwnerId'=>'O', 'RecordTypeId'=>'T',
            'ParentId'=>'P','RelatedRecordId'=>'R','CommentCount'=>'N'
        };
        for (Integer i = part; i < names.size(); i += 48) {
            List<String> refs = new List<String>();
            Schema.DescribeSObjectResult obj = objects.get(names[i]).getDescribe();
            for (Schema.SObjectField token : obj.fields.getMap().values()) {
                Schema.DescribeFieldResult field = token.getDescribe();
                if (!field.getReferenceTo().isEmpty()) {
                    String key = field.getName();
                    refs.add(abbreviate.containsKey(key) ? abbreviate.get(key) : key);
                }
            }
            refs.sort();
            rows.add(obj.getName() + ':' + String.join(refs, ','));
        }
        System.assert(false, 'REFS|' + part + '|' + String.join(rows, '|') + '|END');
    }
    @IsTest static void read0() { inventory(0); }
    @IsTest static void read1() { inventory(1); }
    @IsTest static void read2() { inventory(2); }
    @IsTest static void read3() { inventory(3); }
    @IsTest static void read4() { inventory(4); }
    @IsTest static void read5() { inventory(5); }
    @IsTest static void read6() { inventory(6); }
    @IsTest static void read7() { inventory(7); }
    @IsTest static void read8() { inventory(8); }
    @IsTest static void read9() { inventory(9); }
    @IsTest static void read10() { inventory(10); }
    @IsTest static void read11() { inventory(11); }
    @IsTest static void read12() { inventory(12); }
    @IsTest static void read13() { inventory(13); }
    @IsTest static void read14() { inventory(14); }
    @IsTest static void read15() { inventory(15); }
    @IsTest static void read16() { inventory(16); }
    @IsTest static void read17() { inventory(17); }
    @IsTest static void read18() { inventory(18); }
    @IsTest static void read19() { inventory(19); }
    @IsTest static void read20() { inventory(20); }
    @IsTest static void read21() { inventory(21); }
    @IsTest static void read22() { inventory(22); }
    @IsTest static void read23() { inventory(23); }
    @IsTest static void read24() { inventory(24); }
    @IsTest static void read25() { inventory(25); }
    @IsTest static void read26() { inventory(26); }
    @IsTest static void read27() { inventory(27); }
    @IsTest static void read28() { inventory(28); }
    @IsTest static void read29() { inventory(29); }
    @IsTest static void read30() { inventory(30); }
    @IsTest static void read31() { inventory(31); }
    @IsTest static void read32() { inventory(32); }
    @IsTest static void read33() { inventory(33); }
    @IsTest static void read34() { inventory(34); }
    @IsTest static void read35() { inventory(35); }
    @IsTest static void read36() { inventory(36); }
    @IsTest static void read37() { inventory(37); }
    @IsTest static void read38() { inventory(38); }
    @IsTest static void read39() { inventory(39); }
    @IsTest static void read40() { inventory(40); }
    @IsTest static void read41() { inventory(41); }
    @IsTest static void read42() { inventory(42); }
    @IsTest static void read43() { inventory(43); }
    @IsTest static void read44() { inventory(44); }
    @IsTest static void read45() { inventory(45); }
    @IsTest static void read46() { inventory(46); }
    @IsTest static void read47() { inventory(47); }
}
