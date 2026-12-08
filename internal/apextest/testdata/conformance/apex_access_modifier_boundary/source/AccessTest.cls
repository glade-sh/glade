@IsTest private class AccessTest { @IsTest static void probe() { AccessChild c = new AccessChild(); System.assert(false, 'ACCESS_OBS|ran'); } }
