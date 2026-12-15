@IsTest private class SdStringTest {
    @IsTest static void run() {
String sample = '''
don't call SdPalette.run() here
''';
SdPalette.run();
    }
}
