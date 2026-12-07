Map<String,String> observations = new Map<String,String>();
{
    ServiceAppointment row = new ServiceAppointment();
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_both_omitted_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('default_both_omitted_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_both_omitted_parent_null', observed);
    } catch (Exception e) {
        observations.put('default_both_omitted_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_earliest_only_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('default_earliest_only_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_earliest_only_parent_null', observed);
    } catch (Exception e) {
        observations.put('default_earliest_only_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_due_only_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('default_due_only_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_due_only_parent_null', observed);
    } catch (Exception e) {
        observations.put('default_due_only_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_both_supplied_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('default_both_supplied_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('default_both_supplied_parent_null', observed);
    } catch (Exception e) {
        observations.put('default_both_supplied_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_both_omitted_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('user_both_omitted_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_both_omitted_parent_null', observed);
    } catch (Exception e) {
        observations.put('user_both_omitted_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_earliest_only_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('user_earliest_only_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_earliest_only_parent_null', observed);
    } catch (Exception e) {
        observations.put('user_earliest_only_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_due_only_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('user_due_only_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_due_only_parent_null', observed);
    } catch (Exception e) {
        observations.put('user_due_only_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_both_supplied_parent_omitted', observed);
    } catch (Exception e) {
        observations.put('user_both_supplied_parent_omitted', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
{
    ServiceAppointment row = new ServiceAppointment();
    row.EarliestStartTime = Datetime.newInstanceGmt(2034,3,3,10,0,0);
    row.DueDate = Datetime.newInstanceGmt(2034,3,3,12,0,0);
    row.ParentRecordId = null;
    try {
        Database.SaveResult result = Database.insert(row, false, AccessLevel.USER_MODE);
        String observed = 'SUCCESS';
        if (!result.isSuccess()) {
            Database.Error fault = result.getErrors()[0];
            List<String> names = fault.getFields();
            if (names == null) names = new List<String>();
            observed = String.valueOf(fault.getStatusCode()) + '[' + String.join(names, ',') + ']';
        }
        observations.put('user_both_supplied_parent_null', observed);
    } catch (Exception e) {
        observations.put('user_both_supplied_parent_null', 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage());
    }
}
System.debug('CAPTURE|' + JSON.serialize(observations));
