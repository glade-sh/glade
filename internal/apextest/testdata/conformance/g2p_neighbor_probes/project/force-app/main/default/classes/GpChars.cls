@IsTest private class GpChars {
 @IsTest static void trailing() { String s = String.fromCharArray(new List<Integer>{65,92}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void bare() { String s = String.fromCharArray(new List<Integer>{92}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void afterNewline() { String s = String.fromCharArray(new List<Integer>{92,110,92}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void afterUnicode() { String s = String.fromCharArray(new List<Integer>{92,117,48,48,52,49,92}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void rep2() { String s = String.fromCharArray(new List<Integer>{92,117,117,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void rep3() { String s = String.fromCharArray(new List<Integer>{92,117,117,117,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void rep4() { String s = String.fromCharArray(new List<Integer>{92,117,117,117,117,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void repPlus() { String s = String.fromCharArray(new List<Integer>{92,117,117,43,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void plusRep() { String s = String.fromCharArray(new List<Integer>{92,117,43,117,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void plus() { String s = String.fromCharArray(new List<Integer>{92,117,43,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void plusShort() { String s = String.fromCharArray(new List<Integer>{92,117,43,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void surRep() { String s = String.fromCharArray(new List<Integer>{92,117,117,68,56,51,68,92,117,117,68,69,48,48}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void surPlus() { String s = String.fromCharArray(new List<Integer>{92,117,43,68,56,51,68,92,117,43,68,69,48,48}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void surRepPlus() { String s = String.fromCharArray(new List<Integer>{92,117,117,43,68,56,51,68,92,117,117,43,68,69,48,48}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void missing() { String s = String.fromCharArray(new List<Integer>{92,117}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void short1() { String s = String.fromCharArray(new List<Integer>{92,117,48}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void short3() { String s = String.fromCharArray(new List<Integer>{92,117,48,48,52}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void twoPlus() { String s = String.fromCharArray(new List<Integer>{92,117,43,43,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void minus() { String s = String.fromCharArray(new List<Integer>{92,117,45,48,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void minusFull() { String s = String.fromCharArray(new List<Integer>{92,117,45,48,52,49}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void wideDigits() { String s = String.fromCharArray(new List<Integer>{92,117,65296,65296,65300,65297}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void truncAfterValid() { String s = String.fromCharArray(new List<Integer>{92,117,48,48,52,49,92,117,48,48}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void badHex() { String s = String.fromCharArray(new List<Integer>{92,117,48,48,90,90}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void plain() { String s = String.fromCharArray(new List<Integer>{65,66}); System.assert(false, 'OBS|' + JSON.serialize(s.getChars())); }
 @IsTest static void finallyBad() { String s = String.fromCharArray(new List<Integer>{92,117,48,48,90,90}); try { s.getChars(); } finally { System.assert(false, 'OBS|finally ran'); } }
}