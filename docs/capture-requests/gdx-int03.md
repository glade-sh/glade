# Capture request: Apex REST unmatched and method-mismatched routes (glade-dx INT-03)

The glade-dx INT-03 native answer fixes the status codes and errorCode values below.
No native row in internal/apextest/testdata/conformance (g2p_rest_routes, g2p_rest_wildcard,
g2p_rest_mapping) or docs/native-captures records the response bodies, the Allow header, or
the URL-before-verb specificity ordering for `/services/apexrest`. Glade's messages are local
text until this capture lands.

## Probe

1. Scratch org, Apex classes at API 62.0 and 67.0 (and the 50.0-68.0 window if cheap).
2. Deploy:
   - `@RestResource(urlMapping='/dx-regression/v1/*') global with sharing class DxRegressionRest`
     with `@HttpGet getStatus()` and `@HttpPost createAccount()` (the glade-dx fixture);
   - `@RestResource(urlMapping='/dx-regression/v1/specific') global class DxRegressionSpecific`
     with only `@HttpPost postResult()` returning `'exact'`.
3. Send, authenticated, `Accept: application/json`:
   - `GET /services/apexrest/DX-regression/v1/` (expected 404 NOT_FOUND)
   - `GET /services/apexrest/dx-regression-missing/v1/` (expected 404 NOT_FOUND)
   - `PATCH /services/apexrest/dx-regression/v1/` (expected 405 METHOD_NOT_ALLOWED)
   - `PATCH /services/apexrest/dx-regression-missing/v1/` (expected 404 NOT_FOUND)
   - `GET /services/apexrest/dx-regression/v1/specific` (expected 405 METHOD_NOT_ALLOWED)
   - `PUT` and `DELETE` on `/dx-regression/v1/` and `/dx-regression/v1/specific`
   - `HEAD` and `OPTIONS` on `/dx-regression/v1/`

## Record

For each request: HTTP status, the Allow header (or absent), Content-Type, and the entire
decoded body (errorCode and exact message text, including how the path or method is quoted).
Note whether the message differs between the wrong-case and missing-route 404s.
