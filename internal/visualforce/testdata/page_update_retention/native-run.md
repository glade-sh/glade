# Visualforce rejected page updates

Two passes ran on 2026-12-03 UTC in the same disposable Developer scratch org. Each pass deployed fresh accepted page definitions and observed their child and parent markers before attempting each replacement. Metadata SOAP deploy and checkDeployStatus used endpoint 68.0 with a single ApexPage and a package manifest and sidecar at the row's source API. Rollback on error was enabled. Each GET used an authenticated Chromium session on the Visualforce host. The second pass authenticated a new browser context.

The HTTP column lists status and Content-Type in request order for the deploy and each status poll, or for the final document GET. The SOAP body projection retains terminal status, success and component failures. Poll counts and receipt timestamps vary. The GET projection records the presence of each of three synthetic page markers and the number of text inputs. Salesforce assigns the host, identifiers, session cookies, generated form state and chrome. The observations omit these fields.

- vf.1. At source APIs 65.0 through 68.0 the parent deployed and rendered its child with a bare local name in the rooted URL. Using the path with the missing package qualifier failed deployment. A subsequent parent GET still contained the previous parent and child markers.
- vfretain.1. At 65.0 the processing instruction failed source parsing. Both direct and included GETs served the accepted page.
- vfretain.2. Separate 49.0 and 50.0 children used the inputField attribute. Both rejected an updated marker and a 48.0 sidecar. The original child marker and text input remained visible directly and through the parent.
- vfretain.3. At 65.0 the unbound controllerless outputText property and mismatched closing tag each rejected independently. Both direct and included GETs retained the accepted content.

The shared cleanup guard deleted the scratch org after the capture batches. An independent ActiveScratchOrg query in the Dev Hub confirmed its deletion.
