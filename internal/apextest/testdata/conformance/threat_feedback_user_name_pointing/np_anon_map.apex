Schema.SObjectField f = Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid');
System.debug('OBS map=' + f.getDescribe().isNamePointing());
Schema.DescribeSObjectResult d = Schema.describeSObjects(new List<String>{'ThreatDetectionFeedback'})[0];
System.debug('OBS describeSObjects=' + d.fields.getMap().get('UserId').getDescribe().isNamePointing());
