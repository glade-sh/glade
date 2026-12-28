@IsTest private class ColumnPathsTest {
    @IsTest static void children() {
        System.assert(false, 'OBS|' + ChildColumns.read());
    }
    @IsTest static void bindings() {
        System.assert(false, 'OBS|' + BindColumns.read());
    }
    @IsTest static void tokens() {
        System.assert(false, 'OBS|' + FieldReader.read());
    }
}
