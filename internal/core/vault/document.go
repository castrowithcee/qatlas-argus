package vault

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/castrowithcee/qatlas-kit/configfile"
	"github.com/castrowithcee/qatlas-kit/fileretry"
	kitvault "github.com/castrowithcee/qatlas-kit/vault"
)

// The versions of the encrypted document. One with Git tokens has a version of its own, because an earlier release reads
// the document without them and would drop them with its next change; it refuses this one instead.
const (
	documentSchema       = 1
	documentSchemaTokens = 2
)

// listSchema is the version of the plain list. An earlier release never writes the list of a document with Git tokens, so
// it may go on showing the entries.
const listSchema = 1

// documentSchemas are the versions this program reads.
var documentSchemas = []int{documentSchema, documentSchemaTokens}

// DefaultLockAfter is how long a new vault stays open without use.
const DefaultLockAfter = 12 * time.Hour

var (
	errDocument = errors.New("the vault document cannot be read")
	errList     = errors.New("the list of the vault entries cannot be read; unlock the vault with its passphrase to write it anew")
)

type settings struct {
	KeepUnlocked     bool  `json:"keep_unlocked"`
	LockAfterSeconds int64 `json:"lock_after_seconds"`
}

func (s settings) lockAfter() time.Duration { return time.Duration(s.LockAfterSeconds) * time.Second }

// document is the encrypted content of the vault. The vault process holds these bytes as they are, so a process of one
// release hands them to the next one.
type document struct {
	Schema int `json:"schema"`
	settings
	Entries   []secretEntry `json:"entries"`
	GitTokens []gitToken    `json:"git_tokens,omitempty"`
}

type secretEntry struct {
	Entry
	Value []byte `json:"value"`
}

// list is the plain copy of the document without its values.
type list struct {
	Schema int `json:"schema"`
	settings
	Entries   []Entry        `json:"entries"`
	GitTokens []gitTokenInfo `json:"git_tokens,omitempty"`
}

func (d *document) entries() []Entry {
	out := make([]Entry, len(d.Entries))
	for i, e := range d.Entries {
		out[i] = e.Entry
	}
	return out
}

// wipe overwrites the values.
func (d *document) wipe() {
	for _, e := range d.Entries {
		clear(e.Value)
	}
	for _, t := range d.GitTokens {
		clear(t.Value)
	}
	d.Entries, d.GitTokens = nil, nil
}

func (d *document) encode() ([]byte, error) {
	d.Schema = documentSchema
	if len(d.GitTokens) > 0 {
		d.Schema = documentSchemaTokens
	}
	data, err := json.Marshal(d)
	if err != nil {
		return nil, errors.New("the vault document cannot be written")
	}
	return data, nil
}

// decodeDocument reads the document. Its error never quotes the bytes. The caller wipes the result.
func decodeDocument(data []byte) (*document, error) {
	d := &document{}
	if json.Unmarshal(data, d) != nil || !slices.Contains(documentSchemas, d.Schema) || d.LockAfterSeconds <= 0 {
		d.wipe()
		return nil, errDocument
	}
	return d, nil
}

func documentOf(kv *kitvault.Vault) (*document, error) {
	data, err := kv.Document()
	if err != nil {
		return nil, err
	}
	defer clear(data)
	return decodeDocument(data)
}

// store writes the document and its list. A list that cannot be written takes the document back, so both agree.
func (v *Vault) store(kv *kitvault.Vault, d *document) error {
	data, err := d.encode()
	if err != nil {
		return err
	}
	defer clear(data)
	undo, err := kv.WriteWithUndo(data)
	if err != nil {
		return err
	}
	if err := v.writeList(d); err != nil {
		return errors.Join(err, undo())
	}
	return nil
}

func (v *Vault) listPath() string { return filepath.Join(v.Dir(), listFileName) }

func (v *Vault) writeList(d *document) error {
	data, err := json.MarshalIndent(list{Schema: listSchema, settings: d.settings, Entries: d.entries(), GitTokens: d.gitTokens()}, "", "  ")
	if err != nil {
		return err
	}
	return writePrivate(v.listPath(), append(data, '\n'))
}

func (v *Vault) readList() (list, error) {
	var data []byte
	err := fileretry.Do(func() (err error) {
		data, err = os.ReadFile(v.listPath())
		return err
	}, fileretry.Options{Transient: fileretry.Transient})
	var l list
	if err != nil || json.Unmarshal(data, &l) != nil || l.Schema != listSchema {
		return list{}, errList
	}
	return l, nil
}

// writePrivate replaces the file at path as a whole with one only the user can read. The caller holds exclusive.
func writePrivate(path string, data []byte) error {
	next := path + ".new"
	if err := removeFile(next); err != nil {
		return err
	}
	if err := configfile.WriteNewPrivateFile(next, data); err != nil {
		return err
	}
	err := fileretry.Do(func() error { return os.Rename(next, path) }, fileretry.Options{Transient: fileretry.Transient})
	if err != nil {
		_ = os.Remove(next)
	}
	return err
}

// removeFile removes the file at path; a missing one is no error.
func removeFile(path string) error {
	err := fileretry.Do(func() error { return os.Remove(path) }, fileretry.Options{Transient: fileretry.Transient})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
