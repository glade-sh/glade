{ String s = String.fromCharArray(new List<Integer>{65,92}); System.debug(LoggingLevel.ERROR, 'OBS|' + JSON.serialize(s.getChars())); }
{ String s = String.fromCharArray(new List<Integer>{92,117,117,48,48,52,49}); System.debug(LoggingLevel.ERROR, 'OBS|' + JSON.serialize(s.getChars())); }
{ String s = String.fromCharArray(new List<Integer>{92,117,43,48,48,52,49}); System.debug(LoggingLevel.ERROR, 'OBS|' + JSON.serialize(s.getChars())); }

