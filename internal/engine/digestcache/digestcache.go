// Package digestcache stores engine digests in one append-only file in the app-data dir. One file, not
// one per replay, because Windows antivirus scans each new file and that slows a cold start badly.
//
// Each record is a 12-byte header (magic, payload length, CRC-32 of the payload) and a payload: the
// replay checksum, the EngineVersion, the game data hash, a status byte and the body (an encoded digest,
// or the error of a failed pass, which is cached so a bad replay is not retried on every launch).
package digestcache

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sort"
	"sync"

	"github.com/marianogappa/screpdb/internal/iofacade"
)

const (
	recordMagic   = "EDR1"
	headerLen     = 12
	keyLen        = 32 + 4 + 32
	statusLen     = 1
	maxPayloadLen = 64 << 20

	statusDigest byte = 0
	statusFailed byte = 1

	// Compaction rewrites the file once stale records (another EngineVersion or game data) are this share
	// of it, so an EngineVersion bump frees the space within a launch or two without rewriting on every one.
	compactStaleShare = 0.5
	// A prune rewrites the file sooner, as the file does not remember what was pruned, yet not for a game or two.
	pruneStaleShare = 0.1
)

type Key struct {
	Checksum      [32]byte
	EngineVersion int32
	DataHash      [32]byte
}

type Entry struct {
	Digest []byte
	Failed string
}

type location struct {
	offset int64
	length int
}

type Cache struct {
	path string

	mu      sync.Mutex
	file    *os.File
	index   map[Key]location
	size    int64
	stale   int64
	current func(Key) bool
}

// Open reads the record index of the file at path, creating nothing until the first Put. current says
// which keys are still worth keeping; records for other keys are dropped by compaction. A torn or corrupt
// tail, from a crash during an append, is dropped by rewriting the file without it.
func Open(path string, current func(Key) bool) (*Cache, error) {
	c := &Cache{path: path, index: map[Key]location{}, current: current}
	f, err := iofacade.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, fmt.Errorf("digest cache: %w", err)
	}
	torn, err := c.scan(f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("digest cache: %w", err)
	}
	if torn || c.needsCompaction() {
		if err := c.rewrite(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// scan indexes the records of f one at a time, so a large cache costs no more memory than its largest record. It
// reports whether the file ends in something other than a whole record.
func (c *Cache) scan(f io.Reader) (torn bool, err error) {
	in := bufio.NewReaderSize(f, 1<<16)
	var payload []byte
	for off := int64(0); ; {
		var ok bool
		payload, ok, err = nextRecord(in, payload)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return false, err
		}
		if !ok {
			torn = true
			break
		}
		var k Key
		copy(k.Checksum[:], payload)
		k.EngineVersion = int32(binary.LittleEndian.Uint32(payload[32:]))
		copy(k.DataHash[:], payload[36:])
		if old, dup := c.index[k]; dup {
			c.stale += int64(headerLen + old.length)
		}
		c.index[k] = location{offset: off + headerLen, length: len(payload)}
		off += int64(headerLen + len(payload))
		c.size = off
	}
	for k := range c.index {
		c.dropOlder(k)
	}
	for k, loc := range c.index {
		if !c.current(k) {
			c.stale += int64(headerLen + loc.length)
		}
	}
	return torn, nil
}

// dropOlder forgets the same replay's records from earlier engine versions: a newer digest supersedes
// them, so compaction can reclaim their space.
func (c *Cache) dropOlder(k Key) {
	older := k
	for v := int32(0); v < k.EngineVersion; v++ {
		older.EngineVersion = v
		if loc, ok := c.index[older]; ok {
			c.stale += int64(headerLen + loc.length)
			delete(c.index, older)
		}
	}
}

// nextRecord reads a record's payload into buf, grown when it must be. It gives io.EOF at the end of the file, and ok
// false for a torn or corrupt record.
func nextRecord(in io.Reader, buf []byte) (payload []byte, ok bool, err error) {
	var header [headerLen]byte
	if _, err := io.ReadFull(in, header[:]); errors.Is(err, io.ErrUnexpectedEOF) {
		return buf, false, nil
	} else if err != nil {
		return buf, false, err
	}
	n := int64(binary.LittleEndian.Uint32(header[4:]))
	if string(header[:4]) != recordMagic || n < keyLen+statusLen || n > maxPayloadLen {
		return buf, false, nil
	}
	if int64(cap(buf)) < n {
		buf = make([]byte, n)
	}
	buf = buf[:n]
	if _, err := io.ReadFull(in, buf); errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return buf, false, nil
	} else if err != nil {
		return buf, false, err
	}
	return buf, crc32.ChecksumIEEE(buf) == binary.LittleEndian.Uint32(header[8:]), nil
}

func (c *Cache) needsCompaction() bool {
	return c.size > 0 && float64(c.stale) >= compactStaleShare*float64(c.size)
}

// rewrite copies only the current, latest record of each key, one at a time, to a temporary file and renames it
// over the cache. Both files are closed first: Windows cannot rename over an open file.
func (c *Cache) rewrite() error {
	c.closeFile()
	tmp := c.path + ".tmp"
	index, size, err := c.copyLive(tmp)
	if err == nil {
		err = iofacade.Rename(tmp, c.path)
	}
	if err != nil {
		return fmt.Errorf("digest cache: compact: %w", err)
	}
	c.index, c.size, c.stale = index, size, 0
	return nil
}

func (c *Cache) copyLive(to string) (index map[Key]location, size int64, err error) {
	from, err := iofacade.Open(c.path)
	if err != nil {
		return nil, 0, err
	}
	defer from.Close()
	out, err := iofacade.Create(to)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()
	index = map[Key]location{}
	for _, k := range c.keysByAge() {
		if !c.current(k) {
			continue
		}
		loc := c.index[k]
		length := int64(headerLen + loc.length)
		if _, err := io.Copy(out, io.NewSectionReader(from, loc.offset-headerLen, length)); err != nil {
			return nil, 0, err
		}
		index[k] = location{offset: size + headerLen, length: loc.length}
		size += length
	}
	return index, size, nil
}

// keysByAge lists the keys oldest record first. Compaction keeps that order, so file order is write order.
func (c *Cache) keysByAge() []Key {
	keys := make([]Key, 0, len(c.index))
	for k := range c.index {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return c.index[keys[i]].offset < c.index[keys[j]].offset })
	return keys
}

// LiveBytes is the size of the records the cache still serves; the file can be up to twice as large until
// compaction drops what was replaced or evicted.
func (c *Cache) LiveBytes() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	var n int64
	for _, loc := range c.index {
		n += int64(headerLen + loc.length)
	}
	return n
}

// Delete forgets a key; compaction reclaims its space.
func (c *Cache) Delete(k Key) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if loc, ok := c.index[k]; ok {
		c.stale += int64(headerLen + loc.length)
		delete(c.index, k)
	}
	return c.compactIfNeeded()
}

// Evict forgets the oldest-written records until the live ones fit in maxBytes, then compacts once stale
// records are half the file.
func (c *Cache) Evict(maxBytes int64) (evicted int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var live int64
	for _, loc := range c.index {
		live += int64(headerLen + loc.length)
	}
	for _, k := range c.keysByAge() {
		if live <= maxBytes {
			break
		}
		loc := c.index[k]
		live -= int64(headerLen + loc.length)
		c.stale += int64(headerLen + loc.length)
		delete(c.index, k)
		evicted++
	}
	return evicted, c.compactIfNeeded()
}

// Prune forgets the records keep turns down, and compacts once they are worth a rewrite of the file.
func (c *Cache) Prune(keep func(checksum [32]byte) bool) (pruned int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, loc := range c.index {
		if keep(k.Checksum) {
			continue
		}
		c.stale += int64(headerLen + loc.length)
		delete(c.index, k)
		pruned++
	}
	if pruned == 0 || float64(c.stale) < pruneStaleShare*float64(c.size) {
		return pruned, nil
	}
	return pruned, c.rewrite()
}

func (c *Cache) compactIfNeeded() error {
	if !c.needsCompaction() {
		return nil
	}
	return c.rewrite()
}

func frame(payload []byte) []byte {
	rec := make([]byte, headerLen, headerLen+len(payload))
	copy(rec, recordMagic)
	binary.LittleEndian.PutUint32(rec[4:], uint32(len(payload)))
	binary.LittleEndian.PutUint32(rec[8:], crc32.ChecksumIEEE(payload))
	return append(rec, payload...)
}

func (c *Cache) Get(k Key) (Entry, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	loc, ok := c.index[k]
	if !ok {
		return Entry{}, false, nil
	}
	if c.file == nil {
		f, err := iofacade.Open(c.path)
		if err != nil {
			return Entry{}, false, fmt.Errorf("digest cache: %w", err)
		}
		c.file = f
	}
	payload := make([]byte, loc.length)
	if _, err := c.file.ReadAt(payload, loc.offset); err != nil && !errors.Is(err, io.EOF) {
		return Entry{}, false, fmt.Errorf("digest cache: %w", err)
	}
	body := payload[keyLen+statusLen:]
	if payload[keyLen] == statusFailed {
		return Entry{Failed: string(body)}, true, nil
	}
	return Entry{Digest: body}, true, nil
}

func (c *Cache) Has(k Key) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.index[k]
	return ok
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.index)
}

// Put appends a record in one write, so a crash tears at most this record, which the next Open drops.
func (c *Cache) Put(k Key, e Entry) error {
	payload := make([]byte, 0, keyLen+statusLen+len(e.Digest)+len(e.Failed))
	payload = append(payload, k.Checksum[:]...)
	payload = binary.LittleEndian.AppendUint32(payload, uint32(k.EngineVersion))
	payload = append(payload, k.DataHash[:]...)
	if e.Failed != "" {
		payload = append(append(payload, statusFailed), e.Failed...)
	} else {
		payload = append(append(payload, statusDigest), e.Digest...)
	}
	if len(payload) > maxPayloadLen {
		return fmt.Errorf("digest cache: record of %d bytes is too large", len(payload))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := iofacade.AppendFile(c.path, frame(payload), 0o644); err != nil {
		return fmt.Errorf("digest cache: %w", err)
	}
	if old, dup := c.index[k]; dup {
		c.stale += int64(headerLen + old.length)
	}
	c.index[k] = location{offset: c.size + headerLen, length: len(payload)}
	c.size += int64(headerLen + len(payload))
	c.dropOlder(k)
	return nil
}

func (c *Cache) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeFile()
}

func (c *Cache) closeFile() error {
	if c.file == nil {
		return nil
	}
	err := c.file.Close()
	c.file = nil
	return err
}
