@IsTest public class OppDefaultsProbeTest { @IsTest static void observe() { System.assert(false, 'OBS|' + JSON.serialize(OppDefaultsProbe.observe())); } }
