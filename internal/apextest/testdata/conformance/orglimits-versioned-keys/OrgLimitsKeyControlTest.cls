@IsTest private class OrgLimitsKeyControlTest { @IsTest static void probe() {
List<String> keys=new List<String>(OrgLimits.getMap().keySet()); keys.sort(); System.assert(false,'OBS|'+JSON.serialize(keys));
} }
