trigger JsTrL on JsL__c (after insert) { JsLog.s += '/' + [SELECT COUNT() FROM JsP__c] + ',' + JsLog.n(); }
