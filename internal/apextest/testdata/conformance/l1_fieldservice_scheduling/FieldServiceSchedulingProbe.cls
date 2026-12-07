@IsTest
private class FieldServiceSchedulingProbe {

    @IsTest static void shiftEndMustFollowStart() {
        Datetime start = Datetime.newInstanceGmt(2026, 1, 1, 13, 0, 0);
        observe(Database.insert(new Shift(StartTime=start, EndTime=start), false));
    }

    @IsTest static void timeSlotStartMustPrecedeEnd() {
        OperatingHours hours = new OperatingHours(Name='Hours');
        insert hours;
        Time start = Time.newInstance(13, 0, 0, 0);
        observe(Database.insert(new TimeSlot(OperatingHoursId=hours.Id, DayOfWeek='Monday',
            StartTime=start, EndTime=start), false));
    }

    @IsTest static void timeSheetNeedsResource() {
        Date start = Date.newInstance(2026, 1, 1);
        observe(Database.insert(new TimeSheet(StartDate=start, EndDate=start.addDays(1),
            ServiceResourceId=null), false));
    }

    @IsTest static void entryNeedsTimeSheet() {
        WorkOrder orderRecord = new WorkOrder(Subject='Work order');
        insert orderRecord;
        Datetime start = Datetime.newInstanceGmt(2026, 1, 1, 13, 0, 0);
        observe(Database.insert(new TimeSheetEntry(WorkOrderId=orderRecord.Id, StartTime=start,
            EndTime=start.addHours(1)), false));
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
