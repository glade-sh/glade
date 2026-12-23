trigger PswEdgeTrigger on User (after update) {
    if (PswEdgeUtil.armed) {
        PswEdgeUtil.armed = false;
        String g = PswUtil.rows(Database.insert(new List<SObject>{PswUtil.loadedGroup('ET')}, false));
        String a = PswUtil.rows(Database.insert(new List<SObject>{PswEdgeUtil.loadedAssignment()}, false));
        PswEdgeUtil.trig = 'psg=' + g + '|psa=' + a;
    }
}
