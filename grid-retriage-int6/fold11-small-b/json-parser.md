# JSON parser debug observations

Chunk 10, line 2268, covers the API 54.0 named test. Exact replay compared one
key, fixed zero, and left one open.

The method emits seven observations in one loop. The native API 54.0 capture
contains two copies of all seven lines. The other 18 native API versions
record one copy apiece. The candidate replay recorded the same seven
observations in order. The focused JSON parser tests passed.
