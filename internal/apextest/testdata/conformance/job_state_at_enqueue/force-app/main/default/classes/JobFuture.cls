public class JobFuture {
    @future public static void run(List<String> names, List<String> again) { names.add('j'); JobState.note('job', String.join(names, '') + ' ' + String.join(again, '') + ' same ' + (names === again) + ' static ' + String.join(JobState.kept, '') + ' ' + (names === JobState.kept)); }
}
