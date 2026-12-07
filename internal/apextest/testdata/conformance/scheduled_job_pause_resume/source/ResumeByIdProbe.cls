@IsTest
private class ResumeByIdProbe {
    class Job implements Schedulable {
        public void execute(SchedulableContext context) {}
    }

    @IsTest static void probe() {
        Id jobId = System.schedule('gate resume by id', '0 0 0 1 1 ? 2099', new Job());
        System.pauseJobById(jobId);
        System.resumeJobById(jobId);
        String state = [SELECT State FROM CronTrigger WHERE Id = :jobId].State;
        System.assert(false, 'RESUME_ID_OBS|' + state);
    }
}
