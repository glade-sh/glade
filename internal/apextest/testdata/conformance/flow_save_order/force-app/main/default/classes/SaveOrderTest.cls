@IsTest private class SaveOrderTest {
    @IsTest static void mixed() { System.assert(false,'ROWS\nmixed: '+SaveOrder.peers(false)); }
    @IsTest static void overlap() { System.assert(false,'ROWS\noverlap: '+SaveOrder.peers(true)); }
    @IsTest static void firstChunk() { System.assert(false,'ROWS\nfirst: '+SaveOrder.children(199,true,false)); }
    @IsTest static void secondChunk() { System.assert(false,'ROWS\nlast: '+SaveOrder.children(200,false,true)); }
    @IsTest static void twoChunks() { System.assert(false,'ROWS\nboth: '+SaveOrder.children(200,false,false)); }
    @IsTest static void validation() { System.assert(false,'ROWS\nleft: '+SaveOrder.copyText('toolong','ok')+'\nright: '+SaveOrder.copyText('ok','toolong')+'\nlimit: '+SaveOrder.copyText('short','ok')); }
    @IsTest static void assignment() { System.assert(false,'ROWS\none: '+SaveOrder.finish(1)+'\ntwo: '+SaveOrder.finish(2)+'\nmany: '+SaveOrder.finish(151)); }
    @IsTest static void repeated() { System.assert(false,'ROWS\nsame: '+SaveOrder.shared('AA')+'\ndifferent: '+SaveOrder.shared('AB')+'\nrepeat: '+SaveOrder.shared('ABA')+'\nlast: '+SaveOrder.shared('ABB')); }

    private static String deliver(Boolean pair) {
        List<SaveNotice__e> notices = new List<SaveNotice__e>{new SaveNotice__e(Note__c='notice one')};
        if (pair) notices.add(new SaveNotice__e(Note__c='notice two'));
        EventBus.publish(notices);
        Test.getEventBus().deliver();
        return 'created '+[SELECT count() FROM Account WHERE Name IN ('notice one','notice two')] +
            ' marked '+[SELECT count() FROM Account WHERE Name IN ('notice one','notice two') AND Site='visited'];
    }
    @IsTest static void singleNotice() { System.assert(false,'ROWS\nsingle: '+deliver(false)); }
    @IsTest static void pairedNotices() { System.assert(false,'ROWS\npair: '+deliver(true)); }
}
