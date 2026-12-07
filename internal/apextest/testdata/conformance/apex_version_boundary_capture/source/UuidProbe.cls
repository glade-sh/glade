@IsTest private class UuidProbe {  @IsTest static void probe() { UUID x=UUID.randomUUID(); System.assert(false, 'UUID_OBS|'+(x != null)); } }
