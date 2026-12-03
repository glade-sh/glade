package vm

import (
	"archive/zip"
	binaryencoding "encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func writeCompressionZipReadFixture(t *testing.T, prefix string, absoluteOffsets bool) string {
	t.Helper()
	var archive strings.Builder
	archive.WriteString(prefix)
	writer := zip.NewWriter(&archive)
	if absoluteOffsets {
		writer.SetOffset(int64(len(prefix)))
	}
	if err := writer.SetComment(strings.Repeat("owned fixture comment ", 60)); err != nil {
		t.Fatal(err)
	}
	files := []struct {
		name, content string
		method        uint16
	}{
		{"stored.txt", "alpha", zip.Store},
		{"deflated.txt", "bravo", zip.Deflate},
	}
	for _, file := range files {
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: file.name, Method: file.method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(file.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.String()
}

func TestCompressionZipReaderPreservesOrdinaryArchives(t *testing.T) {
	for _, test := range []struct {
		name, prefix    string
		absoluteOffsets bool
	}{
		{name: "plain ZIP"},
		{name: "prefixed ZIP with relative offsets", prefix: "owned container prefix"},
		{name: "prefixed ZIP with absolute offsets", prefix: "owned container prefix", absoluteOffsets: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			archive := writeCompressionZipReadFixture(t, test.prefix, test.absoluteOffsets)
			limits := compressionZipReadLimits{
				archiveBytes: len(archive), metadataBytes: 8 << 10, entries: 2, entryBytes: 5, expandedBytes: 10,
			}
			entries, names, err := readCompressionZipEntriesWithLimits(archive, limits)
			if err != nil {
				t.Fatal(err)
			}
			assertCompressionZipReadFixture(t, entries, names)
		})
	}
}

func TestCompressionZipReaderPreservesZIP64Archive(t *testing.T) {
	const (
		zip64EndSize     = 56
		zip64LocatorSize = 20
	)
	classic := writeCompressionZipReadFixture(t, "", false)
	endOffset := strings.LastIndex(classic, "PK\x05\x06")
	if endOffset < 0 || len(classic)-endOffset < 22 {
		t.Fatal("fixture is missing its classic end-of-central-directory record")
	}
	end := []byte(classic[endOffset:])
	order := binaryencoding.LittleEndian

	// Promote the directory metadata to ZIP64 without inflating the members.
	// APPNOTE sections 4.3.14–4.3.16 define the three consecutive records.
	var records [zip64EndSize + zip64LocatorSize]byte
	zip64End := records[:zip64EndSize]
	order.PutUint32(zip64End[0:], 0x06064b50)
	order.PutUint64(zip64End[4:], zip64EndSize-12)
	order.PutUint16(zip64End[12:], 45) // Version made by
	order.PutUint16(zip64End[14:], 45) // Version needed to extract
	order.PutUint64(zip64End[24:], uint64(order.Uint16(end[8:])))
	order.PutUint64(zip64End[32:], uint64(order.Uint16(end[10:])))
	order.PutUint64(zip64End[40:], uint64(order.Uint32(end[12:])))
	order.PutUint64(zip64End[48:], uint64(order.Uint32(end[16:])))

	locator := records[zip64EndSize:]
	order.PutUint32(locator[0:], 0x07064b50)
	order.PutUint64(locator[8:], uint64(endOffset))
	order.PutUint32(locator[16:], 1) // Total disks
	order.PutUint16(end[8:], 0xffff)
	order.PutUint16(end[10:], 0xffff)
	order.PutUint32(end[12:], 0xffffffff)
	order.PutUint32(end[16:], 0xffffffff)

	archive := classic[:endOffset] + string(records[:]) + string(end)
	locatorOffset := endOffset + zip64EndSize
	if order.Uint32([]byte(archive[locatorOffset:])) != 0x07064b50 ||
		order.Uint64([]byte(archive[locatorOffset+8:])) != uint64(endOffset) ||
		order.Uint32([]byte(archive[endOffset:])) != 0x06064b50 ||
		order.Uint32([]byte(archive[endOffset+len(records)+16:])) != 0xffffffff {
		t.Fatal("fixture must use ZIP64 records to locate the central directory")
	}

	entries, names, err := readCompressionZipEntries(archive)
	if err != nil {
		t.Fatal(err)
	}
	assertCompressionZipReadFixture(t, entries, names)
}

func assertCompressionZipReadFixture(t *testing.T, entries, names Value) {
	t.Helper()
	if len(entries.List) != 2 || len(names.List) != 2 {
		t.Fatalf("entries = %d, names = %d, want two entries and names", len(entries.List), len(names.List))
	}
	for i, want := range []struct{ name, content string }{
		{"stored.txt", "alpha"},
		{"deflated.txt", "bravo"},
	} {
		if got := names.List[i].String(); got != want.name {
			t.Fatalf("entry %d name = %q, want %q", i, got, want.name)
		}
		if got := blobText(compressionZipEntryContent(entries.List[i])); got != want.content {
			t.Fatalf("entry %d content = %q, want %q", i, got, want.content)
		}
	}
}

func TestCompressionZipReaderEnforcesConfiguredLimits(t *testing.T) {
	archive := writeCompressionZipReadFixture(t, "", false)
	initial := compressionZipReadLimits{
		archiveBytes: len(archive), metadataBytes: 8 << 10, entries: 2, entryBytes: 5, expandedBytes: 10,
	}
	for _, test := range []struct {
		name   string
		adjust func(*compressionZipReadLimits)
	}{
		{"archive bytes", func(limits *compressionZipReadLimits) { limits.archiveBytes-- }},
		{"metadata bytes", func(limits *compressionZipReadLimits) { limits.metadataBytes = 1 }},
		{"entry count", func(limits *compressionZipReadLimits) { limits.entries-- }},
		{"per-entry bytes", func(limits *compressionZipReadLimits) { limits.entryBytes-- }},
		{"total expanded bytes", func(limits *compressionZipReadLimits) { limits.expandedBytes-- }},
	} {
		t.Run(test.name, func(t *testing.T) {
			limits := initial
			test.adjust(&limits)
			_, _, err := readCompressionZipEntriesWithLimits(archive, limits)
			var overflow *compressionZipLimitError
			if !errors.As(err, &overflow) {
				t.Fatalf("error = %v, want a heap limit trip", err)
			}
		})
	}
}

func TestCompressionZipMetadataReaderKeepsBudgetExhausted(t *testing.T) {
	reader := compressionZipMetadataReader{reader: strings.NewReader("data"), remaining: 2}
	if n, err := reader.ReadAt(make([]byte, 3), 0); n != 0 || !errors.Is(err, errCompressionZipReadLimit) {
		t.Fatalf("over-limit read = %d, %v", n, err)
	}
	if n, err := reader.ReadAt(make([]byte, 1), 0); n != 0 || !errors.Is(err, errCompressionZipReadLimit) {
		t.Fatalf("read after exhaustion = %d, %v", n, err)
	}
}

// Check the public ZIP format, not Salesforce's behavior for oversized archives.
// A local unsupported-format error is preferable to emitting a wrapped count.
func TestCompressionZipArchiveEntryCountDoesNotWrap(t *testing.T) {
	for _, count := range []int{2, 1<<16 - 1, 1 << 16} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			entries := make([]Value, count)
			for i := range entries {
				entry := Object("compression.ZipEntry")
				entry.Fields["name"] = String(fmt.Sprintf("entry-%05d", i))
				entry.Fields["method"] = compressionEnumValue("compression.Method", "STORED")
				entries[i] = entry
			}
			archive, err := writeCompressionZipArchive(entries, Null)
			if err != nil {
				if count < 1<<16 {
					t.Fatal(err)
				}
				if runtimeErr, ok := err.(*RuntimeError); !ok || runtimeErr.Type != "UnsupportedFeature" {
					t.Fatalf("oversized archive returned %v, want a local unsupported-format error", err)
				}
				if archive != "" {
					t.Fatal("unsupported archive returned partial bytes")
				}
				return
			}
			if len(archive) < 22 {
				t.Fatalf("archive has only %d bytes", len(archive))
			}
			end := []byte(archive[len(archive)-22:])
			if got := binaryencoding.LittleEndian.Uint32(end); got != 0x06054b50 {
				t.Fatalf("missing end-of-central-directory record: %x", got)
			}
			for _, offset := range []int{8, 10} {
				if got := int(binaryencoding.LittleEndian.Uint16(end[offset:])); got != count {
					t.Fatalf("end-of-central-directory count = %d, want %d", got, count)
				}
			}
			reader, err := zip.NewReader(strings.NewReader(archive), int64(len(archive)))
			if err != nil {
				t.Fatal(err)
			}
			if len(reader.File) != count {
				t.Fatalf("ZIP reader found %d entries, want %d", len(reader.File), count)
			}
		})
	}
}

func TestCompressionZipUint32Bounds(t *testing.T) {
	for _, tc := range []struct {
		value       int64
		want        uint32
		unsupported bool
	}{
		{value: -1, unsupported: true},
		{value: 0, want: 0},
		{value: 1<<32 - 2, want: 0xfffffffe},
		{value: 1<<32 - 1, unsupported: true},
		{value: 1 << 32, unsupported: true},
	} {
		t.Run(fmt.Sprint(tc.value), func(t *testing.T) {
			got, err := compressionZipUint32(tc.value)
			if tc.unsupported {
				if runtimeErr, ok := err.(*RuntimeError); !ok || runtimeErr.Type != "UnsupportedFeature" {
					t.Fatalf("out-of-range value returned %v, want a local unsupported-format error", err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("conversion = %d, %v; want %d, nil", got, err, tc.want)
			}
		})
	}
}

func zipLimitException(t *testing.T, archive string) *RuntimeError {
	t.Helper()
	_, err := (&VM{limitMode: LimitModeStrict, limitCaps: LimitCaps{HeapSize: 6_000_000, nativeDefaults: true}}).newCompressionZipReader(platformScalar("Blob", archive))
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.LimitException" ||
		!strings.HasPrefix(runtimeErr.Message, "Apex heap size too large: ") {
		t.Fatalf("error = %v, want System.LimitException Apex heap size too large", err)
	}
	return runtimeErr
}

func deflateZerosArchive(t *testing.T, size int) string {
	t.Helper()
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	entry, err := writer.CreateHeader(&zip.FileHeader{Name: "zeros.bin", Method: zip.Deflate})
	if err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 1<<20)
	for remaining := size; remaining > 0; remaining -= len(chunk) {
		if _, err := entry.Write(chunk[:min(len(chunk), remaining)]); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.String()
}

// A tiny deflate archive that expands past the production heap bound throws
// Salesforce's uncatchable LimitException, with bounded memory.
func TestCompressionZipDeflateBombThrowsHeapLimitException(t *testing.T) {
	archive := deflateZerosArchive(t, nativeHeapThreshold+1)
	if len(archive) > 1<<20 {
		t.Fatalf("bomb archive is %d bytes, want a small archive", len(archive))
	}
	zipLimitException(t, archive)
}

func TestCompressionZipExactHeapLimitBoundary(t *testing.T) {
	archive := deflateZerosArchive(t, nativeHeapThreshold)
	entries, _, err := readCompressionZipEntries(archive)
	if err != nil {
		t.Fatalf("entry of exactly the heap threshold: %v", err)
	}
	if got := len(blobText(compressionZipEntryContent(entries.List[0]))); got != nativeHeapThreshold {
		t.Fatalf("content = %d bytes, want %d", got, nativeHeapThreshold)
	}
	zipLimitException(t, deflateZerosArchive(t, nativeHeapThreshold+1))
}

func TestCompressionZipEntryCountLimitBoundary(t *testing.T) {
	archive := writeCompressionZipReadFixture(t, "", false)
	limits := compressionZipReadLimits{archiveBytes: len(archive), metadataBytes: 8 << 10, entries: 2, entryBytes: 5, expandedBytes: 10}
	if _, _, err := readCompressionZipEntriesWithLimits(archive, limits); err != nil {
		t.Fatal(err)
	}
	limits.entries = 1
	var overflow *compressionZipLimitError
	if _, _, err := readCompressionZipEntriesWithLimits(archive, limits); !errors.As(err, &overflow) {
		t.Fatalf("one over the entry cap returned %v", err)
	}
}

func TestCompressionZipProductionAllowsClassicEntryCount(t *testing.T) {
	entries := make([]Value, 1<<16-1)
	for i := range entries {
		entry := Object("compression.ZipEntry")
		entry.Fields["name"] = String(fmt.Sprintf("e%05d", i))
		entry.Fields["method"] = compressionEnumValue("compression.Method", "STORED")
		entries[i] = entry
	}
	archive, err := writeCompressionZipArchive(entries, Null)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := readCompressionZipEntries(archive)
	if err != nil || len(got.List) != len(entries) {
		t.Fatalf("read %d entries, %v; want %d", len(got.List), err, len(entries))
	}
}

// patchedSingleEntryArchive rewrites the only central directory header: the
// 32-bit sizes become the given values and extra is appended to its extra field.
func patchedSingleEntryArchiveSizes(t *testing.T, compressed, uncompressed uint32, extra []byte) (string, uint64, uint64) {
	t.Helper()
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	entry, err := writer.CreateHeader(&zip.FileHeader{Name: "deflated.txt", Method: zip.Deflate})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("bravo")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	raw := archive.String()
	order := binaryencoding.LittleEndian
	cd := strings.Index(raw, "PK\x01\x02")
	eocd := len(raw) - 22
	header := []byte(raw[cd:eocd])
	nameLen := int(order.Uint16(header[28:]))
	if order.Uint16(header[30:]) != 0 || order.Uint16(header[32:]) != 0 {
		t.Fatal("fixture header unexpectedly has extra data or a comment")
	}
	realCompressed, realUncompressed := uint64(order.Uint32(header[20:])), uint64(order.Uint32(header[24:]))
	order.PutUint32(header[20:], compressed)
	order.PutUint32(header[24:], uncompressed)
	order.PutUint16(header[30:], uint16(len(extra)))
	header = append(header[:46+nameLen], extra...)
	end := []byte(raw[eocd:])
	order.PutUint32(end[12:], uint32(len(header)))
	return raw[:cd] + string(header) + string(end), realCompressed, realUncompressed
}

func TestCompressionZipReaderHonorsZIP64ExtraField(t *testing.T) {
	order := binaryencoding.LittleEndian
	_, realCompressed, realUncompressed := patchedSingleEntryArchiveSizes(t, 0, 0, nil)
	extra := make([]byte, 20)
	order.PutUint16(extra[0:], 0x0001)
	order.PutUint16(extra[2:], 16)
	order.PutUint64(extra[4:], realUncompressed)
	order.PutUint64(extra[12:], realCompressed)
	archive, _, _ := patchedSingleEntryArchiveSizes(t, 0xffffffff, 0xffffffff, extra)
	entries, names, err := readCompressionZipEntries(archive)
	if err != nil {
		t.Fatal(err)
	}
	if len(names.List) != 1 || blobText(compressionZipEntryContent(entries.List[0])) != "bravo" {
		t.Fatalf("ZIP64 extra entry read as %v", names.List)
	}
	if got := entries.List[0].Fields["compressedSize"].Int; uint64(got) != realCompressed {
		t.Fatalf("compressedSize = %d, want %d", got, realCompressed)
	}
	if got := entries.List[0].Fields["uncompressedSize"].Int; uint64(got) != realUncompressed {
		t.Fatalf("uncompressedSize = %d, want %d", got, realUncompressed)
	}
}

// A declared compressed size past the end of the archive reads to EOF, as it
// did before the hardening, rather than failing the whole archive.
func TestCompressionZipReaderToleratesOversizedDeclaredCompressedSize(t *testing.T) {
	archive, _, _ := patchedSingleEntryArchiveSizes(t, 1<<30, 5, nil)
	entries, _, err := readCompressionZipEntries(archive)
	if err != nil {
		t.Fatal(err)
	}
	if got := blobText(compressionZipEntryContent(entries.List[0])); got != "bravo" {
		t.Fatalf("content = %q, want bravo", got)
	}
}

// minimalDirectoryArchive is n 46-byte central directory headers plus the end
// records, without any member data.
func minimalDirectoryArchive(n int, zip64 bool, declaredRecords uint16) string {
	order := binaryencoding.LittleEndian
	header := make([]byte, 46)
	order.PutUint32(header, 0x02014b50)
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.Write(header)
	}
	dir := b.Len()
	end := make([]byte, 22)
	order.PutUint32(end, 0x06054b50)
	order.PutUint16(end[8:], declaredRecords)
	order.PutUint16(end[10:], declaredRecords)
	order.PutUint32(end[12:], uint32(dir))
	if zip64 {
		rec := make([]byte, 56+20)
		order.PutUint32(rec, 0x06064b50)
		order.PutUint64(rec[4:], 44)
		order.PutUint64(rec[32:], uint64(n))
		order.PutUint64(rec[40:], uint64(dir))
		order.PutUint32(rec[56:], 0x07064b50)
		order.PutUint64(rec[64:], uint64(dir))
		order.PutUint32(rec[72:], 1)
		b.Write(rec)
		order.PutUint16(end[8:], 0xffff)
		order.PutUint16(end[10:], 0xffff)
		order.PutUint32(end[12:], 0xffffffff)
	}
	b.Write(end)
	return b.String()
}

// An oversized central directory is refused from the end records alone, with
// no per-header allocation, whether its count is honest, ZIP64 or understated.
func TestCompressionZipOversizedDirectoryRejectedBeforeParsing(t *testing.T) {
	const headers = 1_100_000
	for _, test := range []struct {
		name     string
		zip64    bool
		declared uint16
	}{
		{"zip64 count", true, 0xffff},
		{"understated count", false, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			archive := minimalDirectoryArchive(headers, test.zip64, test.declared)
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			_, _, err := readCompressionZipEntries(archive)
			runtime.ReadMemStats(&after)
			var overflow *compressionZipLimitError
			if !errors.As(err, &overflow) {
				t.Fatalf("error = %v, want a heap limit trip", err)
			}
			if delta := after.TotalAlloc - before.TotalAlloc; delta > 4<<20 {
				t.Fatalf("rejection allocated %d bytes, want it refused without parsing headers", delta)
			}
			zipLimitException(t, archive)
		})
	}
}

// Outside strict mode the trip is recorded like other heap limits and the
// archive is still refused rather than read.
func TestCompressionZipLimitTripRecordsViolationOutsideStrict(t *testing.T) {
	vm := &VM{limitCaps: LimitCaps{HeapSize: 6_000_000, nativeDefaults: true}}
	_, err := vm.newCompressionZipReader(platformScalar("Blob", deflateZerosArchive(t, nativeHeapThreshold+1)))
	if err == nil {
		t.Fatal("bomb was read outside strict mode")
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		t.Fatalf("non-strict trip threw %v, want a recorded violation", err)
	}
	if len(vm.limitViolations) != 1 || vm.limitViolations[0].Name != "heapSize" {
		t.Fatalf("violations = %v", vm.limitViolations)
	}
}
