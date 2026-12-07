# Empty-target String.replace

Captured in a disposable Developer scratch org on 2026-12-01. The source API
was set independently for each anonymous execution and saved test class, at
every major version from 50.0 through 68.0.

The probes constructed high and low surrogates with String.fromCharArray
using 55357 and 56832. For each input they collected
`src.replace('', '|').getChars()` and returned the JSON arrays through a
deliberate assertion. The numeric output preserves lone code units in transit.

Both routes measured a lone high surrogate, a lone low surrogate, a pair
followed by a high surrogate, and a low surrogate followed by a pair.
The saved test classes also measured the pair alone and the ASCII text AB.
Anonymous controls at APIs 62.0 and 67.0 also measured the pair alone and AB.
