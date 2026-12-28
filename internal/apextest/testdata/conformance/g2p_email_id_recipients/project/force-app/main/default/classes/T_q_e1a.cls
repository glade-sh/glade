@IsTest private class T_q_e1a {
    @IsTest static void probe() { Test.startTest(); System.enqueueJob(new G2pQ('e1a')); Test.stopTest(); System.assert(false, 'R|' + G2pQ.result); }
}
