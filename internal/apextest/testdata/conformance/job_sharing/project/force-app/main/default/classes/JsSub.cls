public without sharing class JsSub {
    public static void go(String what, String mode) {
        if (what == 'QW') { System.enqueueJob(new JsQW(mode)); }
        if (what == 'QO') { System.enqueueJob(new JsQO(mode)); }
        if (what == 'QI') { System.enqueueJob(new JsQI(mode)); }
        if (what == 'QN') { System.enqueueJob(new JsQN(mode)); }
        if (what == 'FW') { JsFW.go(mode); }
        if (what == 'FO') { JsFO.go(mode); }
        if (what == 'FI') { JsFI.go(mode); }
        if (what == 'FN') { JsFN.go(mode); }
        if (what == 'BW') { Database.executeBatch(new JsBW(mode)); }
        if (what == 'BO') { Database.executeBatch(new JsBO(mode)); }
        if (what == 'BI') { Database.executeBatch(new JsBI(mode)); }
        if (what == 'BN') { Database.executeBatch(new JsBN(mode)); }
        if (what == 'CW') { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JsCW(mode)); }
        if (what == 'CO') { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JsCO(mode)); }
        if (what == 'CI') { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JsCI(mode)); }
        if (what == 'CN') { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JsCN(mode)); }
    }
}
