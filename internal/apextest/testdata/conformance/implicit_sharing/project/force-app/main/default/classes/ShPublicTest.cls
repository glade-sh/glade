@IsTest private class ShPublicTest {
    @IsTest static void OwnA() { ShMore.check('Own', new List<String>{ 'noRole' }, false); }
    @IsTest static void OwnB() { ShMore.check('Own', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void OwnC() { ShMore.check('Own', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void OwnD() { ShMore.check('Own', new List<String>{ 'other', 'src' }, false); }
    @IsTest static void OwnR() { ShMore.check('Own', new List<String>{  }, false); }
    @IsTest static void ShrA() { ShMore.check('Shr', new List<String>{ 'noRole' }, false); }
    @IsTest static void ShrB() { ShMore.check('Shr', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void ShrC() { ShMore.check('Shr', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void ShrR() { ShMore.check('Shr', new List<String>{  }, false); }
    @IsTest static void TeaA() { ShMore.check('Tea', new List<String>{ 'noRole' }, false); }
    @IsTest static void TeaB() { ShMore.check('Tea', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void TeaC() { ShMore.check('Tea', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void TeaR() { ShMore.check('Tea', new List<String>{  }, false); }
    @IsTest static void RulA() { ShMore.check('Rul', new List<String>{ 'noRole' }, false); }
    @IsTest static void RulB() { ShMore.check('Rul', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void RulC() { ShMore.check('Rul', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void RulR() { ShMore.check('Rul', new List<String>{  }, false); }
}
