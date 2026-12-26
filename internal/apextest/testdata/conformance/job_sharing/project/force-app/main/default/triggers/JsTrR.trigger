trigger JsTrR on JsR__c (after insert) { JsLog.s += '/' + [SELECT COUNT() FROM JsP__c] + ',' + JsLog.n(); }
