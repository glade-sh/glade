@IsTest
private with sharing class G2pModeTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    with sharing class ModeProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            row.put('withoutUserMode', G2pFix.labels(G2pModeSel.userMode(s.parent), s.names));
            row.put('withoutUserModeDynamic', G2pFix.labels(G2pModeSel.userModeDynamic(s.parent), s.names));
            row.put('withoutSystemMode', G2pFix.labels(G2pModeSel.systemMode(s.parent), s.names));
            row.put('withUserMode', G2pFix.labels(G2pModeWithSel.userMode(s.parent), s.names));
            row.put('withSystemMode', G2pFix.labels(G2pModeWithSel.systemMode(s.parent), s.names));
            row.put('withSystemModeDynamic', G2pFix.labels(G2pModeWithSel.systemModeDynamic(s.parent), s.names));
            return row;
        }
    }

    @IsTest static void modeRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('modeRows', G2pFix.lifecycle(new ModeProbe(), s, G2pFix.user('G2p Reader'), 'Read'));
    }
}
