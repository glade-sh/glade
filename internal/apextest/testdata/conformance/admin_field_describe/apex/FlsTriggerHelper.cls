public class FlsTriggerHelperAPIVER {
    public static String flags;

    public static String describeOptional() {
        Schema.DescribeFieldResult field = CapObj__c.Optional__c.getDescribe();
        return (field.isAccessible() ? '1' : '0') +
            (field.isCreateable() ? '1' : '0') +
            (field.isUpdateable() ? '1' : '0');
    }
}
