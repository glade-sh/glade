public with sharing class SharedCaller {
    public static void start() {
        Flow.Interview.createInterview('RelayDefault', new Map<String,Object>()).start();
    }
}
