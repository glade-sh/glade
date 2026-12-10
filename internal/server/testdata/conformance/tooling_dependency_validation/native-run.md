# Tooling and SOAP dependency diagnostics

Two independent passes ran on 2026-12-01 UTC. A fresh Developer scratch org accepted CountConsumer and CountDependency at source API 67.0. Initially CountDependency.count() returned 4. A second deployment replaced just that class with the checked-in single-argument implementation. CountConsumer consequently required recompilation.

GET and POST use the same URL-encoded anonymousBody parameter. POST has no request entity. SOAP posts an executeAnonymous envelope with the same source. Each method and version has an independent arithmetic control. POST consistently reports 405 with Allow HEAD,GET for both inputs. GET and SOAP report the invalid class and the location in its saved source. The SOAP route in these cases omits the optional org suffix.

org.tsv contains the status, content type, Allow, receipt UTC and response body. JSON whitespace and the representation of XML as a JSON string are the only body serializations. Request credentials, cookies, tracking headers and transport timing are excluded.

After capture, the provisioning guard deleted the scratch org. An independent Dev Hub query for its unique signup returned zero active scratch orgs.
