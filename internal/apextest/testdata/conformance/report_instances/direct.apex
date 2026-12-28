Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportInstance x=Reports.ReportManager.runAsyncReport(rid); System.assert(false,x.getReportMetadata());
