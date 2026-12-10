trigger ElmFutureTrigger on Account (after insert) {
    for (Account row : Trigger.new) {
        if (row.Name == 'Elm-future-VERSION') ElmJobs.futureJob();
    }
}
