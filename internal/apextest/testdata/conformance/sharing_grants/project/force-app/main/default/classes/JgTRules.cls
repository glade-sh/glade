@IsTest private class JgTRules {
    @IsTest static void inside0() { JgKit.rules(new List<String>{ 'uTop', 'uMid', 'uLow', 'uOther' }, null); }
    @IsTest static void inside1() { JgKit.rules(new List<String>{ 'uOtherTop', 'uOtherSub', 'plain', 'src' }, null); }
    @IsTest static void inside2() { JgKit.rules(new List<String>{ 'srcIn', 'tgt', 'tgtIn', 'tgtLow' }, null); }
    @IsTest static void inside3() { JgKit.rules(new List<String>{ 'noBoss' }, null); }
    @IsTest static void cc() { JgKit.rules(new List<String>{ 'portal' }, 'Customer Community User'); }
    @IsTest static void ccp() { JgKit.rules(new List<String>{ 'portal' }, 'Customer Community Plus User'); }
    @IsTest static void pc() { JgKit.rules(new List<String>{ 'portal' }, 'Partner Community User'); }
}
