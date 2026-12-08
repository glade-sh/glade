@IsTest
private class FieldServiceAppointmentTopicProbe {

    @IsTest static void workTypeIsInvalid() {
        TimeSlot slot = makeSlot();
        WorkType work = new WorkType(Name='Work type', EstimatedDuration=30, DurationType='Minutes');
        insert work;
        observe(Database.insert(new AppointmentTopicTimeSlot(TimeSlotId=slot.Id, WorkTypeId=work.Id), false));
    }

    @IsTest static void workTypeGroupSucceeds() {
        TimeSlot slot = makeSlot();
        WorkTypeGroup topic = new WorkTypeGroup(Name='Work type group');
        insert topic;
        insert new AppointmentTopicTimeSlot(TimeSlotId=slot.Id, WorkTypeGroupId=topic.Id);
    }

    @IsTest static void nullTypeLookupsAreInvalid() {
        TimeSlot slot = makeSlot();
        observe(Database.insert(new AppointmentTopicTimeSlot(TimeSlotId=slot.Id,
            WorkTypeId=null, WorkTypeGroupId=null), false));
    }

    @IsTest static void omittedTypeLookupsAreInvalid() {
        TimeSlot slot = makeSlot();
        observe(Database.insert(new AppointmentTopicTimeSlot(TimeSlotId=slot.Id), false));
    }

    private static TimeSlot makeSlot() {
        OperatingHours hours = new OperatingHours(Name='Opening hours');
        insert hours;
        TimeSlot slot = new TimeSlot(OperatingHoursId=hours.Id, DayOfWeek='Monday',
            StartTime=Time.newInstance(9, 0, 0, 0), EndTime=Time.newInstance(10, 0, 0, 0));
        insert slot;
        return slot;
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }

    @IsTest static void clearGroup() {
        TimeSlot slot = makeSlot();
        WorkTypeGroup groupRecord = new WorkTypeGroup(Name='Group');
        insert groupRecord;
        AppointmentTopicTimeSlot record = new AppointmentTopicTimeSlot(TimeSlotId=slot.Id,WorkTypeGroupId=groupRecord.Id);
        insert record;
        record.WorkTypeGroupId=null;
        observe(Database.update(record,false));
    }
}
