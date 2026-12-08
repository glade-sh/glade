public class G5TaskVectorHelperProbe {
    public static List<Schema.SObjectType> references() {
        return Task.WhatId.getDescribe().getReferenceTo();
    }
}
