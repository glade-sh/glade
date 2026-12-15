@IsTest
private class TokenProfileKnown {
    @IsTest static void observe() {
        Schema.DescribeFieldResult d = Profile.PermissionsApiEnabled.getDescribe();
        System.assert(false, 'OBS|' + String.join(new List<String>{d.getName(),String.valueOf(d.getType()),String.valueOf(d.isNillable()),String.valueOf(d.isAccessible()),String.valueOf(d.isCreateable()),String.valueOf(d.isUpdateable())}, '|'));
    }
}
