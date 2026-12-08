@IsTest private class NRvWhatIdTest59 {
    @IsTest static void coldAndMixed() {
        Integer activityCountBefore = [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event];
        List<List<Boolean>> observed = new List<List<Boolean>>{NRvWhatId59.inspect(), NRvWhatId58.inspect()};
        System.assertEquals(new List<List<Boolean>>{new List<Boolean>{true, true}, new List<Boolean>{false, false}}, observed);
        System.assertEquals({residue}, [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event] - activityCountBefore, 'Task and Event row-count delta');
    }
}
