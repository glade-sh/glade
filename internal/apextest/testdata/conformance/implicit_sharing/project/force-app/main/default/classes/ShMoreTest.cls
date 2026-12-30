@IsTest private class ShMoreTest {
    @IsTest static void ConA() { ShMore.check('Con', new List<String>{ 'noRole' }, false); }
    @IsTest static void ConB() { ShMore.check('Con', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void ConC() { ShMore.check('Con', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void ConR() { ShMore.check('Con', new List<String>{  }, false); }
    @IsTest static void CasA() { ShMore.check('Cas', new List<String>{ 'noRole' }, false); }
    @IsTest static void CasB() { ShMore.check('Cas', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void CasC() { ShMore.check('Cas', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void CasR() { ShMore.check('Cas', new List<String>{  }, false); }
    @IsTest static void OppA() { ShMore.check('Opp', new List<String>{ 'noRole' }, false); }
    @IsTest static void OppB() { ShMore.check('Opp', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void OppC() { ShMore.check('Opp', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void OppR() { ShMore.check('Opp', new List<String>{  }, false); }
    @IsTest static void CusA() { ShMore.check('Cus', new List<String>{ 'noRole' }, false); }
    @IsTest static void CusB() { ShMore.check('Cus', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void CusC() { ShMore.check('Cus', new List<String>{ 'read', 'edit' }, false); }
    @IsTest static void CusR() { ShMore.check('Cus', new List<String>{  }, false); }
    @IsTest static void OwnA() { ShMore.check('Own', new List<String>{ 'noRole' }, false); }
    @IsTest static void OwnB() { ShMore.check('Own', new List<String>{ 'none', 'boss' }, false); }
    @IsTest static void OwnC() { ShMore.check('Own', new List<String>{ 'read', 'edit' }, false); }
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
