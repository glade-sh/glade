// Package tzdata is the only time zone database Glade reads, so that a named
// zone has the same offsets on every machine.
//
// zoneinfo.zip holds the compiled IANA tzdata 2026f with its backward links and
// backzone history, which matches the captured Salesforce offsets (timezone_ids
// rows). America/Havana and Cuba are the 2026c files: Salesforce still ends
// Cuban daylight time in November 2026.
package tzdata

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

//go:embed zoneinfo.zip
var archive []byte

var index = sync.OnceValue(func() map[string]*zip.File {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		panic("tzdata: " + err.Error())
	}
	files := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		files[file.Name] = file
	}
	return files
})

// loaded keeps one Location for each name in the archive.
var loaded sync.Map

// Load is time.LoadLocation on the pinned database. Names are case sensitive.
// "Local" is the host's zone, as in the time package.
func Load(name string) (*time.Location, error) {
	switch name {
	case "", "UTC", "Local":
		return time.LoadLocation(name)
	}
	if known, ok := loaded.Load(name); ok {
		return known.(*time.Location), nil
	}
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return nil, errors.New("time: invalid location name")
	}
	file, ok := index()[name]
	if !ok {
		return nil, fmt.Errorf("unknown time zone %s", name)
	}
	stream, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, err
	}
	location, err := time.LoadLocationFromTZData(name, data)
	if err != nil {
		return nil, err
	}
	kept, _ := loaded.LoadOrStore(name, location)
	return kept.(*time.Location), nil
}
