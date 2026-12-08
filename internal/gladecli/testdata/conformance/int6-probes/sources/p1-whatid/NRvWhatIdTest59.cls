@IsTest private class NRvWhatIdTest59 {
    @IsTest static void coldAndMixed() {
        List<List<Boolean>> observed = new List<List<Boolean>>{NRvWhatId59.inspect(), NRvWhatId58.inspect()};
        System.assertEquals(new List<List<Boolean>>{new List<Boolean>{true, true}, new List<Boolean>{false, false}}, observed);
    }
}
