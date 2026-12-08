@IsTest
private class FlsROUTEAPIVERTest {
    @IsTest static void observe() {
        Schema.DescribeFieldResult field = FIELD_TOKEN.getDescribe();
        String flags = (field.isAccessible() ? '1' : '0') +
            (field.isCreateable() ? '1' : '0') +
            (field.isUpdateable() ? '1' : '0');
        System.assertEquals('capture', flags, 'T041|' + flags);
    }
}
