@IsTest private class GateSearch50Test {
@IsTest static void term1(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('acc*'))+'|END'); }
@IsTest static void term2(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('Account*'))+'|END'); }
@IsTest static void term3(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('Cont*'))+'|END'); }
@IsTest static void term4(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('pro*'))+'|END'); }
@IsTest static void term5(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('Quote*'))+'|END'); }
@IsTest static void term6(){ System.assert(false,'G2PSAVED|'+JSON.serialize(GateSearch50.names('GateNoSuchLabel'))+'|END'); }
}
