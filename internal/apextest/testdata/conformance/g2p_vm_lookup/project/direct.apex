G2p013Rule__mdt record = [SELECT Id, QualifiedApiName FROM G2p013Rule__mdt WHERE DeveloperName = 'Present'];
List<String> out = new List<String>();
try { out.add('id=' + G2p013Rule__mdt.getInstance(record.Id).DeveloperName); }
catch (Exception e) { out.add('id=' + e.getTypeName() + ':' + e.getMessage()); }
try { out.add('qualified=' + G2p013Rule__mdt.getInstance(record.QualifiedApiName).DeveloperName); }
catch (Exception e) { out.add('qualified=' + e.getTypeName() + ':' + e.getMessage()); }
try { out.add('absent=' + (G2p013Rule__mdt.getInstance('Absent') == null)); }
catch (Exception e) { out.add('absent=' + e.getTypeName() + ':' + e.getMessage()); }
System.debug('OBS|' + String.join(out, ';'));
