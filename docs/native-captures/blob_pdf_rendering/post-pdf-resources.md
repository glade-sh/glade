# U0102 PDF resource cases

At each API from 50.0 through 68.0, 17 of the 20 saved `probeA` cases match. The default replay checks all 20. [Replay by API version](../../../internal/apextest/testdata/conformance/blob_pdf_rendering/image-resource-replay.tsv)

`img_data_uri` and `img_external` each produce 2,496 bytes on Salesforce and 1,396 in Glade. For `unicode_font`, Salesforce emits two references to one Arial Unicode MS subset, 10 objects and 66,560 bytes. Glade emits one Times-Roman reference, 6 objects and 958 bytes.
