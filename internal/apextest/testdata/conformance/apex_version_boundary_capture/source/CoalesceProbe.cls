@IsTest private class CoalesceProbe {  @IsTest static void probe() { String x=null; String y=x ?? 'fallback'; System.assert(false, 'COAL_OBS|'+y); } }
