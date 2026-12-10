# Saved Apex PDF rendering at API 50.0 through 68.0

Fixture and evidence tables are in `internal/apextest/testdata/conformance/blob_pdf_rendering/`.

On 2026-12-02, the capture deployed the synthetic PdfProbe and PdfProbeTest
classes and their page companions in a default Developer scratch org. Each
version had its own class and page names. The metadata API versions matched
the corresponding Tooling runTestsSynchronous requests. Each request ran
sample, probeA and probeB. The fixture methods report their observations by
throwing assertions. The capture retained the full first-run messages in
native-api-matrix.tsv and repeated every request in the same org.

## Values that vary between native renders

At each of the 19 versions the two sample PDFs differed. In every pair the
entire document matched after zeroing just the two dates and the two 16-byte
trailer identifiers. Both original document digests, the dates and the IDs
are recorded in native-repeat.tsv. The sample is a 963-byte document with a
138-byte Flate stream. Each render of the determinism case in probeB also
produced two distinct trailer identifiers. Across repeat runs of probeB the
only differing fields were the two dates and the IDs of the two documents.

In probeA the order of Times-Roman and Times-Bold in the extracted font list
varied on identical inputs. The embedded Arial Unicode MS font also used a
different six-letter subset prefix. The resource-dependent object counts,
sizes and image flags were stable.

The direct Tooling GET route also rendered `<p>same</p>` twice in one
anonymous block at each API from 50.0 through 68.0. Each pair consisted of
two unequal 956-byte PDFs. The `repeated_same_paragraph` rows in `org.tsv`
record the sizes and equality reported by the anonymous assertions. The
Developer scratch org was deleted after the capture.

## Images and embedded fonts

The additional API 62.0 executeAnonymous controls in resource-observations.tsv
compare the three image cases to a missing image and to the same paragraphs
without an image. The data URI, external image URL and missing relative path
produced the same indexed 48-by-48 image. The fixture's relative logo path
produced a 360-by-150 image with a separate soft mask. The Unicode font control
embedded a CID TrueType subset and a ToUnicode map even for Latin-only input.

An independent PDF render identified the relative logo. The public
Salesforce `/img/logo190.png` file has SHA-256
`226905323c5e24ef48739bd292c4513ba5b01201c2aadde9881b39047314017d`.
Feeding that RGBA PNG to iText 2.0.8 gives a 3,066-byte grayscale mask
stream and a 12,142-byte RGB stream. With the RGB object's mask reference set
to the captured object number (3), both PDF object bodies match the SHA-256
values in `resource-observations.tsv` row 4. This identifies the image bytes
independently of the text layout and document size.

## Paragraph pagination

At API 50.0 the native control constructed a body of repeated paragraphs.
Each paragraph contained the word followed by a space the indicated number
of times. The controls record complete document hashes and the hash of the
bytes preceding the Info dictionary's ModDate field in paragraph-controls.tsv.
The 1,044-paragraph case generated 219 pages, 467 objects and 147,764 bytes.

## Glade replay

For each of the 19 source APIs the Glade CLI ran the same saved test class
with matching class and page metadata. The full sample matched outside the
two timestamps and the two document IDs. All probeB fields matched outside
those render-specific values. The comparison table retains each differing
probeA field. It lists mixed-font order differences separately because the
same-version native repeat changed those orders.

### Reproducing the saved resource cases

For each API, stage the fixture's `project/main` under `force-app/main`
in a temporary project. Set `sourceApiVersion` in the fixture manifest and
`apiVersion` in each class and page companion to the same version.
From that project, run the named method with the matching Tooling request
version. For example, at API 50.0 run

```sh
glade test --project . --class PdfProbeTest --method probeA --tooling-api-version 50.0 --no-cache --no-serve --no-progress --json
```

The assertion message contains the JSON observations. Each column below
has a constant value for the given case across all 19 API versions.

| Probe case | Native bytes | Glade bytes | Native objects | Glade objects | Resource observed in the native PDF |
| --- | ---: | ---: | ---: | ---: | --- |
| plain_text (control) | 963 | 963 | 6 | 6 | Times-Roman |
| img_data_uri | 2,496 | 975 | 7 | 6 | Indexed image |
| img_external | 2,496 | 975 | 7 | 6 | Indexed image |
| img_relative | 16,610 | 975 | 8 | 6 | Image and soft mask |
| unicode_font | 66,560 | 958 | 10 | 6 | Embedded Arial Unicode MS subset and ToUnicode map |

Before image support, Glade reported `im=false` for all three image cases and returned Times-Roman
for the Unicode case. These accounted for all twelve stable field differences
per API in the saved assertion. The fixture records the placeholder object
digest and the embedded font properties. It contains neither the placeholder
pixels nor an Arial Unicode MS font file. The original replay therefore left U0102 open.

### Image layout controls at the two API endpoints

A second Developer scratch capture called Tooling executeAnonymous at API
50.0 and 68.0. Each anonymous assertion returned the base64 of a single
`Blob.toPdf` call. The inputs below were enclosed in `<html><body>` and
`</body></html>`. The Dev Hub confirmed deletion after the capture.

| Case | Body |
| --- | --- |
| known | `<p>before</p><img src="/img/logo190.png"/><p>after</p>` |
| missing | `<p>before</p><img src="/img/missingOwnedFixture.png"/><p>after</p>` |
| only | `<img src="/img/missingOwnedFixture.png"/>` |
| inline | `<p>X<img src="/img/missingOwnedFixture.png"/>Y</p>` |
| twice | `<img src="/img/a.png"/><img src="/img/a.png"/>` |
| size | `<img src="/img/missingOwnedFixture.png" width="20" height="15"/>` |
| empty | `<img/>` |
| baseline | `<p>before</p><p>after</p>` |

The table in `image-layout.tsv` records each original size and the hash after
replacing the two date values with `D:00000000000000Z` and the two trailer
identifiers with `<> <>`. Each case had identical normalized bytes at the two
endpoints. In the relative logo case the page paints the RGB image at
(42, 610.69) with a size of 270 by 112.5 points. The missing-image control
uses a 36-point square. The inline case places following text after that
square, and the two-image control reuses one image object for both placements.

### Saved test replay with the built-in image

`image-resource-replay.tsv` compares the complete saved `probeA` assertion
with the native matrix for every Tooling and source API from 50.0 through
68.0. All eight attributes for the relative image match, including the binary
prefix, eight objects, and the 16,610-byte size. Both endpoint regression
tests also check the entire normalized PDF.

The extracted page contents and object counts for six missing-image controls
are in `image-placement.tsv`. Glade matches the uncompressed page drawing
commands, the indexed color model, the 48-by-48 dimensions and object counts
at both endpoints. The offline placeholder is an independently drawn image.
Its artwork differs from the captured platform graphic. Both the data URI
and external image now produce seven-object PDFs in the named tests at all
19 APIs. Their size is 1,396 bytes locally and 2,496 bytes on Salesforce.

Five stable fields still differ per API. Two are those image document sizes.
For the Unicode case, the native font list identifies two references to an
Arial Unicode MS subset in a 10-object, 66,560-byte PDF. Glade emits
Times-Roman in a six-object, 958-byte PDF. The capture contains no font
program suitable for general-purpose embedding. The workspace has no
installed Arial Unicode MS font. U0102 remains open.

A fresh named-test replay across all 19 APIs reproduced the same five stable
differences. An asset search compared 2,278 candidate 48-by-48 images from
installed packages and historical GNOME, KDE Crystal and Tango icon themes.
Rendering 5,425 distinct input encodings with iText 2.0.8 found no match for
the missing-image object digest in `resource-observations.tsv`. Both logo
object digests from that table matched in the same comparison.

A fresh Developer scratch org returned the complete image-only PDF using
the `only` input above at APIs 50.0 and 68.0. Both normalized documents
matched the corresponding digest in `image-layout.tsv`. The embedded bitmap
shows a torn page with a tree and a cloud. The 256-entry palette contains
50 colors used by the raster. The Flate stream is 491 bytes. SHA-256 of the
48-by-48 raster in top-to-bottom, row-major RGB order is
`df2c813bc218d7c0e5ace2b48edc770d27c383f8e06e51ab23b7410030e9ffa6`.
This digest can identify the artwork independently of its file encoding.
The Dev Hub confirmed deletion of the scratch org.

A second capture of the same two inputs confirmed the raster digest.
Recompressing the captured indices with default zlib and serializing the
palette with the writer's PDF literal escaping reproduced all 1,439 bytes
of the native image object body, including its dictionary and stream.
The Dev Hub also confirmed deletion after this capture.

A later Developer scratch capture ran the image-only HTML control through
`executeAnonymous` at each API from 50.0 through 68.0. Apex logged the
Base64-encoded result of `Blob.toPdf`. Each decoded PDF had exactly one
image. The dimensions, complete PDF length and SHA-256 of the decoded
top-to-bottom RGB pixels are in `missing-image-raster.tsv`. All 19 rasters
matched the endpoint digest above. The Dev Hub showed the scratch org as
Deleted and confirmed its absence from ActiveScratchOrg.

## Resource availability for offline replay

On 2026-12-03, a search of installed and workspace TrueType and OpenType
name tables found 712 faces. None identified itself as Arial Unicode MS.
The native multilingual and Latin controls in `resource-observations.tsv`
contain different-sized embedded subsets. A fallback to Times-Roman changes
both the font references and the document structure.
[Microsoft identifies the font file and its licensing source.](https://learn.microsoft.com/en-us/typography/font-list/arial-unicode-ms)

A further search for the missing image compared 1,378 candidate 48-by-48
assets from historical browser renderers, HTML toolkits and icon themes with
the captured RGB digest. None matched. The prior relative-logo control
still identifies the separately bundled logo.

A resumed search compared the native raster digest with missing-image assets
from Java renderers and browsers. The placeholder in JasperReports 0.5.0
and 1.2.8 is 16 by 16 pixels. BIRT's `missing_image.gif` is 20 by 20, and
the JDK 6 Swing assets are 38 by 38. The 48-by-48 candidates in HotJava,
Dillo and QtWebKit differed from the captured RGB digest.

A Fontconfig scan of the Cloud workspace and installed software read 1,208
face records across 813 font paths, including collections and web fonts.
The only unreadable path was a dangling link to Droid Sans Fallback.
None of the faces identified itself as Arial Unicode MS. A separate search
inside 195 ZIP-based application and package archives found 15 readable
font files and no matching face. Nine tar archives contained no fonts.

The default Apex shard checks the full saved named-test assertion against
the native captures for all 19 APIs. It pins both values for each deferred field. The external-image and data-URI documents are each
2,496 bytes natively and 1,396 bytes in Glade. The Unicode document has two references
to the same six-letter Arial Unicode MS subset, 10 objects, and 66,560 bytes
natively. Glade uses one Times-Roman reference, 6 objects, and 958 bytes.


## Embedded font controls by API

On 2026-12-03, Tooling `executeAnonymous` rendered three inputs in a Developer
scratch org. For `unicode_font`, the input was the HTML from the fixture's
`PdfProbe.cls` with the Apex string escapes decoded. For `unicode_latin`,
the input was the inline-style Hello control in `resource-observations.tsv`.
For `unselected_face`, the same multilingual paragraph as `unicode_font`
was enclosed in `<html><body>` without font CSS.

Each call saved its PDFs as ContentVersion records. The capture read the page
font dictionary and the public TrueType headers of the decompressed FontFile2
stream. The observations and stream digests are in `font-subsets.tsv`.
The font revision, units per em and glyph slot count identify properties
needed to compare a candidate font. The digest distinguishes the actual
glyph subset for each input. The six-letter tag in the PDF's BaseFont name
varies between renders, as recorded in `native-repeat.tsv`.

All 19 APIs returned the same three results. With the face selected, the PDF
uses a Type 0 font with Identity-H encoding and a CIDFontType2 descendant.
The embedded TrueType header reports revision 1.0, 2,048 units per em and
50,377 glyph slots for both inputs. The multilingual subset occupies 421,948
uncompressed bytes and the Latin subset occupies 418,484. Each input has the
same font-program digest at every API. Without the font CSS, the multilingual
control uses Times-Roman and produces a 958-byte PDF.

The multilingual document size matches the saved named-test assertion at
each API. The Dev Hub confirmed deletion of both scratch orgs created for
this investigation, including the first attempt where PDF retrieval failed.

## Font order within one saved test

In each of the 38 rows of `native-repeat.tsv`, the malformed HTML, heading
and table cases list their two fonts in exactly the same order. Across the
38 runs, 21 list Times-Bold first and 17 list Times-Roman first. The order
holds even though the three documents first use different faces.

The earlier Glade replay emitted the font objects in order of first use.
Its three font lists disagreed within the same assertion at all 19 APIs.
Glade now chooses a font-object order for the execution and uses it in each
document. The page streams retain the resource numbers assigned on first use.
The saved-test regression compares all 20 cases. It checks the three
mixed-font documents as a group against a complete native observation and
compares their stable fields at the requested API.

The updated `image-resource-replay.tsv` records the order shared by the
three documents in each local CLI assertion. All 19 groups occurred in the
native matrix. The five remaining field differences still reproduce at
every API. Replaying `sample` and `probeB` at the same versions also
confirmed their matches outside the two dates and fresh trailer IDs.

The full saved `probeB` assertion also has an executable comparison:

```sh
go test ./internal/apextest -run '^TestBlobPDFSavedProbeBConformance$' -count=1
```

All 19 API versions passed. For each of the two consecutive renders the
comparison checks that creation and modification agree and are valid UTC
PDF dates. It checks that all four trailer identifiers are distinct 16-byte
values, then compares the remaining assertion text byte for byte, including
both large-document cases.
