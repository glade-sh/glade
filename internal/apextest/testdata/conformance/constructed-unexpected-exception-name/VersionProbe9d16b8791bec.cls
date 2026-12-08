@IsTest private class VersionProbe9d16b8791bec {
    @IsTest static void probe() {
try { throw new UnexpectedException('sample'); } catch(UnexpectedException e) { System.assert(false,'CAUGHT|'+e.getMessage()); }

    }
}
