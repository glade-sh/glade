commercepayments.SaleResponse response = new commercepayments.SaleResponse();
response.setRetryDecision(commercepayments.RetryDecision.NonRetriable);
commercepayments.RetryCategory category = commercepayments.RetryCategory.values()[0];
response.setRetryCategory(category);
System.assert(false, 'G67_RESULT|' + category.name() + '|' + response.toString());
