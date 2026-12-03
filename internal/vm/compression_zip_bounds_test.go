package vm

import (
	"archive/zip"
	binaryencoding "encoding/binary"
	"errors"
	"fmt"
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
			var thrown *apexThrowError
			if !errors.As(err, &thrown) || exceptionQualifiedTypeName(thrown.value.Type) != "compression.ZipException" ||
				exceptionMessage(thrown.value) != "Zip archive exceeds local safety limits" {
				t.Fatalf("error = %v, want compression.ZipException safety limit", err)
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
