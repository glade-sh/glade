@IsTest private class JgTShares {
    @IsTest static void inside() { JgKit.shares(new List<String>{ 'uTop', 'uMid', 'uLow', 'uOther', 'uOtherTop', 'uOtherSub', 'plain', 'src', 'srcIn', 'tgt', 'tgtIn', 'tgtLow', 'noBoss' }, null); }
    @IsTest static void cc() { JgKit.shares(new List<String>{ 'portal', 'tgt', 'tgtLow', 'uOther' }, 'Customer Community User'); }
    @IsTest static void ccp() { JgKit.shares(new List<String>{ 'portal', 'tgt', 'tgtLow', 'uOther' }, 'Customer Community Plus User'); }
    @IsTest static void pc() { JgKit.shares(new List<String>{ 'portal', 'tgt', 'tgtLow', 'uOther' }, 'Partner Community User'); }
}
