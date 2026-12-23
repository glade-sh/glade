@isTest private class QsCountProbeTest {
    @isTest static void base() { QsCountSupport.observe('base', 'Customer Community User'); }
    @isTest static void login() { QsCountSupport.observe('login', 'Customer Community Login User'); }
    @isTest static void plus() { QsCountSupport.observe('plus', 'Customer Community Plus User'); }
}
