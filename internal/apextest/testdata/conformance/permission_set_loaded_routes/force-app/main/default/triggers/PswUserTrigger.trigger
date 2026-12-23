trigger PswUserTrigger on User (after update) {
    if (PswUtil.armed) {
        PswUtil.armed = false;
        String n = PswUtil.rows(Database.insert(new List<PermissionSet>{new PermissionSet(Name = 'zz trig probe', Label = 'PswTrig')}, false));
        String g = PswUtil.rows(Database.insert(new List<SObject>{PswUtil.loadedGroup('TR')}, false));
        PswUtil.trig = 'name=' + n + '|psg=' + g;
    }
}
