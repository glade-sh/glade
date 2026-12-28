trigger G2pTrg on Account (before insert) {
    for (Account a : Trigger.new) { G2pJ.out = G2pJ.run(a.Name); }
}
