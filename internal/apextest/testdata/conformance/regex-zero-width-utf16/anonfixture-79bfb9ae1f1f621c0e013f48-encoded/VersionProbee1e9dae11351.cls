@IsTest private class VersionProbee1e9dae11351 {
    @IsTest static void probe() {
String a = Pattern.compile('').matcher('a\uD83D\uDE00b').replaceAll('-');
String b = Pattern.compile('x*').matcher('\uD83D\uDE00').replaceAll('-');
String observation = String.valueOf(a.length()) + '|' + a.replace('\uD83D','H').replace('\uDE00','L') + '|' + String.valueOf(b.length());
System.debug(EncodingUtil.base64Encode(Blob.valueOf(String.valueOf('OBS=' + observation))));

    }
}
