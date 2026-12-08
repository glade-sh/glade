@IsTest private class NRvWhatIdTest58 {
    @IsTest static void coldAndMixed() {
        Integer activityCountBefore = [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event];
        List<List<Boolean>> observed = new List<List<Boolean>>{NRvWhatId58.inspect(), NRvWhatId59.inspect()};
        System.assertEquals(new List<List<Boolean>>{new List<Boolean>{false, false}, new List<Boolean>{true, true}}, observed);
        System.assertEquals({residue}, [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event] - activityCountBefore, 'Task and Event row-count delta');
    }
}
