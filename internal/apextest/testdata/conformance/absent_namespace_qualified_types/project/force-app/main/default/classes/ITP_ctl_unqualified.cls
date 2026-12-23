@IsTest private class ITP_ctl_unqualified {
    @IsTest static void run() {
        ITPOuter.Pn v = new ITPOuter.Pn(); ITPGlob.Gn g = new ITPGlob.Gn(); System.assertEquals(7, v.y() + g.y());
    }
}
