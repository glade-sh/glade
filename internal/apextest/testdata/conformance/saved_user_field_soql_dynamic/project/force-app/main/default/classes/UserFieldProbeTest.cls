@IsTest public class UserFieldProbeTest { @IsTest static void observe() { System.assert(false, 'OBS|' + JSON.serialize(UserFieldProbe.observe())); } }
