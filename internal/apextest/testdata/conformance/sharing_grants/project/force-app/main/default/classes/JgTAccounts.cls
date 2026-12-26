@IsTest private class JgTAccounts {
    @IsTest static void uTop() { JgKit.accounts('uTop', null); }
    @IsTest static void uMid() { JgKit.accounts('uMid', null); }
    @IsTest static void uOther() { JgKit.accounts('uOther', null); }
    @IsTest static void uOtherTop() { JgKit.accounts('uOtherTop', null); }
    @IsTest static void plain() { JgKit.accounts('plain', null); }
    @IsTest static void tgt() { JgKit.accounts('tgt', null); }
    @IsTest static void tgtLow() { JgKit.accounts('tgtLow', null); }
    @IsTest static void cc() { JgKit.accounts('portal', 'Customer Community User'); }
    @IsTest static void ccp() { JgKit.accounts('portal', 'Customer Community Plus User'); }
    @IsTest static void pc() { JgKit.accounts('portal', 'Partner Community User'); }
}
