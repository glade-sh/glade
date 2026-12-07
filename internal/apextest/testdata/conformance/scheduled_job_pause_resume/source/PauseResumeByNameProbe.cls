@IsTest
private class PauseResumeByNameProbe {
    class Job implements Schedulable {
        public void execute(SchedulableContext context) {}
    }

    @IsTest static void probe() {
        String name = 'gate pause and resume by name';
        Id jobId = System.schedule(name, '0 0 0 1 1 ? 2099', new Job());
        System.pauseJobByName(name);
        String paused = [SELECT State FROM CronTrigger WHERE Id = :jobId].State;
        System.resumeJobByName(name);
        String resumed = [SELECT State FROM CronTrigger WHERE Id = :jobId].State;
        System.assert(false, 'PAUSE_RESUME_NAME_OBS|' + paused + '|' + resumed);
    }
}
